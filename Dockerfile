# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.21-alpine AS builder

ARG TARGETOS
ARG TARGETARCH

RUN apk add --no-cache gcc musl-dev

WORKDIR /build

COPY go.mod go.sum ./
RUN GOPROXY=https://goproxy.cn,direct go mod download

COPY . .

RUN GOPROXY=https://goproxy.cn,direct CGO_ENABLED=1 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -ldflags="-s -w" \
    -o quickfs \
    ./cmd/quickfs

FROM alpine:3.19

RUN sed -i 's/https:\/\/dl-cdn.alpinelinux.org/https:\/\/mirrors.aliyun.com/g' /etc/apk/repositories && \
    apk add --no-cache ca-certificates tzdata curl

WORKDIR /app

COPY --from=builder /build/quickfs /app/quickfs
COPY --from=builder /build/configs /app/configs

RUN mkdir -p /app/share /app/data /app/logs

ENV GIN_MODE=release
EXPOSE 8080

ENTRYPOINT ["/app/quickfs"]
CMD ["--config", "/app/configs/config.toml"]