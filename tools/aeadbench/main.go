// Gate tool (not shipped): throughput of the two TLS 1.3 record ciphers on the phone, 16 KB records.
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
)

func bench(name string, a cipher.AEAD) {
	nonce := make([]byte, a.NonceSize())
	plain := make([]byte, 16384)
	sealed := a.Seal(nil, nonce, plain, nil)
	out := make([]byte, 0, len(plain))
	n, start := 0, time.Now()
	for time.Since(start) < 3*time.Second {
		if _, err := a.Open(out, nonce, sealed, nil); err != nil {
			panic(err)
		}
		n += len(plain)
	}
	fmt.Printf("%-20s %6.1f MB/s\n", name, float64(n)/1e6/time.Since(start).Seconds())
}

func main() {
	b, _ := aes.NewCipher(make([]byte, 16))
	g, _ := cipher.NewGCM(b)
	bench("AES-128-GCM", g)
	c, _ := chacha20poly1305.New(make([]byte, 32))
	bench("ChaCha20-Poly1305", c)
}
