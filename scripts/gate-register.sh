#!/bin/sh
# Gate 0.2: registers (or with "off" removes) the File Manager source "GoogleDrive" for the WebDAV
# server of scripts/gate-serve.sh, as bb-fme's WebDavProvider does. WRITES SYSTEM PPS OBJECTS AS
# ROOT, outside the scratch folder: run it only with the owner's go-ahead, each time.
#
# "on" makes a random secret (kept in /root/tendrive/token) and registers the address
# http://u:<secret>@127.0.0.1 with the same user and password: the engine asks for that password
# (scripts/gate-serve.sh). The secret is in the address because todtm builds the address it hands to
# a media player as <server_addr>:<port>/<path> (its code at 0x52ec), with no credentials of its
# own; a secret path does not survive that (http://127.0.0.1/<token>:8081/...). "on password"
# registers the plain address with user u and password p instead.
# todtm reads the entry when it starts: it must be stopped (no File Manager on the source for a
# minute), or the old entry stays in use.
set -eu
PHONE=${PHONE:-bb10rootx}
if [ "${1:-on}" = off ]; then
	ssh -n -o BatchMode=yes "$PHONE" '
		echo "servers:json:[]" >> /pps/system/cfs/webdav/status
		rm -f /accounts/1000/shared/GoogleDrive /pps/system/filesystem/remote/GoogleDrive
		cat /pps/system/cfs/webdav/status; ls /pps/system/filesystem/remote/'
	exit
fi
ssh -n -o BatchMode=yes "$PHONE" 'pidin arg | grep "sys.cfs.webdav.todtm" | grep -v grep >/dev/null' && {
	echo "todtm is running: close the File Manager and try again in a minute"; exit 1; }
if [ "${2:-}" = password ]; then
	ssh -n -o BatchMode=yes "$PHONE" 'rm -f /root/tendrive/token'
else
	T=$(openssl rand -hex 16)
	ssh -n -o BatchMode=yes "$PHONE" "(umask 077; echo $T > /root/tendrive/token)"
fi
# No poke of /pps/services/webdav/control as in bb-fme: todtm logs its five attributes as
# unrecognized, and it is started anyway when the mount is first touched. Start the engine
# (scripts/gate-serve.sh) before that.
ssh -n -o BatchMode=yes "$PHONE" '
	N=GoogleDrive
	ADDR=http://127.0.0.1
	PASS=p
	if [ -f /root/tendrive/token ]; then PASS=$(cat /root/tendrive/token); ADDR=http://u:$PASS@127.0.0.1; fi
	if grep -q "^servers:" /pps/system/cfs/webdav/status; then
		# bb-fme merges; this gate does not. Stop instead of dropping another entry.
		grep -q "^servers:json:\[\]" /pps/system/cfs/webdav/status || { echo "status already has servers: run this script with off first"; exit 1; }
	fi
	APP=$(echo /accounts/1000/appserv/sys.cfs.webdav.todtm.*)
	[ -d "$APP" ] || { echo "no todtm sandbox"; exit 1; }
	echo "servers:json:[{\"server_name\":\"$N\",\"server_addr\":\"$ADDR\",\"username\":\"u\",\"password\":\"$PASS\",\"port\":8081}]" >> /pps/system/cfs/webdav/status
	rm -f /accounts/1000/shared/$N
	ln -s "$APP/fs/mounts/$N" /accounts/1000/shared/$N
	cat > /pps/system/filesystem/remote/$N <<PPS_EOF
name::$N
app_name::${APP##*/}
_SERVICEPATH::$APP/fs/mounts
mount::$APP/fs/mounts/$N
public::/accounts/1000/shared/$N
online::true
perimeter::personal
pausable::false
pinnable::false
supports_extended_provider_data::false
PPS_EOF
	sed "s#[0-9a-f]\\{32\\}#<secret>#g" /pps/system/cfs/webdav/status
	ls -l /accounts/1000/shared/$N | cut -c1-70'
