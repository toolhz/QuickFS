#!/bin/bash

VERSION=${1:-"1.0.0"}
COMMIT=${2:-"dev"}

echo "Building QuickFS v${VERSION} (${COMMIT})"

BASEDIR=$(cd "$(dirname "$0")" && pwd)
BINDIR="${BASEDIR}/bin"
OUTDIR="${BINDIR}"

mkdir -p "${BINDIR}"

build() {
    local OS=$1
    local ARCH=$2
    local OUTPUT="${OUTDIR}/quickfs-${OS}-${ARCH}"

    echo "Building ${OS}/${ARCH}..."
    GOOS=${OS} GOARCH=${ARCH} go build \
        -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
        -o "${OUTPUT}" ./cmd/quickfs

    if [ $? -ne 0 ]; then
        echo "Failed to build ${OS}/${ARCH}"
        return 1
    fi

    echo "  - ${OUTPUT}"

    if [ "${OS}" == "linux" ]; then
        gzip -k -f "${OUTPUT}"
        echo "  - ${OUTPUT}.gz"
    fi

    return 0
}

echo ""
echo "=== Building for Windows ==="
build windows amd64

echo ""
echo "=== Building for Linux ==="
build linux amd64
build linux arm64

echo ""
echo "=== Building for macOS ==="
build darwin amd64
build darwin arm64

echo ""
echo "Build complete! Binaries in: ${OUTDIR}"
ls -lh "${BINDIR}"
