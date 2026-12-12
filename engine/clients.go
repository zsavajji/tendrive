package main

import (
	"context"
	"encoding/json"
	"strings"
	"unicode"

	"golang.org/x/oauth2"

	"github.com/rclone/rclone/fs"
	"github.com/rclone/rclone/fs/config"
	"github.com/rclone/rclone/fs/config/configmap"
	"github.com/rclone/rclone/fs/config/obscure"
	"github.com/rclone/rclone/lib/oauthutil"
)

// OAuth client keys (docs/protocol.md, "OAuth keys"). An account of an OAuth type is made with the
// first client the chain finds; none finds one: the account cannot be made or signed in again
// (no_key). rclone's own shared clients are never used.

// clientsSection holds the user's keys in rclone.conf. Its name is outside nameRe, so load() never
// takes it for an account: keys <type>_id and <type>_secret (the secret obscured).
const clientsSection = "tendrive.clients"

// oauthTypes are the account types that sign in with OAuth, in the order clients.get lists them,
// with the redirect URL each backend gives its sign-in (backend/<type>/<type>.go, oauthConfig).
// The engine's sign-in server listens on 127.0.0.1:53682 (lib/oauthutil); drive, box and yandex
// send the browser to oauthutil.RedirectURL (127.0.0.1), onedrive and dropbox to
// oauthutil.RedirectLocalhostURL (localhost). pkce: the provider takes PKCE (RFC 7636), which
// usePKCE turns on; Box does not.
var oauthTypes = []struct {
	typ, redirect string
	pkce          bool
}{
	{"drive", oauthutil.RedirectURL, true},
	{"onedrive", oauthutil.RedirectLocalhostURL, true},
	{"dropbox", oauthutil.RedirectLocalhostURL, true},
	{"box", oauthutil.RedirectURL, false},
	{"yandex", oauthutil.RedirectURL, true},
}

// usePKCE makes the sign-in of the oauthTypes marked pkce send a code challenge and its verifier, and
// Drive's always show Google's account chooser (prompt=select_account; consent too, so a sign-in again
// still returns a refresh token): the phone's browser keeps one Google session, and without the
// chooser a key made by another account fails with client_user_mismatch, with no way to switch.
// rclone 1.76 turns PKCE on only for kdrive, and its backends keep their oauthutil.Config private,
// but every step of a sign-in, the token exchange included, gets it from the backend's Config: the
// wrapper hands those steps a copy with UsePKCE set.
func usePKCE() {
	for _, o := range oauthTypes {
		ri, err := fs.Find(o.typ)
		if !o.pkce || err != nil {
			continue
		}
		orig, typ := ri.Config, o.typ
		ri.Config = func(ctx context.Context, name string, m configmap.Mapper, in fs.ConfigIn) (*fs.ConfigOut, error) {
			out, err := orig(ctx, name, m, in)
			if out != nil {
				if opt, ok := out.OAuth.(*oauthutil.Options); ok && opt.OAuth2Config != nil {
					c, o := *opt.OAuth2Config, *opt
					c.UsePKCE, o.OAuth2Config = true, &c
					if typ == "drive" {
						o.OAuth2Opts = append(o.OAuth2Opts[:len(o.OAuth2Opts):len(o.OAuth2Opts)],
							oauth2.SetAuthURLParam("prompt", "select_account consent"))
					}
					out.OAuth = &o
				}
			}
			return out, err
		}
	}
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
// the phone, say) is one more clientSource, put after userClient.
var clientSources = []clientSource{userClient}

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

// clientFor runs the chain; the source is "none" when nothing has a client.
func clientFor(typ string) (id, secret, source string) {
	for _, s := range clientSources {
		if id, secret, ok := s.get(typ); ok {
			return id, secret, s.name
		}
	}
	return "", "", "none"
}

// applyClient puts the chain's client into an account's section; call it only when a key exists.
func applyClient(name, typ string) {
	id, secret, _ := clientFor(typ)
	config.FileSetValue(name, "client_id", id)
	if secret != "" {
		config.FileSetValue(name, "client_secret", secret)
	} else {
		config.FileDeleteKey(name, "client_secret")
	}
}

// needKey says an OAuth type has no key of the user: its account cannot be made or signed in again.
func needKey(typ string) error {
	if _, _, source := clientFor(typ); isOAuth(typ) && source != "user" {
		return errNoKey
	}
	return nil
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
	r.ID, r.Secret = cleanID(r.ID), cleanKey(r.Secret)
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

// cleanKey drops what a paste can bring along with a client id or secret: spaces, line breaks and invisible
// characters (a zero-width space, a byte order mark). No provider's id or secret contains any.
func cleanKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
}

// cleanID is cleanKey for a client id, which also loses a leading http:// or https:// and a trailing slash: the
// phone's copy turns an id that looks like an address into a link, and its paste brings the scheme along. No
// provider's id is an address.
func cleanID(s string) string {
	s = cleanKey(s)
	for _, p := range []string{"https://", "http://"} {
		if len(s) > len(p) && strings.EqualFold(s[:len(p)], p) {
			s = s[len(p):]
			break
		}
	}
	return strings.TrimSuffix(s, "/")
}

// hasOwnKey says an OAuth account has a client of its own (tendrive_ownkey), not the default's.
func hasOwnKey(name string) bool {
	v, _ := config.FileGetValue(name, "tendrive_ownkey")
	return v == "true"
}

// updateOwnKey applies the client_id and client_secret of a remote.update (docs/protocol.md, section 8).
// An id sets the account's own key; a secret "" keeps the saved one, except that the default's secret
// does not stay with a new id. An id "" on an account with its own key drops the key: the account takes
// the default at its next remote.signin. The token is not touched.
func updateOwnKey(name string, p map[string]string) {
	id, hasID := p["client_id"]
	id, secret := cleanID(id), cleanKey(p["client_secret"])
	own := hasOwnKey(name)
	switch {
	case id != "":
		was, _ := config.FileGetValue(name, "client_id")
		config.FileSetValue(name, "client_id", id)
		config.FileSetValue(name, "tendrive_ownkey", "true")
		if secret != "" {
			config.FileSetValue(name, "client_secret", secret)
		} else if !own && id != was {
			config.FileDeleteKey(name, "client_secret")
		}
	case hasID && own:
		for _, k := range []string{"client_id", "client_secret", "tendrive_ownkey"} {
			config.FileDeleteKey(name, k)
		}
	case secret != "" && own:
		config.FileSetValue(name, "client_secret", secret)
	}
}
