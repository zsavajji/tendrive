import bb.cascades 1.4
import "hub.js" as Hub
import "services.js" as Services
import "errors.js" as Errors

// The account name and the service's fields (services.js). `service` is set before the page is pushed,
// then the main page calls setup().
Page {
    id: root
    property variant service
    property string editName: ""
    property bool busy: false
    property bool valid: false
    property bool iconKnown: false
    property bool needsKey: false
    property bool keyKnown: false // clients.get has answered (a new OAuth account)
    property bool ownId: false // the account's own Client ID is filled
    property string loadedId: "" // edit mode: the Client ID the account has now
    // The account's own key fields show in edit mode, and in a new account once the default key exists.
    property bool ownKeyShown: root.service ? (root.service.oauth && (root.editName != "" || (root.keyKnown && !root.needsKey))) : false
    property variant token: null
    property variant fieldList: []

    // Drive and OneDrive only: rclone's own extra questions (a Shared Drive, a SharePoint site) are asked.
    function hasAdvanced() {
        return root.editName == "" && root.service && (root.service.type == "drive" || root.service.type == "onedrive");
    }

    // Fixed bars: no hiding while the list or page scrolls.
    actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
    titleBar: TitleBar {
        scrollBehavior: TitleBarScrollBehavior.Sticky
        title: root.editName != "" ? qsTr("Edit %1").arg(root.editName) : (root.service ? root.service.title : "")
    }
    actions: ActionItem {
        title: root.editName != "" ? qsTr("Save") : qsTr("Add")
        imageSource: root.editName != "" ? "asset:///images/ic_ok.png" : "asset:///images/ic_add.png"
        ActionBar.placement: ActionBarPlacement.Signature
        enabled: root.valid && !root.busy && (!root.needsKey || root.ownId)
        onTriggered: {
            root.submit();
        }
    }

    function setup() {
        nameField.text = root.editName != "" ? root.editName : Services.freeName(service.base, Hub.names());
        var made = [];
        for (var i = 0; i < service.fields.length; i++) {
            var field = fieldDef.createObject();
            field.spec = service.fields[i];
            field.edited.connect(root.fieldEdited);
            fields.add(field);
            made.push(field);
        }
        root.fieldList = made;
        root.check(nameField.text);
        if (root.editName != "") {
            root.load();
        } else if (service.oauth) {
            keyEntry.serviceType = service.type;
            root.token = Hub.on("clients", root.gotClients);
            root.showClient();
        }
    }

    function cleanup() {
        Hub.off(root.token);
    }

    function gotClients(list) {
        for (var i = 0; i < list.length; i++) {
            if (list[i].type == root.service.type) {
                root.showKey(list[i]);
            }
        }
    }

    // A new OAuth account: which client it will sign in with (the engine's chain, clients.get).
    function showClient() {
        Hub.call({ cmd: "clients.get" }, function (ok, result, code, message) {
            if (!ok) {
                return;
            }
            root.gotClients(result.clients);
        });
    }

    // Without the user's key the account cannot be added: the key is entered here.
    function showKey(client) {
        root.needsKey = client.source != "user";
        root.keyKnown = true;
        clientLine.text = root.needsKey ? qsTr("%1 needs your own app key. Create one with the guide below, then enter it here.").arg(root.service.title) : qsTr("Uses your own key");
        keyEntry.show(client);
    }

    // Edit mode: the account's saved details go into the fields; secrets only say they are saved.
    function load() {
        Hub.call({ cmd: "remote.get", name: root.editName }, function (ok, result, code, message) {
            if (!ok) {
                Hub.ops.say(Errors.errorText(code, message));
                return;
            }
            for (var i = 0; i < root.fieldList.length; i++) {
                var field = root.fieldList[i];
                field.setSaved(result.saved.indexOf(field.spec.key) >= 0);
                if (result.params[field.spec.key] !== undefined) {
                    field.setValue(result.params[field.spec.key]);
                }
            }
            root.loadedId = result.params.client_id !== undefined ? result.params.client_id : "";
            for (var j = 0; j < iconDrop.count(); j++) {
                if (iconDrop.at(j).value == result.icon) {
                    iconDrop.selectedIndex = j;
                }
            }
            root.iconKnown = true;
            root.check(nameField.text);
        });
    }

    function nameProblem(name) {
        if (!Services.validName(name)) {
            return qsTr("Use letters, digits, - and _, up to 32, starting with a letter or digit.");
        }
        if (Services.reservedName(name)) {
            return qsTr("The File Manager refuses names that start with OneDrive, Dropbox or Box. Choose another.");
        }
        var taken = Hub.names();
        for (var i = 0; i < taken.length; i++) {
            if (taken[i] != root.editName && taken[i].toLowerCase() == name.toLowerCase()) {
                return qsTr("That name is taken.");
            }
        }
        return "";
    }

    function check(name) {
        var problem = root.nameProblem(name);
        nameError.text = problem;
        var ok = problem == "";
        for (var i = 0; i < root.fieldList.length; i++) {
            if (!root.fieldList[i].isFilled()) {
                ok = false;
            }
        }
        root.valid = ok;
        root.ownId = root.fieldValue("client_id") != "";
    }

    // The value of the field with this option name, "" if there is none.
    function fieldValue(key) {
        for (var i = 0; i < root.fieldList.length; i++) {
            if (root.fieldList[i].spec.key == key) {
                return root.fieldList[i].value();
            }
        }
        return "";
    }

    function fieldEdited() {
        root.check(nameField.text);
    }

    function save() {
        var newName = nameField.text;
        var params = {};
        for (var i = 0; i < root.fieldList.length; i++) {
            var field = root.fieldList[i];
            var value = field.value();
            if (field.spec.kind == "switch") {
                params[field.spec.key] = value == "true" ? "true" : "false";
            } else if ((field.spec.kind != "password" && field.spec.kind != "file") || value != "") {
                params[field.spec.key] = value;
            }
        }
        var request = { cmd: "remote.update", name: root.editName, newName: newName, params: params };
        if (root.iconKnown && iconDrop.selectedValue) {
            request.icon = String(iconDrop.selectedValue);
        }
        // A new or changed key of an OAuth account is taken at the next sign-in.
        var newKey = root.service.oauth && (root.fieldValue("client_id") != root.loadedId || root.fieldValue("client_secret") != "");
        root.busy = true;
        Hub.call(request,
            function (ok, result, code, message) {
                root.busy = false;
                if (ok) {
                    Hub.ops.home();
                    Hub.ops.say(newKey ? qsTr("%1 is saved. Sign in again to use the new key.").arg(newName) : qsTr("%1 is saved.").arg(newName));
                } else if (code == "busy") {
                    Hub.ops.say(qsTr("This account cannot be changed while a sign-in or an upload is going on."));
                } else {
                    Hub.ops.say(Errors.errorText(code, message));
                }
            });
    }

    function submit() {
        if (root.editName != "") {
            root.save();
            return;
        }
        var name = nameField.text;
        var params = {};
        for (var i = 0; i < root.fieldList.length; i++) {
            var value = root.fieldList[i].value();
            if (value != "") {
                params[root.fieldList[i].spec.key] = value;
            }
        }
        root.busy = true;
        var request = { cmd: "remote.create", name: name, type: root.service.type, params: params };
        if (root.hasAdvanced() && advancedFlag.checked) {
            request.advanced = true;
        }
        Hub.call(request,
            function (ok, result, code, message) {
                root.busy = false;
                Hub.ops.step(ok, result, code, message, name);
            });
    }

    ScrollView {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill
        Container {
            leftPadding: ui.du(2)
            rightPadding: ui.du(2)
            topPadding: ui.du(1)
            bottomPadding: ui.du(2)
            Label {
                text: qsTr("Name in the File Manager")
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
                bottomMargin: 0
            }
            TextField {
                id: nameField
                input.flags: TextInputFlag.AutoCapitalizationOff | TextInputFlag.AutoCorrectionOff | TextInputFlag.SpellCheckOff | TextInputFlag.PredictionOff
                maximumLength: 32
                onTextChanging: {
                    root.check(text);
                }
            }
            Label {
                id: nameError
                multiline: true
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#D60000")
            }
            Label {
                visible: root.ownKeyShown
                multiline: true
                topMargin: ui.du(2)
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
                text: root.editName != "" ? qsTr("Leave the Client ID empty to use the key from Settings.") : qsTr("To use a different key for this account (for example a second Google account), enter it here. Leave empty to use the key from Settings.")
            }
            Container {
                id: fields
                visible: root.service && root.service.oauth ? root.ownKeyShown : true
            }
            Container {
                visible: root.editName != ""
                topMargin: ui.du(2)
                Label {
                    text: qsTr("Icon in the File Manager")
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.color: Color.create("#969696")
                    bottomMargin: 0
                }
                DropDown {
                    id: iconDrop
                    enabled: root.iconKnown
                    Option {
                        text: qsTr("Service logo")
                        value: "service"
                    }
                    Option {
                        text: qsTr("Tendrive")
                        value: "tendrive"
                    }
                    Option {
                        text: qsTr("BlackBerry default")
                        value: "system"
                    }
                }
                Label {
                    multiline: true
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.color: Color.create("#969696")
                    text: qsTr("The BlackBerry default comes back when the File Manager's cloud service next restarts.")
                }
            }
            Label {
                visible: root.service ? root.service.oauth && root.editName == "" : false
                multiline: true
                topMargin: ui.du(2)
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
                text: qsTr("You will sign in to the service on the next page.")
            }
            Container {
                visible: root.hasAdvanced()
                topMargin: ui.du(2)
                layout: StackLayout {
                    orientation: LayoutOrientation.LeftToRight
                }
                Label {
                    text: qsTr("Advanced setup")
                    multiline: true
                    verticalAlignment: VerticalAlignment.Center
                    layoutProperties: StackLayoutProperties {
                        spaceQuota: 1
                    }
                }
                ToggleButton {
                    id: advancedFlag
                    verticalAlignment: VerticalAlignment.Center
                }
            }
            Label {
                visible: root.hasAdvanced()
                multiline: true
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
                text: root.service && root.service.type == "drive" ? qsTr("Lets you pick a Shared Drive instead of My Drive.") : qsTr("Lets you pick a SharePoint site or another drive.")
            }
            Label {
                id: clientLine
                visible: text != ""
                multiline: true
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
            }
            LinkRow {
                text: qsTr("How to create your key")
                url: Services.keysGuideUrl(root.service ? root.service.type : "")
                visible: root.needsKey
            }
            KeyEntry {
                id: keyEntry
                visible: root.needsKey
            }
            ActivityIndicator {
                running: root.busy
                horizontalAlignment: HorizontalAlignment.Center
                preferredWidth: ui.du(8)
                preferredHeight: ui.du(8)
                topMargin: ui.du(2)
            }
        }
    }
    attachedObjects: [
        ComponentDefinition {
            id: fieldDef
            source: "ServiceField.qml"
        }
    ]
}
