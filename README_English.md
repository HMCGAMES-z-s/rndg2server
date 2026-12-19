# RNDG Cosmic Entropy Server

A simple HTTP server written in Go that reads data blocks from a noise source (`2G`), applies a deterministic sequence of operations—specified in the URL path—to them, and returns the result as hexadecimal text (`text/plain`).

## How It Works

The server opens the source file `2G`, and for each request:

1. Parses the path, which follows the format `/s<offset>[operations...]`.
2. Verifies that the `offset` falls within a valid range, ensuring that a full block (`chunkSize`, defaulting to `1 MiB`) can be read.
3. Reads data from `2G` using `f.ReadAt` (safe for concurrent requests).
4. Performs the specified transformations in order, from left to right.
5. Encodes the result into a hexadecimal format (`2 MB` of text for a `1 MB` block) and sends it with the header `Cache-Control: public, max-age=864000, immutable`.

## URL Format

The path must begin with the prefix `s` followed by a non-negative integer (the offset in bytes):

- `s<offset>` – the starting position within the file `2G`

The offset may be followed by zero or more operations (up to a maximum of `256` operations per request):

- `b` – reverse the byte order in the buffer (`backwards`)
- `r<1..7>` – circular bitwise rotation of the entire buffer to the left by `1` to `7` bits
- `x<1..255>` – bitwise `XOR` of each byte with a specified value from `1` to `255`

Example:

```text
http://localhost:8080/s1504269958bx145x119x172br6br7x38x43x166x160bx125x124b
```

## Requirements and Execution

- Go (version 1.22+ recommended)
- A source file named `2G` in the working directory (size of at least `10 MiB`; in practice, `2147483648` bytes)

Execution:

```bash
go run .
```

Or, to build an executable binary:

```bash
go build -o rndg .
./rndg
```

## Example Request

```bash
curl -s "http://localhost:8080/s598519651x211r5" |
``` head -c 128
echo
```

## Status Codes

- `200 OK` – valid request with hexadecimal output returned (`GET` or `HEAD`)
- `400 Bad Request` – invalid path format, offset out of range, incorrect operation parameter, or operation limit exceeded
- `404 Not Found` – empty path or `/favicon.ico`
- `405 Method Not Allowed` – HTTP method other than `GET` or `HEAD`
- `500 Internal Server Error` – error reading from the source file
