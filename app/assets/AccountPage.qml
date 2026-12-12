import bb.cascades 1.4
import bb.system 1.2
import bb.cascades.pickers 1.0
import "hub.js" as Hub
import "services.js" as Services
import "errors.js" as Errors

// One account: its switch, its state and error, its offline folders, its details (the service, the
// connection, the storage), "Sign in again" (OAuth services) and "Remove".
Page {
    id: root
    property string accountName: ""
    property bool oauth: false
    property bool editable: false
    property bool busy: false
    property bool starting: false
    property bool accountEnabled: false
    // The offline folder whose menu the user opened (its dialogs act on it).
    property variant pin: null
    property variant token: null
    // The details: remote.get (params, hostKey), clients.get (the sign-in key) and remote.about (the storage).
    // `live` is a plain object the callbacks hold: a reply that comes after the page was popped finds it off.
    property variant live: null
    property variant params: null
    property string hostKey: ""
    property string keySource: ""
    property bool ownKey: false
    property variant about: null
    property string aboutState: "" // "", "loading", "ok", "unsupported", "error"
    property string aboutError: ""
    property bool aboutAsked: false
    property variant cacheToken: null
    property real cacheBytes: -2 // -2: not asked yet or measuring, -1: not available, 0 or more: bytes

    function refresh() {
        var remote = Hub.remoteByName(root.accountName);
        if (!remote) {
            return;
        }
        var service = Services.byType(remote.type);
        root.oauth = service ? service.oauth : false;
        root.starting = source.master && remote.enabled && !remote.serving && remote.error == "";
        root.editable = service != null;
        root.accountEnabled = remote.enabled;
        kindLabel.text = service ? service.title : remote.type;
        stateLabel.text = Errors.stateText(remote, source.master);
        problem.text = remote.enabled && !remote.serving ? remote.error : "";
        if (power.checked != remote.enabled) {
            power.checked = remote.enabled;
        }
        root.showPins(remote);
        // The storage is asked once, when the account serves (not on a timer).
        if (!root.aboutAsked && remote.serving) {
            root.loadAbout();
        } else {
            root.showDetails();
        }
    }

    function setup() {
        root.live = { alive: true };
        root.refresh();
        root.token = Hub.on("remotes", root.refresh);
        root.cacheToken = Hub.on("cache", root.cacheMeasured);
        source.measureCache(root.accountName);
        root.loadDetails();
    }

    function cacheMeasured(data) {
        if (data.name == root.accountName) {
            root.cacheBytes = data.bytes;
            root.showDetails();
        }
    }

    function cleanup() {
        root.live.alive = false;
        Hub.off(root.token);
        Hub.off(root.cacheToken);
    }

    function loadDetails() {
        var live = root.live;
        Hub.call({ cmd: "remote.get", name: root.accountName }, function (ok, result, code, message) {
            if (!live.alive || !ok) {
                return; // without it the page shows what it already knows
            }
            root.params = result.params;
            root.hostKey = result.hostKey ? result.hostKey : "";
            root.ownKey = result.ownKey === true;
            root.showDetails();
        });
        var remote = Hub.remoteByName(root.accountName);
        if (remote && root.oauth) {
            Hub.call({ cmd: "clients.get" }, function (ok, result, code, message) {
                if (!live.alive || !ok) {
                    return;
                }
                for (var i = 0; i < result.clients.length; i++) {
                    if (result.clients[i].type == remote.type) {
                        root.keySource = result.clients[i].source;
                    }
                }
                root.showDetails();
            });
        }
    }

    function loadAbout() {
        var live = root.live;
        root.aboutAsked = true;
        root.aboutState = "loading";
        root.showDetails();
        Hub.call({ cmd: "remote.about", name: root.accountName }, function (ok, result, code, message) {
            if (!live.alive) {
                return;
            }
            if (!ok) {
                root.aboutState = "error";
                root.aboutError = Errors.errorText(code, message);
            } else if (result.supported !== true) {
                root.aboutState = "unsupported";
            } else {
                root.about = result;
                root.aboutState = "ok";
            }
            root.showDetails();
        });
    }

    function addRow(label, value, copy) {
        var row = rowDef.createObject();
        row.label = label;
        row.value = value;
        row.copy = copy;
        details.add(row);
    }

    // The value of a form field as the user would read it: a choice by its text, a switch as Yes or No.
    function fieldText(field, value) {
        if (field.kind == "switch") {
            return value == "true" ? qsTr("Yes") : qsTr("No");
        }
        if (field.kind == "choice") {
            for (var i = 0; i < field.options.length; i++) {
                if (field.options[i].value == value) {
                    return field.options[i].text;
                }
            }
        }
        return value;
    }

    // A pin that needs the user's attention (a full sync, a failed run, files to settle) is shown in red.
    function pinProblem(pin) {
        return pin.conflicts > 0 || (!pin.running && (pin.needsResync || pin.error != ""));
    }

    function pinDetail(pin) {
        var text;
        if (pin.running) {
            text = qsTr("Syncing…");
        } else if (pin.needsResync) {
            text = qsTr("Needs a full sync");
        } else if (pin.deletes > 0) {
            text = qsTr("%n deleted files wait for your OK", "", pin.deletes);
        } else if (pin.error != "") {
            text = pin.error;
        } else if (pin.lastRun == "") {
            text = qsTr("Waiting to sync");
        } else {
            text = qsTr("Synced %1").arg(Errors.timeText(pin.lastRun));
        }
        if (pin.conflicts > 0) {
            text += ", " + qsTr("%n conflicts", "", pin.conflicts);
        }
        return text;
    }

    // One row per offline folder, made again on every change (a few rows).
    function showPins(remote) {
        pinRows.removeAll();
        var pins = remote.pins ? remote.pins : [];
        noPins.visible = pins.length == 0;
        for (var i = 0; i < pins.length; i++) {
            var row = pinDef.createObject();
            row.title = pins[i].path;
            row.detail = root.pinDetail(pins[i]);
            row.problem = root.pinProblem(pins[i]);
            row.synced = !row.problem && !pins[i].running && pins[i].lastRun != "";
            row.local = pins[i].local;
            row.needsResync = pins[i].needsResync;
            row.conflicts = pins[i].conflicts;
            row.syncNow.connect(root.pinAction(pins[i], "sync"));
            row.fullSync.connect(root.pinAction(pins[i], "resync"));
            row.resolve.connect(root.pinAction(pins[i], "resolve"));
            row.stopKeeping.connect(root.pinAction(pins[i], "stop"));
            pinRows.add(row);
        }
    }

    // A choice of a row's long-press menu, for that folder.
    function pinAction(pin, choice) {
        return function () {
            root.pin = pin;
            root.pinChosen(choice);
        };
    }

    function pinChosen(choice) {
        if (choice == "sync" && root.pin.deletes > 0) {
            Hub.ops.askDeletes(root.accountName, root.pin);
        } else if (choice == "sync") {
            root.pinCall({ cmd: "pin.sync", name: root.accountName, path: root.pin.path });
        } else if (choice == "resolve") {
            Hub.ops.resolve(root.accountName, root.pin.path);
        } else if (choice == "resync") {
            resyncDialog.title = qsTr("Full sync of %1?").arg(root.pin.path);
            resyncDialog.show();
        } else {
            stopDialog.title = qsTr("Stop keeping %1 offline?").arg(root.pin.path);
            stopDialog.show();
        }
    }

    // A pin command: the engine's events show what happened, only a failure needs saying.
    function pinCall(command) {
        Hub.call(command, function (ok, result, code, message) {
            if (!ok) {
                Hub.ops.say(Errors.errorText(code, message));
            }
        });
    }

    // The folder the picker chose, as a path in the account: below the account's File Manager folder
    // (its link in shared/, or todtm's mount it points at). Anything else is not this account's.
    function pickedFolder(files) {
        var picked = files.length > 0 ? String(files[0]) : "";
        console.log("folder picker: " + picked);
        while (picked.length > 1 && picked.charAt(picked.length - 1) == "/") {
            picked = picked.substring(0, picked.length - 1);
        }
        var path = "";
        var prefixes = ["/accounts/1000/shared/" + root.accountName + "/", "/fs/mounts/" + root.accountName + "/"];
        for (var i = 0; i < prefixes.length && path == ""; i++) {
            var at = picked.indexOf(prefixes[i]);
            if (at >= 0) {
                path = picked.substring(at + prefixes[i].length);
            }
        }
        if (path == "") {
            Hub.ops.say(qsTr("Choose a folder inside %1.").arg(root.accountName));
            return;
        }
        root.pinCall({ cmd: "pin.add", name: root.accountName, path: path });
    }

    function stopKeeping(deleteLocal) {
        root.pinCall({ cmd: "pin.remove", name: root.accountName, path: root.pin.path, deleteLocal: deleteLocal });
    }

    function showDetails() {
        details.removeAll();
        var remote = Hub.remoteByName(root.accountName);
        if (!remote) {
            return;
        }
        var service = Services.byType(remote.type);
        root.addRow(qsTr("Service"), service ? service.title : remote.type, false);
        root.addRow(qsTr("State"), Errors.stateText(remote, source.master), false);
        root.addRow(qsTr("Local port"), String(remote.port), false);
        if (source.master && remote.enabled) {
            root.addRow(qsTr("File Manager folder"), "/accounts/1000/shared/" + remote.name, false);
        }
        // The connection: the form's fields, without the secrets, the key file and the account's own OAuth key.
        if (service && root.params) {
            for (var i = 0; i < service.fields.length; i++) {
                var field = service.fields[i];
                var value = root.params[field.key];
                if (!field.ownKey && field.kind != "password" && field.kind != "file" && value !== undefined && value != "") {
                    root.addRow(field.label, root.fieldText(field, value), false);
                }
            }
        }
        if (service && service.oauth && root.ownKey) {
            root.addRow(qsTr("Sign-in key"), qsTr("This account's own key"), false);
        } else if (service && service.oauth && root.keySource != "") {
            root.addRow(qsTr("Sign-in key"), Services.keySourceText(root.keySource), false);
        }
        if (root.hostKey != "") {
            root.addRow(qsTr("Server key"), root.hostKey, true);
        }
        root.showStorage();
        if (root.cacheBytes == -2) {
            root.addRow(qsTr("File Manager cache"), qsTr("Loading…"), false);
        } else if (root.cacheBytes < 0) {
            root.addRow(qsTr("File Manager cache"), qsTr("Not available right now"), false);
        } else if (root.cacheBytes == 0) {
            root.addRow(qsTr("File Manager cache"), qsTr("Empty"), false);
        } else {
            root.addRow(qsTr("File Manager cache"), Errors.sizeText(root.cacheBytes), false);
        }
    }

    function showStorage() {
        if (root.aboutState == "loading") {
            root.addRow(qsTr("Storage"), qsTr("Loading…"), false);
        } else if (root.aboutState == "unsupported") {
            root.addRow(qsTr("Storage"), qsTr("Not reported by this service"), false);
        } else if (root.aboutState == "error") {
            root.addRow(qsTr("Storage"), root.aboutError, false);
        } else if (root.aboutState == "ok") {
            var a = root.about;
            var used = a.used;
            if (used === undefined && a.total !== undefined && a.free !== undefined) {
                used = a.total - a.free;
            }
            if (used === undefined && a.free === undefined && a.trashed === undefined) {
                root.addRow(qsTr("Storage"), qsTr("Not reported by this service"), false);
            }
            if (used !== undefined) {
                root.addRow(qsTr("Used"), a.total !== undefined ? qsTr("%1 of %2").arg(Errors.sizeText(used)).arg(Errors.sizeText(a.total)) : Errors.sizeText(used), false);
            }
            if (a.free !== undefined) {
                root.addRow(qsTr("Free"), Errors.sizeText(a.free), false);
            }
            if (a.trashed !== undefined) {
                root.addRow(qsTr("Trash"), Errors.sizeText(a.trashed), false);
            }
        }
    }

    function signInAgain() {
        root.busy = true;
        Hub.call({ cmd: "remote.signin", name: root.accountName }, function (ok, result, code, message) {
            root.busy = false;
            Hub.ops.step(ok, result, code, message, root.accountName);
        });
    }

    // With offline folders the dialog also offers to delete their files: they may hold changes not synced yet.
    function askRemove() {
        var remote = Hub.remoteByName(root.accountName);
        var offline = remote && remote.pins && remote.pins.length > 0;
        confirm.body = offline ? qsTr("The account leaves Tendrive and the File Manager. Nothing is deleted from the service.") + "\n\n"
            + qsTr("Its offline folders stay on the phone unless you delete them; they may hold changes not synced yet.")
            : qsTr("The account leaves Tendrive and the File Manager. Nothing is deleted from the service.");
        confirm.customButton.label = offline ? qsTr("Remove and delete offline files") : "";
        confirm.show();
    }

    function remove(deleteLocal) {
        root.busy = true;
        var command = { cmd: "remote.delete", name: root.accountName };
        if (deleteLocal) {
            command.deleteLocal = true;
        }
        Hub.call(command, function (ok, result, code, message) {
            root.busy = false;
            if (ok) {
                Hub.ops.pop();
            } else {
                Hub.ops.say(Errors.errorText(code, message));
            }
        });
    }

    // Fixed bars: no hiding while the list or page scrolls.
    actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
    titleBar: TitleBar {
        scrollBehavior: TitleBarScrollBehavior.Sticky
        title: root.accountName
    }
    actions: [
        ActionItem {
            title: qsTr("Edit")
            imageSource: "asset:///images/ic_edit.png"
            enabled: root.editable && !root.busy
            ActionBar.placement: ActionBarPlacement.OnBar
            onTriggered: {
                var remote = Hub.remoteByName(root.accountName);
                if (remote) {
                    Hub.ops.open("form", { service: Services.byType(remote.type), editName: root.accountName }, false);
                }
            }
        },
        ActionItem {
            title: qsTr("Sign in again")
            imageSource: "asset:///images/ic_signin.png"
            enabled: root.oauth && !root.busy
            ActionBar.placement: ActionBarPlacement.OnBar
            onTriggered: {
                root.signInAgain();
            }
        },
        ActionItem {
            title: qsTr("Keep a folder offline")
            imageSource: "asset:///images/ic_folder.png"
            enabled: root.accountEnabled && !root.busy
            ActionBar.placement: ActionBarPlacement.InOverflow
            onTriggered: {
                // The File Manager's own picker, opened in the account's source (todtm's mount of it).
                folderPicker.directories = ["/accounts/1000/shared/" + root.accountName];
                folderPicker.open();
            }
        },
        ActionItem {
            title: qsTr("Free up space")
            imageSource: "asset:///images/ic_clear.png"
            enabled: !source.busy
            ActionBar.placement: ActionBarPlacement.InOverflow
            onTriggered: {
                source.freeAccountSpace(root.accountName);
            }
        },
        DeleteActionItem {
            title: qsTr("Remove")
            imageSource: "asset:///images/ic_delete.png"
            enabled: !root.busy
            onTriggered: {
                root.askRemove();
            }
        }
    ]
    ScrollView {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill
        Container {
            Container {
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(2)
                Container {
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    Label {
                        text: qsTr("Enabled")
                        verticalAlignment: VerticalAlignment.Center
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                    }
                    ToggleButton {
                        id: power
                        enabled: !root.starting
                        verticalAlignment: VerticalAlignment.Center
                        onCheckedChanged: {
                            var remote = Hub.remoteByName(root.accountName);
                            if (remote && checked != remote.enabled) {
                                Hub.call({ cmd: "remote.set", name: root.accountName, enabled: checked },
                                    function (ok, result, code, message) {
                                        if (ok) {
                                            Hub.applyRemote(result);
                                        } else {
                                            Hub.ops.say(Errors.errorText(code, message));
                                            root.refresh();
                                        }
                                    });
                            }
                        }
                    }
                }
                Label {
                    id: kindLabel
                    topMargin: ui.du(2)
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.color: Color.create("#969696")
                }
                Label {
                    id: stateLabel
                }
                Label {
                    id: problem
                    multiline: true
                    textStyle.color: Color.create("#D60000")
                }
                ActivityIndicator {
                    running: root.busy
                    horizontalAlignment: HorizontalAlignment.Center
                    preferredWidth: ui.du(8)
                    preferredHeight: ui.du(8)
                }
            }
            Header {
                title: qsTr("Offline folders")
            }
            // Space under the list (or its "no folder" note) before the Details header.
            Container {
                id: pinRows
                horizontalAlignment: HorizontalAlignment.Fill
                bottomPadding: ui.du(2)
            }
            Container {
                id: noPins
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                bottomPadding: ui.du(3)
                Label {
                    multiline: true
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.color: Color.create("#969696")
                    text: qsTr("No folder is kept offline. Folders kept offline are real files on the phone, synced both ways, usable without a network.")
                }
            }
            Header {
                title: qsTr("Details")
            }
            Container {
                id: details
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                bottomPadding: ui.du(2)
            }
        }
    }
    attachedObjects: [
        ComponentDefinition {
            id: rowDef
            source: "DetailRow.qml"
        },
        FilePicker {
            id: folderPicker
            mode: FilePickerMode.SaverMultiple // a destination: the user chooses a folder
            type: FileType.Other
            // Folders only: a pattern no file has hides the files (the filter applies to files, not folders).
            // The picker's own "New folder" stays: the API has no way to hide it, and it works.
            filter: ["*.tendrive-folders-only"]
            title: qsTr("Keep offline")
            onFileSelected: {
                root.pickedFolder(selectedFiles);
            }
        },
        ComponentDefinition {
            id: pinDef
            source: "PinRow.qml"
        },
        SystemDialog {
            id: confirm
            title: qsTr("Remove %1?").arg(root.accountName)
            confirmButton.label: qsTr("Remove")
            cancelButton.label: qsTr("Cancel")
            onFinished: {
                if (value == SystemUiResult.ConfirmButtonSelection) {
                    root.remove(false);
                } else if (value == SystemUiResult.CustomButtonSelection) {
                    root.remove(true);
                }
            }
        },
        SystemDialog {
            id: resyncDialog
            body: qsTr("The cloud's version wins for every file that differs. Files only on the phone are kept and uploaded.")
            confirmButton.label: qsTr("Full sync")
            cancelButton.label: qsTr("Cancel")
            onFinished: {
                if (value == SystemUiResult.ConfirmButtonSelection) {
                    root.pinCall({ cmd: "pin.sync", name: root.accountName, path: root.pin.path, resync: true });
                }
            }
        },
        SystemDialog {
            id: stopDialog
            body: qsTr("Delete the copy on the phone too? It may hold changes not synced yet.")
            confirmButton.label: qsTr("Keep the files")
            customButton.label: qsTr("Delete the files")
            cancelButton.label: qsTr("Cancel")
            onFinished: {
                if (value == SystemUiResult.ConfirmButtonSelection) {
                    root.stopKeeping(false);
                } else if (value == SystemUiResult.CustomButtonSelection) {
                    root.stopKeeping(true);
                }
            }
        }
    ]
}
