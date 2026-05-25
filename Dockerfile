
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /flood ./cmd/flood/

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /flood /usr/local/bin/flood

ENTRYPOINT ["/usr/local/bin/flood"]
CMD ["-help"]
