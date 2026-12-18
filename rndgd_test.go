package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestParseSpec_Valid(t *testing.T) {
	const fileSize int64 = 10 * chunkSize
	maxOffset := fileSize - chunkSize

	tests := []struct {
		name       string
		spec       string
		wantOffset int64
		wantOps    []operation
	}{
		{
			name:       "only offset zero",
			spec:       "s0",
			wantOffset: 0,
			wantOps:    nil,
		},
		{
			name:       "max offset",
			spec:       fmt.Sprintf("s%d", maxOffset),
			wantOffset: maxOffset,
			wantOps:    nil,
		},
		{
			name:       "combined ops",
			spec:       "s123br1x1r7x255b",
			wantOffset: 123,
			wantOps: []operation{
				{kind: 'b'},
				{kind: 'r', val: 1},
				{kind: 'x', val: 1},
				{kind: 'r', val: 7},
				{kind: 'x', val: 255},
				{kind: 'b'},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			off, ops, err := parseSpec(tc.spec, fileSize)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if off != tc.wantOffset {
				t.Fatalf("offset = %d, want %d", off, tc.wantOffset)
			}
			if !slices.Equal(ops, tc.wantOps) {
				t.Fatalf("ops = %+v, want %+v", ops, tc.wantOps)
			}
		})
	}
}

func TestParseSpec_Errors(t *testing.T) {
	const fileSize int64 = 10 * chunkSize
	tooBig := fileSize - chunkSize + 1

	invalidSpecs := []string{
		"",
		"s",
		"123",
		"x10",
		"s-1",
		fmt.Sprintf("s%d", tooBig),
		"s0r0",
		"s0r8",
		"s0x0",
		"s0x256",
		"s0r",
		"s0x",
		"s0z",
		"s0" + strings.Repeat("b", maxOps+1),
	}

	for _, spec := range invalidSpecs {
		t.Run(spec, func(t *testing.T) {
			if _, _, err := parseSpec(spec, fileSize); err == nil {
				t.Fatalf("expected error for spec %q, got nil", spec)
			}
		})
	}
}

func TestRotateLeftBits(t *testing.T) {
	orig := []byte{0x80, 0x01, 0x02, 0x03}
	buf := slices.Clone(orig)

	rotateLeftBits(buf, 1)
	want := []byte{0x00, 0x02, 0x04, 0x07}
	if !slices.Equal(buf, want) {
		t.Fatalf("rotateLeftBits(1) = %x, want %x", buf, want)
	}

	fullCycle := slices.Clone(orig)
	for range len(fullCycle) * 8 {
		rotateLeftBits(fullCycle, 1)
	}
	if !slices.Equal(fullCycle, orig) {
		t.Fatalf("full cycle = %x, want %x", fullCycle, orig)
	}
}

// Pomocný handler pro HTTP testy – v main.go stačí stejné tělo vytáhnout do newHandler(f, fileSize).
func newTestHandler(f *os.File, fileSize int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
}

func TestHTTPHandler_MethodsAndTransforms(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "2G")
	raw := make([]byte, chunkSize*2)
	for i := range raw {
		raw[i] = byte(i % 251)
	}
	if err := os.WriteFile(tmpFile, raw, 0644); err != nil {
		t.Fatalf("write temp 2G: %v", err)
	}

	f, err := os.Open(tmpFile)
	if err != nil {
		t.Fatalf("open temp 2G: %v", err)
	}
	defer f.Close()

	h := newTestHandler(f, int64(len(raw)))

	// 405 Method Not Allowed
	req := httptest.NewRequest(http.MethodPost, "/s0", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}

	// 404 Not Found
	for _, path := range []string{"/", "/favicon.ico"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d, want %d", path, rec.Code, http.StatusNotFound)
		}
	}

	// 400 Bad Request
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/s-5", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad spec status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	// 200 GET s ověřením transformace a hlaviček
	wantBuf := slices.Clone(raw[chunkSize : chunkSize*2])
	slices.Reverse(wantBuf)
	for i := range wantBuf {
		wantBuf[i] ^= 0x55
	}
	wantHex := hex.EncodeToString(wantBuf)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/s%dbx85", chunkSize), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Length"); got != strconv.Itoa(chunkSize*2) {
		t.Fatalf("Content-Length = %q, want %d", got, chunkSize*2)
	}
	if !bytes.Equal(rec.Body.Bytes(), []byte(wantHex)) {
		t.Fatalf("body mismatch on GET")
	}

	// 200 HEAD – hlavičky ano, tělo prázdné
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/s0", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HEAD status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("HEAD body len = %d, want 0", rec.Body.Len())
	}
}
