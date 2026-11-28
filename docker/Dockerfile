# Build image for Tendrive's engine: bb10-cxx20 (clang 19 for QNX 6.6/ARMv7, the C compiler cgo needs)
# plus go-qnx (Go 1.27.4-2 with GOOS=qnx GOARCH=arm), pinned by digest. 1.27.4-1 is 1.27.4 plus AES-GCM
# on NEON: 51 MB/s of TLS records on a Q10 against 4.7 (scripts/bench-aead.sh, 2026-11-27). 1.27.4-2 adds
# NEON for ChaCha20-Poly1305 (crypto/tls only, and offered first again), AES-CBC decryption, SHA-256
# and SHA-512 (go-qnx README; not measured here yet).
# GO_QNX: another go-qnx image to try (scripts/image.sh passes it).
ARG GO_QNX=ghcr.io/zsavajji/go-qnx:1.27.4-2@sha256:5bb16380c2ffca17e3b13b9c1f1a3ed656046b74fdc5e9525b757937b03a7cb8
FROM ${GO_QNX} AS go
FROM bb10-cxx20:19.1.7-7
COPY --from=go /usr/local/go /usr/local/go
ENV PATH=/usr/local/go/bin:$PATH GOTOOLCHAIN=local
# For engine/patches (scripts/rclone-work.sh).
RUN apt-get update >/dev/null && apt-get install -y --no-install-recommends patch >/dev/null
