import bb.cascades 1.4
import bb.system 1.2
import "hub.js" as Hub
import "errors.js" as Errors

// The files of an offline folder that changed on both sides (the engine keeps each version and waits for
// the user's choice), as a sheet. One row per file with a Phone / Cloud toggle; Apply sends every choice at
// once. The page that opens it calls setup() then open(); closing it cleans up and destroys it.
Sheet {
    id: root
    property string accountName: ""
    property string path: ""
    property bool busy: false
    // Rows with a toggle: Apply has something to send.
    property bool anyChoice: false
    property variant token: null
    // `live` is a plain object the callbacks hold: a reply that comes after the page was popped finds it off.
    property variant live: null

    onClosed: {
        root.cleanup();
        root.destroy();
    }

    function setup() {
        root.live = { alive: true };
        root.load();
        root.token = Hub.on("remotes", root.load);
    }

    function cleanup() {
        root.live.alive = false;
        Hub.off(root.token);
    }

    function load() {
        var live = root.live;
        Hub.call({ cmd: "pin.conflicts", name: root.accountName, path: root.path }, function (ok, result, code, message) {
            if (!live.alive) {
                return;
            }
            if (ok) {
                root.show(result.conflicts);
            } else {
                note.text = Errors.errorText(code, message);
            }
        });
    }

    // The version a side has: the newest copy from it (copies come newest first), else the one that has the
    // file's name (keep ""), else none.
    function versionOf(conflict, side) {
        for (var i = 0; i < conflict.copies.length; i++) {
            if (conflict.copies[i].side == side) {
                return { keep: conflict.copies[i].name, time: conflict.copies[i].time, size: conflict.copies[i].size };
            }
        }
        return conflict.exists ? { keep: "", time: conflict.time, size: conflict.size } : null;
    }

    // One row per file, made again on every change (a few rows); each file keeps the side picked so far.
    function show(conflicts) {
        var picked = {};
        for (var r = 0; r < rows.count(); r++) {
            picked[rows.at(r).file] = rows.at(r).side;
        }
        rows.removeAll();
        var choices = 0;
        for (var i = 0; i < conflicts.length; i++) {
            var c = conflicts[i];
            var phone = root.versionOf(c, "phone");
            var cloud = root.versionOf(c, "cloud");
            if (phone && cloud && phone.keep == cloud.keep) {
                phone = null; // both the file's name: cannot tell them apart
                cloud = null;
            }
            var parts = [];
            if (phone) {
                parts.push(qsTr("Phone: %1, %2").arg(Errors.timeText(phone.time)).arg(Errors.sizeText(phone.size)));
            }
            if (cloud) {
                parts.push(qsTr("Cloud: %1, %2").arg(Errors.timeText(cloud.time)).arg(Errors.sizeText(cloud.size)));
            }
            var row = rowDef.createObject();
            row.file = c.file;
            row.detail = parts.join(" \u00B7 ");
            row.choosable = phone != null && cloud != null;
            if (row.choosable) {
                row.phoneKeep = phone.keep;
                row.cloudKeep = cloud.keep;
                // Start with the version that has the name now (the newer); else the newest copy's side.
                var side = phone.keep == "" ? "phone" : (cloud.keep == "" ? "cloud" : c.copies[0].side);
                row.select(picked[c.file] ? picked[c.file] : side);
                choices++;
            }
            rows.add(row);
        }
        root.anyChoice = choices > 0;
        note.text = conflicts.length == 0 ? qsTr("No conflicts left.") : "";
        keepNote.visible = conflicts.length > 0;
    }

    // The reply is the list as it is now; the engine's events (a run starts) refresh it again later.
    function apply() {
        var live = root.live;
        var choices = [];
        for (var i = 0; i < rows.count(); i++) {
            var row = rows.at(i);
            if (row.choosable) {
                choices.push({ file: row.file, keep: row.keep() });
            }
        }
        if (choices.length == 0) {
            return;
        }
        root.busy = true;
        Hub.call({ cmd: "pin.resolve", name: root.accountName, path: root.path, choices: choices }, function (ok, result, code, message) {
            if (!live.alive) {
                return;
            }
            root.busy = false;
            if (ok && result.conflicts.length == 0) {
                root.close();
            } else if (ok) {
                root.show(result.conflicts);
            } else {
                Hub.ops.say(Errors.errorText(code, message));
            }
        });
    }

    content: Page {
        titleBar: TitleBar {
            title: qsTr("Conflicts")
            dismissAction: ActionItem {
                title: qsTr("Cancel")
                enabled: !root.busy
                onTriggered: {
                    // Nothing to choose: close at once; else ask, as closing leaves every file as it is.
                    if (root.anyChoice) {
                        cancelDialog.show();
                    } else {
                        root.close();
                    }
                }
            }
            acceptAction: ActionItem {
                title: qsTr("Apply")
                enabled: root.anyChoice && !root.busy
                onTriggered: {
                    root.apply();
                }
            }
        }
        ScrollView {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                Label {
                    text: root.path
                    multiline: true
                    leftMargin: ui.du(2)
                    rightMargin: ui.du(2)
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.color: Color.create("#969696")
                }
                Label {
                    id: note
                    multiline: true
                    horizontalAlignment: HorizontalAlignment.Center
                    textStyle.color: Color.create("#969696")
                }
                Container {
                    id: rows
                    horizontalAlignment: HorizontalAlignment.Fill
                }
                ActivityIndicator {
                    running: root.busy
                    visible: root.busy
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(8)
                    preferredHeight: ui.du(8)
                }
                Container {
                    id: keepNote
                    visible: false
                    leftPadding: ui.du(2)
                    rightPadding: ui.du(2)
                    topPadding: ui.du(1)
                    bottomPadding: ui.du(1)
                    Label {
                        multiline: true
                        textStyle.base: SystemDefaults.TextStyles.SmallText
                        textStyle.color: Color.create("#969696")
                        text: qsTr("Choose the version to keep for each file, then Apply. The one you keep replaces the other on the phone and in the cloud at the next sync, which starts at once.")
                    }
                }
            }
        }
    }
    attachedObjects: [
        // Cancel keeps both versions of each file (the engine's copies stay), as with the setting Keep both.
        SystemDialog {
            id: cancelDialog
            title: qsTr("Cancel?")
            body: qsTr("Both versions of each file will be kept: the newer under its name, the other as a copy beside it.")
            confirmButton.label: qsTr("Keep both")
            cancelButton.label: qsTr("Back")
            onFinished: {
                if (value == SystemUiResult.ConfirmButtonSelection) {
                    Hub.ops.say(qsTr("Both versions kept. Resolve conflicts from the folder's menu at any time."));
                    root.close();
                }
            }
        },
        ComponentDefinition {
            id: rowDef
            source: "ConflictRow.qml"
        }
    ]
}
