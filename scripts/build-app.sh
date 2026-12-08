#!/bin/sh
# Builds build/tendrive.bar: the QML checks (AGENT_CONTEXT.md section 6), the UI in the Native SDK 10.3.1
# image, and the unsigned package of the UI and whatever build/tendrived is there (scripts/build-engine.sh
# makes that). Each package gets the next build id (build/app-buildid.txt).
set -eu
ROOT=$(cd "$(dirname "$0")/.." && pwd)
IMAGE=${BB10_NDK_IMAGE:-yamsergey/bb10-ndk:0.6}
mkdir -p "$ROOT/build"
[ -x "$ROOT/build/tendrived" ] || { echo "build-app.sh: build/tendrived is missing (scripts/build-engine.sh)" >&2; exit 1; }

# The memory addon (app/src/MemoryPatch.cpp). The docker mount covers only this project, so the zip is copied in.
HEADLESS_MEM_ZIP=${HEADLESS_MEM_ZIP:-$ROOT/../rlimit-patch/build/headless-mem.zip}
[ -f "$HEADLESS_MEM_ZIP" ] || { echo "build-app.sh: $HEADLESS_MEM_ZIP is missing: the package bundles headless-mem.zip (set HEADLESS_MEM_ZIP, or build ../rlimit-patch)" >&2; exit 1; }
cp "$HEADLESS_MEM_ZIP" "$ROOT/build/headless-mem.zip"

# The descriptor names these: the packager only says "Invalid asset path".
for f in icon-86 icon-90 icon-96 icon-110 icon-144 splash-720x720 splash-720x1280 splash-768x1280 splash-1440x1440; do
	[ -f "$ROOT/app/assets/images/$f.png" ] || { echo "build-app.sh: app/assets/images/$f.png is missing" >&2; exit 1; }
done

[ -f "$ROOT/app/public/icons/tendrive/81x81-color-transparent.png" ] || { echo "build-app.sh: app/public/icons is missing (scripts/gen-icons.py)" >&2; exit 1; }

# A function defined twice on a page's root object parses, then the phone refuses the page.
dups=$(for f in "$ROOT"/app/assets/*.qml; do
	sed -n 's/^    function \([A-Za-z0-9_]*\)(.*/\1/p' "$f" | sort | uniq -d | sed "s|^|$(basename "$f"): |"
done)
if [ -n "$dups" ]; then
	echo "build-app.sh: a function defined twice on a page's root object:" >&2
	echo "$dups" >&2
	exit 1
fi
# lupdate accepts it, the phone refuses the page ("Readonly not yet supported").
if grep -n "readonly property" "$ROOT"/app/assets/*.qml; then
	echo "build-app.sh: readonly properties fail on the phone" >&2
	exit 1
fi
# No Component attached object in Cascades' QML (without import QtQuick 1.0).
if grep -n "Component\.on" "$ROOT"/app/assets/*.qml; then
	echo "build-app.sh: Component.onCompleted needs import QtQuick 1.0; use onCreationCompleted" >&2
	exit 1
fi
# The lint makes the type cache the handler check reads; it runs first. Exit 255 stops the build.
(cd "$ROOT" && sh scripts/cascades-qmllint.sh app/assets/*.qml)
python3 "$ROOT/scripts/check-qml-handlers.py" "$ROOT"
python3 "$ROOT/scripts/check-listitem-root.py" "$ROOT"/app/assets/*.qml

[ -f "$ROOT/build/app-buildid.txt" ] || echo 1 >"$ROOT/build/app-buildid.txt"
rm -rf "$ROOT/build/app-ui"
docker run --rm -v "$ROOT:/src" -w /src "$IMAGE" bash -c '
	source /root/bbndk/bbndk-env_10_3_1_995.sh >/dev/null
	set -euo pipefail
	mkdir -p build/app-ui
	qcc -Vgcc_ntoarmv7le -O2 -o build/td-install-patcher app/helper/td-install-patcher.c
	# lupdate parses QML with Qt 4.8, as the phone does; a QML error quits the app at start.
	if lupdate app/assets/*.qml app/assets/services.js app/assets/errors.js -ts /tmp/qml-check.ts 2>&1 | grep -A2 "error:"; then
		echo "build-app.sh: QML that Qt 4.8 cannot parse" >&2
		exit 1
	fi
	# The translations, when there are any: .ts in app/translations become .qm in app/assets/translations.
	# Each .ts needs <defaultcodec>UTF-8</defaultcodec>: without it Qt 4.8's lrelease stores the sources as
	# Latin-1, so a string with → — … is stored with "?" and never found (main.cpp looks up UTF-8).
	if ls app/translations/*.ts >/dev/null 2>&1; then
		mkdir -p app/assets/translations
		for ts in app/translations/*.ts; do
			lrelease -silent "$ts" -qm "app/assets/translations/$(basename "${ts%.ts}").qm"
		done
	fi
	(cd build/app-ui && qmake -spec blackberry-armv7le-qcc CONFIG+=device ../../app/tendrive.pro &&
		make -j"$(nproc)") 2>&1 | tail -n 60
	ls -l build/app-ui/app/libtendrive.so
	cd app && blackberry-nativepackager -package ../build/tendrive.bar \
		-buildIdFile ../build/app-buildid.txt bar-descriptor.xml -configuration Device-Release
	rm -f assets/.assets.index'
unzip -p "$ROOT/build/tendrive.bar" META-INF/MANIFEST.MF | grep -E '^(Package-(Id|Version)|Entry-Point(-Type)?):'
unzip -l "$ROOT/build/tendrive.bar" | grep -E 'native/(td-install-patcher|headless-mem.zip)'
unzip -l "$ROOT/build/tendrive.bar" | grep public
