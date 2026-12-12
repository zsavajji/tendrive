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
    property string keyId: "" // a new account without a default key: the Client ID typed for it
    property string keySecret: ""
    property string loadedId: "" // edit mode: the Client ID the account has now
    // The account's own key fields show in edit mode, and in a new account when its toggle is on (there is a default key).
    property bool ownKeyShown: root.service ? (root.service.oauth && (root.editName != "" || (root.keyKnown && !root.needsKey && ownKeyToggle.checked))) : false
    // The sign-in section: the service's fields, or the key of a new OAuth account once clients.get has answered.
    property bool keySectionShown: root.service ? (!root.service.oauth || root.editName != "" || root.keyKnown) : false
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
        enabled: root.valid && !root.busy && (!root.needsKey || root.keyId != "")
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
        keyRedirect.text = client.redirect;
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
        if (name.toLowerCase() == "tendrive") { // the folder in shared/ that holds the offline copies (pins.go)
            return qsTr("Tendrive keeps its offline folders under that name. Choose another.");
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
            var field = root.fieldList[i];
            var value = field.value();
            // The account's own key counts only while its toggle is on: what was typed before is not sent.
            if (value != "" && (!field.spec.ownKey || root.ownKeyShown)) {
                params[field.spec.key] = value;
            }
        }
        root.busy = true;
        if (!root.needsKey) {
            root.create(name, params);
            return;
        }
        // No default key yet: what was typed in the key inputs is saved as the service's default key first.
        Hub.call({ cmd: "clients.set", type: root.service.type, id: root.keyId, secret: root.keySecret }, function (ok, result, code, message) {
            if (!ok) {
                root.busy = false;
                Hub.ops.say(Errors.errorText(code, message));
                return;
            }
            Hub.emit("clients", result.clients); // Settings, if it is under this page, refreshes its list
            root.create(name, params);
        });
    }

    function create(name, params) {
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
                textStyle.fontSize: FontSize.Medium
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
                textStyle.fontSize: FontSize.Medium
                textStyle.color: Color.create("#D60000")
            }
            Divider {
                visible: root.keySectionShown
                topMargin: ui.du(1)
                bottomMargin: ui.du(1)
            }
            // The service's fields, or the sign-in key of an OAuth account.
            Container {
                visible: root.keySectionShown
                Label {
                    visible: root.editName != ""
                    multiline: true
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.fontSize: FontSize.Medium
                    textStyle.color: Color.create("#969696")
                    text: qsTr("Leave the Client ID empty to use the key from Settings.")
                }
                Label {
                    id: clientLine
                    visible: text != ""
                    multiline: true
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.fontSize: FontSize.Medium
                    textStyle.color: Color.create("#969696")
                }
                // The service's page of the guide, in the app the user picks ("Open with").
                Button {
                    text: qsTr("How to create your key")
                    visible: root.needsKey
                    horizontalAlignment: HorizontalAlignment.Fill
                    topMargin: ui.du(1)
                    onClicked: {
                        source.findBrowsers(Services.keysGuideUrl(root.service ? root.service.type : ""), true);
                    }
                }
                // No default key yet: the key to save as the service's default.
                Container {
                    visible: root.needsKey
                    Label {
                        text: qsTr("Client ID")
                        topMargin: ui.du(1)
                        textStyle.base: SystemDefaults.TextStyles.SmallText
                        textStyle.fontSize: FontSize.Medium
                        textStyle.color: Color.create("#969696")
                        bottomMargin: 0
                    }
                    TextField {
                        id: keyIdField
                        input.flags: TextInputFlag.AutoCapitalizationOff | TextInputFlag.AutoCorrectionOff | TextInputFlag.SpellCheckOff | TextInputFlag.PredictionOff
                        onTextChanging: {
                            root.keyId = text.replace(/^\s+|\s+$/g, "");
                        }
                    }
                    Label {
                        text: qsTr("Client secret")
                        textStyle.base: SystemDefaults.TextStyles.SmallText
                        textStyle.fontSize: FontSize.Medium
                        textStyle.color: Color.create("#969696")
                        bottomMargin: 0
                    }
                    TextField {
                        id: keySecretField
                        // Dropbox and Yandex sign in with PKCE and take no secret (docs/protocol.md, section 8).
                        hintText: root.service != null && (root.service.type == "dropbox" || root.service.type == "yandex") ? qsTr("Not needed for this service") : ""
                        inputMode: TextFieldInputMode.Password
                        input.flags: TextInputFlag.AutoCapitalizationOff | TextInputFlag.AutoCorrectionOff | TextInputFlag.SpellCheckOff | TextInputFlag.PredictionOff
                        onTextChanging: {
                            root.keySecret = text;
                        }
                    }
                    Label {
                        text: qsTr("Redirect URL to register in your app")
                        textStyle.base: SystemDefaults.TextStyles.SmallText
                        textStyle.fontSize: FontSize.Medium
                        textStyle.color: Color.create("#969696")
                        bottomMargin: 0
                    }
                    TextArea {
                        id: keyRedirect
                        editable: false
                        backgroundVisible: false
                        topMargin: 0
                    }
                    // Dropbox refuses a PKCE sign-in (usePKCE, engine/clients.go) unless the app allows public clients.
                    Label {
                        text: qsTr("In your Dropbox app, Settings tab, set OAuth 2 → Allow public clients to Allow: Tendrive signs in with PKCE, which that switch controls.")
                        visible: root.service != null && root.service.type == "dropbox"
                        multiline: true
                        textStyle.base: SystemDefaults.TextStyles.SmallText
                        textStyle.fontSize: FontSize.Medium
                        textStyle.color: Color.create("#969696")
                    }
                }
                // A default key exists: a different key for this account only if the user asks.
                Container {
                    visible: root.keyKnown && !root.needsKey && root.editName == ""
                    topMargin: ui.du(1)
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    Label {
                        text: qsTr("Use a different key for this account")
                        multiline: true
                        verticalAlignment: VerticalAlignment.Center
                        layoutProperties: StackLayoutProperties {
                            spaceQuota: 1
                        }
                    }
                    ToggleButton {
                        id: ownKeyToggle
                        verticalAlignment: VerticalAlignment.Center
                    }
                }
                Label {
                    visible: root.ownKeyShown && root.editName == ""
                    multiline: true
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.fontSize: FontSize.Medium
                    textStyle.color: Color.create("#969696")
                    text: qsTr("For example a second Google account: each Google account needs its own app.")
                }
                Container {
                    id: fields
                    visible: root.service && root.service.oauth ? root.ownKeyShown : true
                }
            }
            Divider {
                visible: root.hasAdvanced()
                topMargin: ui.du(1)
                bottomMargin: ui.du(1)
            }
            Container {
                visible: root.hasAdvanced()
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
                textStyle.fontSize: FontSize.Medium
                textStyle.color: Color.create("#969696")
                text: root.service && root.service.type == "drive" ? qsTr("Lets you pick a Shared Drive instead of My Drive.") : qsTr("Lets you pick a SharePoint site or another drive.")
            }
            Divider {
                visible: root.editName != ""
                topMargin: ui.du(1)
                bottomMargin: ui.du(1)
            }
            Container {
                visible: root.editName != ""
                Label {
                    text: qsTr("Icon in the File Manager")
                    textStyle.base: SystemDefaults.TextStyles.SmallText
                    textStyle.fontSize: FontSize.Medium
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
                    textStyle.fontSize: FontSize.Medium
                    textStyle.color: Color.create("#969696")
                    text: qsTr("The BlackBerry default comes back when the File Manager's cloud service next restarts.")
                }
            }
            Divider {
                visible: root.service ? root.service.oauth && root.editName == "" : false
                topMargin: ui.du(1)
                bottomMargin: ui.du(1)
            }
            Label {
                visible: root.service ? root.service.oauth && root.editName == "" : false
                multiline: true
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.fontSize: FontSize.Medium
                textStyle.color: Color.create("#969696")
                text: qsTr("You will sign in to the service on the next page.")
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
