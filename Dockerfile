FROM golang:1.27-alpine AS builder
WORKDIR /src

COPY src/go.mod src/go.sum* ./
RUN go mod download 2>/dev/null || true

COPY src/ .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /out/rndgd .

FROM scratch
WORKDIR /app
COPY --from=builder /out/rndgd /app/rndgd

EXPOSE 8080
USER 65534:65534
ENTRYPOINT ["/app/rndgd"]