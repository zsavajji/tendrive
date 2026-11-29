import bb.cascades 1.4
import "hub.js" as Hub
import "services.js" as Services

// The application menu's Settings: Start at boot, parallel transfers, the passphrase, and the OAuth keys (one row per service,
// each opening ServiceKeyPage). It opens while the engine is locked; the keys then wait for the unlock.
Page {
    id: root
    property string mode: ""
    property bool unlocked: false
    property bool asked: false
    // The engine's limit of file transfers at once (settings.get), 0 until it is known.
    property int maxTransfers: 0
    // The last clients.get (an array), or null.
    property variant clients: null
    property variant tokens: []

    // Fixed bars: no hiding while the list or page scrolls.
    actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
    titleBar: TitleBar {
        scrollBehavior: TitleBarScrollBehavior.Sticky
        title: qsTr("Settings")
    }

    // Asks where the five OAuth services' keys come from and tells every subscriber (this page, and again
    // after ServiceKeyPage saves one). The engine must be unlocked.
    function loadClients() {
        root.asked = true;
        Hub.call({ cmd: "clients.get" }, function (ok, result, code, message) {
            if (ok) {
                Hub.emit("clients", result.clients);
            }
        });
    }

    function loadSettings() {
        Hub.call({ cmd: "settings.get" }, function (ok, result, code, message) {
            if (ok) {
                // The value first: selecting the row below runs transfersChanged, which then has nothing to save.
                root.maxTransfers = result.maxTransfers;
                transfers.selectedIndex = result.maxTransfers - 1;
            }
        });
    }

    function transfersChanged(n) {
        if (!root.unlocked || root.maxTransfers == 0 || n == root.maxTransfers) {
            return;
        }
        root.maxTransfers = n;
        Hub.call({ cmd: "settings.set", maxTransfers: n }, function (ok, result, code, message) {
            if (!ok) {
                root.loadSettings();
            }
        });
    }

    function gotClients(list) {
        root.clients = list;
        root.fill();
    }

    function gotVault(data) {
        root.mode = data.mode;
        root.unlocked = data.locked !== true;
        if (root.unlocked && !root.asked) {
            root.loadClients();
            root.loadSettings();
        }
        root.fill();
    }

    function sourceOf(type) {
        if (!root.clients) {
            return "";
        }
        for (var i = 0; i < root.clients.length; i++) {
            if (root.clients[i].type == type) {
                return root.clients[i].source;
            }
        }
        return "";
    }

    // The passphrase row and one row per OAuth service, made again on every change (a few rows).
    function fill() {
        passphraseRow.detail = root.mode == "passphrase" ? qsTr("On") : (root.mode == "" ? "" : qsTr("Off"));
        keyRows.removeAll();
        var all = Services.list();
        for (var i = 0; i < all.length; i++) {
            if (all[i].oauth) {
                var origin = root.sourceOf(all[i].type);
                var row = rowDef.createObject();
                row.title = all[i].title;
                row.icon = all[i].icon;
                row.detail = !root.unlocked ? qsTr("Locked") : (origin == "" ? "" : Services.keySourceText(origin));
                row.tapped.connect(root.keyOpener(all[i].type));
                keyRows.add(row);
            }
        }
    }

    // A row's tap: the service's key page, once the engine is unlocked.
    function keyOpener(type) {
        return function () {
            if (root.unlocked) {
                Hub.ops.open("servicekey", { service: Services.byType(type) }, false);
            }
        };
    }

    function setup() {
        root.unlocked = !Hub.info.locked;
        root.mode = Hub.info.mode;
        root.fill();
        root.tokens = [Hub.on("clients", root.gotClients), Hub.on("vault", root.gotVault)];
        // The mode: vault.get works while locked.
        Hub.call({ cmd: "vault.get" }, function (ok, result, code, message) {
            if (ok) {
                root.gotVault(result);
            }
        });
        if (root.unlocked) {
            root.loadClients();
            root.loadSettings();
        }
    }

    function cleanup() {
        for (var i = 0; i < root.tokens.length; i++) {
            Hub.off(root.tokens[i]);
        }
    }

    function startChanged(on) {
        if (on != source.bootStart) {
            source.setBootStart(on);
        }
    }

    // One scroll for the whole page: the settings, the passphrase and the keys.
    ScrollView {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill
        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            Header {
                title: qsTr("Start")
            }
            Container {
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                Label {
                    text: qsTr("Start at boot")
                    verticalAlignment: VerticalAlignment.Center
                    textStyle.base: SystemDefaults.TextStyles.PrimaryText
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                }
                ToggleButton {
                    verticalAlignment: VerticalAlignment.Center
                    checked: source.bootStart
                    onCheckedChanged: {
                        root.startChanged(checked);
                    }
                }
            }
            Container {
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                bottomPadding: ui.du(1)
                Label {
                    multiline: true
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.color: Color.create("#969696")
                    text: qsTr("Starts the engine a few minutes after the phone restarts, so your sources come back by themselves.")
                }
            }
            Container {
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                Label {
                    text: qsTr("Parallel transfers")
                    verticalAlignment: VerticalAlignment.Center
                    textStyle.base: SystemDefaults.TextStyles.PrimaryText
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                }
                DropDown {
                    id: transfers
                    verticalAlignment: VerticalAlignment.Center
                    preferredWidth: ui.du(20)
                    enabled: root.unlocked
                    onSelectedIndexChanged: {
                        root.transfersChanged(selectedIndex + 1);
                    }
                    Option {
                        text: "1"
                    }
                    Option {
                        text: "2"
                    }
                    Option {
                        text: "3"
                    }
                    Option {
                        text: "4"
                    }
                    Option {
                        text: "5"
                    }
                    Option {
                        text: "6"
                    }
                    Option {
                        text: "7"
                    }
                    Option {
                        text: "8"
                    }
                }
            }
            Container {
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                bottomPadding: ui.du(1)
                Label {
                    multiline: true
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.color: Color.create("#969696")
                    text: qsTr("How many files are sent or fetched at the same time. More is faster for many small files but needs more memory.")
                }
            }
            Header {
                title: qsTr("Security")
            }
            SettingsRow {
                id: passphraseRow
                title: qsTr("Passphrase")
                icon: "asset:///images/ic_edit.png"
                onTapped: {
                    Hub.ops.open("passphrase", {}, false);
                }
            }
            Header {
                title: qsTr("OAuth keys")
            }
            Container {
                id: keyRows
                horizontalAlignment: HorizontalAlignment.Fill
            }
        }
    }
    attachedObjects: [
        ComponentDefinition {
            id: rowDef
            source: "SettingsRow.qml"
        }
    ]
}
