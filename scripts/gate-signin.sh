#!/bin/sh
# Gate 0.5, first form: Google sign-in for the engine on the phone, with rclone's own OAuth flow.
# rclone listens on the phone's 127.0.0.1:53682; this forwards the Mac's 53682 there, so the link
# rclone prints can be opened in the Mac's browser (or typed into a browser on the phone, where no
# tunnel is needed). The token lands in /root/tendrive/rclone.conf on the phone, as remote "gdrive".
# The OAuth client comes from .google-client (git-ignored: the client id on line 1, the client secret
# on line 2; a Google Cloud client of type "Desktop app"). Without that file it is rclone's shared
# client, which Google throttles (PLAN.md, section 3).
# Open the link once, in a new tab: any other request to the port ends the sign-in.
set -eu
PHONE=${PHONE:-bb10rootx}
ROOT=$(cd "$(dirname "$0")/.." && pwd)
B=$(cat "$ROOT/build/phone-bin")
CLIENT=
if [ -f "$ROOT/.google-client" ]; then
	CLIENT="client_id=$(sed -n 1p "$ROOT/.google-client") client_secret=$(sed -n 2p "$ROOT/.google-client")"
fi
exec ssh -t -L 53682:127.0.0.1:53682 "$PHONE" \
	"$B rclone config create gdrive drive scope=drive $CLIENT --no-output --config /root/tendrive/rclone.conf"
