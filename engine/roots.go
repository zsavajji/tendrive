// BB10 has no CA certificates where Go looks for them (go-qnx's root_qnx.go reads /etc/openssl,
// which BB10 doesn't have): the token request to Google failed with "certificate signed by unknown
// authority" on the Q10 (2026-11-27). The engine carries Mozilla's roots instead, and uses them even
// on a phone with a store of its own, so every phone trusts the same set. They age with
// golang.org/x/crypto/x509roots/fallback: bump it with rclone.

//go:debug x509usefallbackroots=1

package main

import _ "golang.org/x/crypto/x509roots/fallback"
