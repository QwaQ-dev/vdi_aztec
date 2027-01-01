# syntax=docker/dockerfile:1

FROM golang:1.27.5-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY pkg/ ./pkg/
# SQLite driver is pure Go (modernc.org/sqlite), so cgo is not needed
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /out/vdi-node ./cmd/vdi-node \
 && go build -trimpath -ldflags="-s -w" -o /out/genkey ./cmd/genkey

FROM alpine:3.23
RUN apk add --no-cache ca-certificates \
 && adduser -D -H -u 10001 vdi \
 && mkdir /data && chown vdi:vdi /data

COPY --from=build /out/ /usr/local/bin/

USER vdi
WORKDIR /data
EXPOSE 8081
CMD ["vdi-node"]
