#!/bin/sh
# Runs the engine's tests on the host (Linux, in the build image), through the same go.work as the
# phone build, so rclone's patches apply. Only the *_qnx.go files and the phone need the BB10 build.
# Arguments go to go test (e.g. -run TestService -v).
set -eu
ROOT=$(cd "$(dirname "$0")/.." && pwd)
. "$ROOT/scripts/image.sh"
docker run --rm -v "$ROOT:/src" -v "$CACHE:/cache" -w /src/engine \
	-e GOPATH=/cache/gopath -e GOCACHE=/cache/build -e CGO_ENABLED=1 -e CC=cc \
	"$IMAGE" sh -euc '
		work=$(sh /src/scripts/rclone-work.sh)
		export GOWORK=$work
		go vet . && go test -race "$@" .' sh "$@"
