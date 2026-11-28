# Sourced by the build scripts: builds the build image and sets IMAGE and CACHE.
# GO_QNX=<image> tries another go-qnx toolchain: its own image tag and its own Go cache, because
# go-qnx builds share the version string go1.27.4 (go-qnx README: keep their caches apart).
CACHE=${XDG_CACHE_HOME:-$HOME/.cache}/tendrive-go   # apart from stock Go's (go-qnx README)
IMAGE=tendrive-build
if [ -n "${GO_QNX:-}" ]; then
	tag=$(printf %s "$GO_QNX" | shasum -a 256 | cut -c1-8)
	CACHE=$CACHE-$tag
	IMAGE=tendrive-build:$tag
	docker build -q -t "$IMAGE" --build-arg "GO_QNX=$GO_QNX" "$ROOT/docker" >/dev/null
else
	docker build -q -t "$IMAGE" "$ROOT/docker" >/dev/null
fi
mkdir -p "$CACHE"
