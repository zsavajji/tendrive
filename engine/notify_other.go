//go:build !qnx

package main

// hubNotify and hubDelete have no Hub to post to off BB10, where the engine runs for tests.
func hubNotify(id, title, body, payload string) {}
func hubDelete(id string)                       {}
