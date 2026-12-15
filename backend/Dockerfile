FROM golang:1.23-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/cekaman-api ./cmd/api

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 appuser \
    && mkdir -p /data/evidence \
    && chown -R appuser:appuser /data

WORKDIR /app
COPY --from=builder /out/cekaman-api /app/cekaman-api

ENV API_ADDR=:8080
ENV EVIDENCE_DIR=/data/evidence

USER appuser
EXPOSE 8080

CMD ["/app/cekaman-api"]
