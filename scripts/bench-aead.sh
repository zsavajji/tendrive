#!/bin/sh
# Builds tools/aeadbench for the phone and runs it there: MB/s of AES-128-GCM and ChaCha20-Poly1305
# records in Go. With GO_QNX=<image> it uses that toolchain (scripts/image.sh), to compare.
# Q10, 2026-11-27: go-qnx 1.27.4 AES-128-GCM 4.7 MB/s, ChaCha20-Poly1305 26.5; go-qnx 1.27.4-1 (AES-GCM
# on NEON) 51.4 and 27.0.
set -eu
ROOT=$(cd "$(dirname "$0")/.." && pwd)
. "$ROOT/scripts/image.sh"
mkdir -p "$ROOT/build"
docker run --rm -v "$ROOT:/src" -v "$CACHE:/cache" -w /src/tools/aeadbench \
	-e GOPATH=/cache/gopath -e GOCACHE=/cache/build \
	-e CGO_ENABLED=0 -e GOOS=qnx -e GOARCH=arm -e GOARM=7 \
	"$IMAGE" go build -trimpath -ldflags="-s -w" -o /src/build/aeadbench .
bin=$("$ROOT/scripts/push.sh" "$ROOT/build/aeadbench")
ssh -n -o BatchMode=yes "${PHONE:-bb10rootx}" "grep modelname /pps/services/deviceproperties; $bin; rm -f $bin"
