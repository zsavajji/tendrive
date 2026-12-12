import bb.cascades 1.4
import bb.system 1.2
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
    // The offline folders' sync interval in minutes (settings.get), 0 until it is known.
    property int syncMinutes: 0
    property variant syncChoices: [15, 30, 60, 180, 360, 720, 1440]
    // Offline folder syncs wait for Wi-Fi (settings.get); wifiKnown is false until the first settings.get answered.
    property bool wifiOnly: false
    property bool wifiKnown: false
    // Offline folders sync soon after a change on the phone (settings.get), and what a sync does with a file
    // changed on both sides: one of conflictModes, "" until known.
    property bool syncOnChange: true
    // Offline folders follow the cloud closely while the File Manager is open and the screen on (settings.get).
    property bool liveSync: true
    property string conflictMode: ""
    property variant conflictModes: ["ask", "keep", "local", "remote"]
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
                var at = 2; // "Every hour" for a missing or unknown value; a loop, not indexOf, on a variant list
                for (var i = 0; i < root.syncChoices.length; i++) {
                    if (root.syncChoices[i] == result.syncMinutes) {
                        at = i;
                    }
                }
                root.syncMinutes = root.syncChoices[at];
                syncEvery.selectedIndex = at;
                // The value first, then the button: its change handler then has nothing to save.
                root.wifiOnly = result.wifiOnly === true;
                wifiToggle.checked = root.wifiOnly;
                root.syncOnChange = result.syncOnChange !== false;
                changeToggle.checked = root.syncOnChange;
                root.liveSync = result.liveSync !== false;
                liveToggle.checked = root.liveSync;
                var mode = 0;
                for (var j = 0; j < root.conflictModes.length; j++) {
                    if (root.conflictModes[j] == result.conflictMode) {
                        mode = j;
                    }
                }
                root.conflictMode = root.conflictModes[mode];
                conflictPick.selectedIndex = mode;
                root.wifiKnown = true;
            }
        });
    }

    function wifiChanged(on) {
        if (!root.unlocked || !root.wifiKnown || on == root.wifiOnly) {
            return;
        }
        root.wifiOnly = on;
        Hub.call({ cmd: "settings.set", wifiOnly: on }, function (ok, result, code, message) {
            if (!ok) {
                root.loadSettings();
            }
        });
    }

    function changeSyncChanged(on) {
        if (!root.unlocked || !root.wifiKnown || on == root.syncOnChange) {
            return;
        }
        root.syncOnChange = on;
        Hub.call({ cmd: "settings.set", syncOnChange: on }, function (ok, result, code, message) {
            if (!ok) {
                root.loadSettings();
            }
        });
    }

    function liveChanged(on) {
        if (!root.unlocked || !root.wifiKnown || on == root.liveSync) {
            return;
        }
        root.liveSync = on;
        Hub.call({ cmd: "settings.set", liveSync: on }, function (ok, result, code, message) {
            if (!ok) {
                root.loadSettings();
            }
        });
    }

    function conflictModeChanged(index) {
        var mode = root.conflictModes[index];
        if (!root.unlocked || root.conflictMode == "" || mode === undefined || mode == root.conflictMode) {
            return;
        }
        root.conflictMode = mode;
        Hub.call({ cmd: "settings.set", conflictMode: mode }, function (ok, result, code, message) {
            if (!ok) {
                root.loadSettings();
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

    function syncChanged(index) {
        var n = root.syncChoices[index];
        if (!root.unlocked || root.syncMinutes == 0 || n === undefined || n == root.syncMinutes) {
            return;
        }
        root.syncMinutes = n;
        Hub.call({ cmd: "settings.set", syncMinutes: n }, function (ok, result, code, message) {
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
                bottomPadding: ui.du(1.5) // the switch clear of the grey line under it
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
            // A full-width DropDown on its own row, its title inside it: opening it pushes the page down
            // instead of stretching a row beside a label.
            Container {
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                bottomPadding: ui.du(1.5)
                DropDown {
                    id: transfers
                    title: qsTr("Parallel transfers")
                    horizontalAlignment: HorizontalAlignment.Fill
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
            Container {
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                bottomPadding: ui.du(1.5)
                DropDown {
                    id: syncEvery
                    title: qsTr("Offline folders sync")
                    horizontalAlignment: HorizontalAlignment.Fill
                    enabled: root.unlocked
                    onSelectedIndexChanged: {
                        root.syncChanged(selectedIndex);
                    }
                    // In the order of syncChoices.
                    Option {
                        text: qsTr("Every 15 minutes")
                    }
                    Option {
                        text: qsTr("Every 30 minutes")
                    }
                    Option {
                        text: qsTr("Every hour")
                    }
                    Option {
                        text: qsTr("Every 3 hours")
                    }
                    Option {
                        text: qsTr("Every 6 hours")
                    }
                    Option {
                        text: qsTr("Every 12 hours")
                    }
                    Option {
                        text: qsTr("Once a day")
                    }
                }
            }
            Container {
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                bottomPadding: ui.du(1.5) // the switch clear of the grey line under it
                Label {
                    text: qsTr("Wi-Fi only")
                    verticalAlignment: VerticalAlignment.Center
                    textStyle.base: SystemDefaults.TextStyles.PrimaryText
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                }
                ToggleButton {
                    id: wifiToggle
                    verticalAlignment: VerticalAlignment.Center
                    enabled: root.unlocked
                    onCheckedChanged: {
                        root.wifiChanged(checked);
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
                    text: qsTr("Folders kept offline also sync when the engine starts and when the network comes back. With Wi-Fi only, those syncs wait for Wi-Fi; Sync now and adding a folder run on any network. Shorter intervals use more data and battery.")
                }
            }
            Container {
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                bottomPadding: ui.du(1.5) // the switch clear of the grey line under it
                Label {
                    text: qsTr("Sync on change")
                    verticalAlignment: VerticalAlignment.Center
                    textStyle.base: SystemDefaults.TextStyles.PrimaryText
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                }
                ToggleButton {
                    id: changeToggle
                    verticalAlignment: VerticalAlignment.Center
                    checked: true
                    enabled: root.unlocked
                    onCheckedChanged: {
                        root.changeSyncChanged(checked);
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
                    text: qsTr("A folder kept offline syncs a few seconds after you add, change or delete a file in it on the phone.")
                }
            }
            Container {
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                bottomPadding: ui.du(1.5) // the switch clear of the grey line under it
                Label {
                    text: qsTr("Live sync in the File Manager")
                    verticalAlignment: VerticalAlignment.Center
                    textStyle.base: SystemDefaults.TextStyles.PrimaryText
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                }
                ToggleButton {
                    id: liveToggle
                    verticalAlignment: VerticalAlignment.Center
                    checked: true
                    enabled: root.unlocked
                    onCheckedChanged: {
                        root.liveChanged(checked);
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
                    text: qsTr("While the File Manager is open and the screen is on, your accounts and the folders kept offline follow the cloud: a change there shows at once with Dropbox, within seconds with Google Drive, OneDrive and Box, and within a minute with the other services.")
                }
            }
            Container {
                leftPadding: ui.du(2)
                rightPadding: ui.du(2)
                topPadding: ui.du(1)
                bottomPadding: ui.du(1.5)
                DropDown {
                    id: conflictPick
                    title: qsTr("Conflicts")
                    horizontalAlignment: HorizontalAlignment.Fill
                    enabled: root.unlocked
                    onSelectedIndexChanged: {
                        root.conflictModeChanged(selectedIndex);
                    }
                    // In the order of conflictModes.
                    Option {
                        text: qsTr("Ask")
                    }
                    Option {
                        text: qsTr("Keep both")
                    }
                    Option {
                        text: qsTr("Always the phone's")
                    }
                    Option {
                        text: qsTr("Always the cloud's")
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
                    text: qsTr("For a file changed both on the phone and in the cloud. Ask and Keep both keep the newer version under its name and the other as a copy beside it; Ask also offers to choose at once. The Always choices keep one side's version and delete the other.")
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
