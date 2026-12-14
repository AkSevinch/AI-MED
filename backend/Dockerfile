FROM golang:1.26-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.22

RUN apk add --no-cache ca-certificates poppler-utils tzdata \
    && adduser -D -H -u 10001 appuser \
    && mkdir -p /app/uploads \
    && chown -R appuser:appuser /app

COPY certs/russian_trusted_root_ca.crt /usr/local/share/ca-certificates/russian_trusted_root_ca.crt
COPY certs/russian_trusted_sub_ca.crt /usr/local/share/ca-certificates/russian_trusted_sub_ca.crt
RUN update-ca-certificates

WORKDIR /app
COPY --from=build --chown=appuser:appuser /out/server /app/server

USER appuser
EXPOSE 5001
ENTRYPOINT ["/app/server"]
