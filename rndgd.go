package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	chunkSize  = 1 * 1024 * 1024 // 1 MiB
	inputFile  = "2G"
	listenAddr = ":8080"
	maxOps     = 256
)

type operation struct {
	kind byte // 'b', 'r', 'x'
	val  byte
}

func main() {
	f, err := os.Open(inputFile)
	if err != nil {
		log.Fatalf("Nelze otevřít soubor %s: %v", inputFile, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		log.Fatalf("Nelze zjistit velikost %s: %v", inputFile, err)
	}
	fileSize := info.Size()
	if fileSize < chunkSize {
		log.Fatalf("File %s is smaller than 10 MB!", inputFile)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		spec := strings.TrimPrefix(r.URL.Path, "/")
		if spec == "" || spec == "favicon.ico" {
			http.NotFound(w, r)
			return
		}

		offset, ops, err := parseSpec(spec, fileSize)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		buf := make([]byte, chunkSize)
		if _, err := f.ReadAt(buf, offset); err != nil {
			http.Error(w, "Chyba čtení dat", http.StatusInternalServerError)
			return
		}

		for _, op := range ops {
			switch op.kind {
			case 'b':
				slices.Reverse(buf)
			case 'r':
				rotateLeftBits(buf, uint(op.val))
			case 'x':
				for i := range buf {
					buf[i] ^= op.val
				}
			}
		}

		hexBuf := make([]byte, chunkSize*2)
		hex.Encode(hexBuf, buf)

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Length", strconv.Itoa(len(hexBuf)))
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")

		if r.Method == http.MethodGet {
			_, _ = w.Write(hexBuf)
		}
	})

	log.Printf("listening at http://localhost%s (source file: %s, %d B)", listenAddr, inputFile, fileSize)
	log.Fatal(http.ListenAndServe(listenAddr, nil))
}

func parseSpec(spec string, fileSize int64) (int64, []operation, error) {
	if len(spec) < 2 || spec[0] != 's' {
		return 0, nil, errors.New("must start with: 's<offset>'")
	}

	pos := 1
	for pos < len(spec) && spec[pos] >= '0' && spec[pos] <= '9' {
		pos++
	}
	if pos == 1 {
		return 0, nil, errors.New("missing seek offset after 's'")
	}

	offset, err := strconv.ParseInt(spec[1:pos], 10, 64)
	if err != nil || offset < 0 || offset > fileSize-chunkSize {
		return 0, nil, fmt.Errorf("ERROR: offset 's' out of bounds: 0..%d", fileSize-chunkSize)
	}

	var ops []operation
	for pos < len(spec) {
		if len(ops) >= maxOps {
			return 0, nil, fmt.Errorf("ERROR: operations out of bounds: %d", maxOps)
		}

		kind := spec[pos]
		pos++

		switch kind {
		case 'b':
			ops = append(ops, operation{kind: 'b'})

		case 'r', 'x':
			start := pos
			for pos < len(spec) && spec[pos] >= '0' && spec[pos] <= '9' {
				pos++
			}
			if start == pos {
				return 0, nil, fmt.Errorf("ERROR: missing parameter: '%c'", kind)
			}
			val, err := strconv.Atoi(spec[start:pos])
			if err != nil {
				return 0, nil, fmt.Errorf("ERROR: invalid parameter: '%c'", kind)
			}
			if kind == 'r' && (val < 1 || val > 7) {
				return 0, nil, errors.New("ERROR: rotation 'r' range must be within: 1..7")
			}
			if kind == 'x' && (val < 1 || val > 255) {
				return 0, nil, errors.New("ERROR: XOR 'x' range must be within: 1..255")
			}
			ops = append(ops, operation{kind: kind, val: byte(val)})

		default:
			return 0, nil, fmt.Errorf("ERROR: unknown operation: '%c'", kind)
		}
	}

	return offset, ops, nil
}

func rotateLeftBits(buf []byte, k uint) {
	carry := buf[0] >> (8 - k)
	for i := 0; i < len(buf)-1; i++ {
		buf[i] = (buf[i] << k) | (buf[i+1] >> (8 - k))
	}
	buf[len(buf)-1] = (buf[len(buf)-1] << k) | carry
}
