package main

import (
	"encoding/json"

	"github.com/rclone/rclone/fs/config"
	"github.com/rclone/rclone/fs/config/obscure"
	"github.com/rclone/rclone/lib/oauthutil"
)

// OAuth client keys (docs/protocol.md, "OAuth keys"). An account of an OAuth type is made with the
// first client the chain finds; none finds one: rclone's own shared client.

// clientsSection holds the user's keys in rclone.conf. Its name is outside nameRe, so load() never
// takes it for an account: keys <type>_id and <type>_secret (the secret obscured).
const clientsSection = "tendrive.clients"

// oauthTypes are the account types that sign in with OAuth, in the order clients.get lists them,
// with the redirect URL each backend gives its sign-in (backend/<type>/<type>.go, oauthConfig).
// The engine's sign-in server listens on 127.0.0.1:53682 (lib/oauthutil); drive, box and yandex
// send the browser to oauthutil.RedirectURL (127.0.0.1), onedrive and dropbox to
// oauthutil.RedirectLocalhostURL (localhost).
var oauthTypes = []struct{ typ, redirect string }{
	{"drive", oauthutil.RedirectURL},
	{"onedrive", oauthutil.RedirectLocalhostURL},
	{"dropbox", oauthutil.RedirectLocalhostURL},
	{"box", oauthutil.RedirectURL},
	{"yandex", oauthutil.RedirectURL},
}

func isOAuth(typ string) bool {
	for _, o := range oauthTypes {
		if o.typ == typ {
			return true
		}
	}
	return false
}

// A clientSource gives the OAuth client of a type, or ok false when it has none.
type clientSource struct {
	name string
	get  func(typ string) (id, secret string, ok bool)
}

// clientSources is the chain, first hit wins. A system-wide source (a client shared by every app on
// the phone, say) is one more clientSource, put between userClient and builtinClient.
var clientSources = []clientSource{userClient, builtinClient}

// userClient is what the user saved with clients.set.
var userClient = clientSource{"user", func(typ string) (string, string, bool) {
	id, _ := config.FileGetValue(clientsSection, typ+"_id")
	if id == "" {
		return "", "", false
	}
	raw, _ := config.FileGetValue(clientsSection, typ+"_secret")
	secret, _ := obscure.Reveal(raw) // "" if there is none
	return id, secret, true
}}

// builtinClient is the app's Google client, set at link time (drive only).
var builtinClient = clientSource{"builtin", func(typ string) (string, string, bool) {
	return googleClientID, googleClientSecret, typ == "drive" && googleClientID != ""
}}

// clientFor runs the chain; the source is "rclone" when nothing has a client.
func clientFor(typ string) (id, secret, source string) {
	for _, s := range clientSources {
		if id, secret, ok := s.get(typ); ok {
			return id, secret, s.name
		}
	}
	return "", "", "rclone"
}

// applyClient puts the chain's client into an account's section; rclone's own client is no keys.
func applyClient(name, typ string) {
	id, secret, source := clientFor(typ)
	if source == "rclone" {
		config.FileDeleteKey(name, "client_id")
		config.FileDeleteKey(name, "client_secret")
		return
	}
	config.FileSetValue(name, "client_id", id)
	if secret != "" {
		config.FileSetValue(name, "client_secret", secret)
	} else {
		config.FileDeleteKey(name, "client_secret")
	}
}

// clientsGet says where each OAuth type's client comes from. Never a secret.
func (e *engine) clientsGet(json.RawMessage) (any, error) {
	list := make([]map[string]any, 0, len(oauthTypes))
	for _, o := range oauthTypes {
		id, _, source := clientFor(o.typ)
		c := map[string]any{"type": o.typ, "source": source, "redirect": o.redirect}
		if source == "user" {
			c["id"] = id
			c["hasSecret"] = hasValue(clientsSection, o.typ+"_secret")
		}
		list = append(list, c)
	}
	return map[string]any{"clients": list}, nil
}

// clientsSet saves the user's client of a type: id "" clears it, a secret "" keeps the saved one.
// An account takes the new client at "Sign in again" (remote.signin), not before.
func (e *engine) clientsSet(req json.RawMessage) (any, error) {
	var r struct {
		Type   string `json:"type"`
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	if json.Unmarshal(req, &r) != nil || !isOAuth(r.Type) {
		return nil, badRequest("clients.set needs type (drive, onedrive, dropbox, box or yandex), id and secret")
	}
	switch {
	case r.ID == "":
		config.FileDeleteKey(clientsSection, r.Type+"_id")
		config.FileDeleteKey(clientsSection, r.Type+"_secret")
		if len(config.LoadedData().GetKeyList(clientsSection)) == 0 {
			config.LoadedData().DeleteSection(clientsSection)
		}
	default:
		config.FileSetValue(clientsSection, r.Type+"_id", r.ID)
		if r.Secret != "" {
			config.FileSetValue(clientsSection, r.Type+"_secret", obscure.MustObscure(r.Secret))
		}
	}
	if err := config.LoadedData().Save(); err != nil {
		return nil, err
	}
	return e.clientsGet(nil)
}
