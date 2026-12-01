import bb.cascades 1.4
import bb.system 1.2
import "hub.js" as Hub
import "services.js" as Services
import "errors.js" as Errors

// One account: its switch, its state and error, its details (the service, the connection, the storage),
// "Sign in again" (OAuth services) and "Remove".
Page {
    id: root
    property string accountName: ""
    property bool oauth: false
    property bool editable: false
    property bool busy: false
    property bool starting: false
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
        kindLabel.text = service ? service.title : remote.type;
        stateLabel.text = Errors.stateText(remote, source.master);
        problem.text = remote.enabled && !remote.serving ? remote.error : "";
        if (power.checked != remote.enabled) {
            power.checked = remote.enabled;
        }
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

    function remove() {
        root.busy = true;
        Hub.call({ cmd: "remote.delete", name: root.accountName }, function (ok, result, code, message) {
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
                confirm.show();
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
        SystemDialog {
            id: confirm
            title: qsTr("Remove %1?").arg(root.accountName)
            body: qsTr("The account leaves Tendrive and the File Manager. Nothing is deleted from the service.")
            confirmButton.label: qsTr("Remove")
            cancelButton.label: qsTr("Cancel")
            onFinished: {
                if (value == SystemUiResult.ConfirmButtonSelection) {
                    root.remove();
                }
            }
        }
    ]
}
