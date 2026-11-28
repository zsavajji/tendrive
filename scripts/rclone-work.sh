#!/bin/sh
# Prints the path of a go.work that swaps rclone's dependencies that have no qnx build for patched
# copies (`go -overlay` refuses files in the module cache). Runs in the build image, from /src/engine.
# Two kinds of change: `qnx FILE...` adds qnx to a file's list of systems (it must name linux), and
# engine/patches/<name>/*.patch are applied with no fuzz, so a module whose file has moved on stops
# the build instead of losing the fix.
set -eu
W=/tmp/tendrive-work
rm -rf $W
mkdir -p $W
: >$W/replaces

copy() { # copy MODULE NAME: a writable copy in $W/NAME, patched from engine/patches/NAME
	go mod download "$1"
	cp -r "$(go list -m -f '{{.Dir}}' "$1")" "$W/$2"
	chmod -R u+w "$W/$2"
	echo "replace $1 => $W/$2" >>$W/replaces
	for p in /src/engine/patches/"$2"/*.patch; do
		[ -e "$p" ] || continue
		patch -s --fuzz=0 -p1 -d "$W/$2" <"$p" >&2
	done
}

qnx() { # qnx FILE...: the file's "//go:build ... linux ..." line also takes qnx
	for f; do
		grep -q '^//go:build .*[ (]linux' "$f" || { echo "rclone-work: no linux in the build line of $f" >&2; exit 1; }
		sed -i '/^\/\/go:build/s/\([ (]\)linux/\1linux || qnx/' "$f"
	done
}

# rclone: qnx takes the plain variants of the local backend (no lchmod, lchtimes, xattr, disk usage).
copy github.com/rclone/rclone rclone
copy github.com/adrg/xdg xdg
qnx $W/xdg/paths_unix.go $W/xdg/internal/pathutil/pathutil_unix.go $W/xdg/internal/userdirs/config_unix.go
# pkg/sftp (rclone's sftp backend): qnx takes the stubs Windows and Android use; the Unix files read
# uid and gid from Stat_t as uint32, and qnx has them as int32.
copy github.com/pkg/sftp sftp

cat >$W/go.work <<END
go $(go list -m -f '{{.GoVersion}}')
use /src/engine
$(cat $W/replaces)
END
echo $W/go.work
