#!/bin/sh
# Gate driver: (re)starts the pushed engine on the phone as a WebDAV server on 127.0.0.1:8081, logging
# every request to /root/tendrive/serve.log. User u; the password is the secret in
# /root/tendrive/token (scripts/gate-register.sh), or p without that file.
# Usage: scripts/gate-serve.sh [remote]     remote: all: (the default, after scripts/gate-signin.sh):
#                                           "My Drive" and "Shared with me" as two folders, Google
#                                           documents as .docx, .xlsx and .pptx; or gdrive: (My Drive
#                                           alone); or a folder on the phone, e.g. /root/tendrive/d
set -eu
PHONE=${PHONE:-bb10rootx}
B=$(cat "$(dirname "$0")/../build/phone-bin")
REMOTE=${1:-all:}
ssh -n -o BatchMode=yes "$PHONE" "C=/root/tendrive/rclone.conf
	for p in \$(pidin arg | grep 'serve webdav' | grep -v grep | cut -c1-10); do kill \$p; done
	if [ -f \$C ] && ! grep -q '^\[all\]' \$C; then
		{ echo; echo '[all]'; echo 'type = combine'
		  echo 'upstreams = \"My Drive=gdrive:\" \"Shared with me=gdrive,shared_with_me:\"'; } >> \$C
	fi
	AUTH='--user u --pass p'
	[ -f /root/tendrive/token ] && AUTH=\"--user u --pass \$(cat /root/tendrive/token)\"
	($B rclone serve webdav $REMOTE --config \$C --addr 127.0.0.1:8081 \$AUTH \
		--vfs-cache-mode writes --cache-dir /root/tendrive/cache --buffer-size 8Mi \
		--drive-export-formats docx,xlsx,pptx --dropbox-chunk-size 4Mi -v >/root/tendrive/serve.log 2>&1 &)
	i=0; while [ \$i -lt 30 ]; do grep -q 'Server started' /root/tendrive/serve.log && break; sleep 2; i=\$((i+1)); done
	sed 's#[0-9a-f]\{32\}#<secret>#g' /root/tendrive/serve.log"
