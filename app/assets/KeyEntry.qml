import bb.cascades 1.4
import "hub.js" as Hub
import "services.js" as Services
import "errors.js" as Errors

// One OAuth service on ServiceKeyPage and ServiceFormPage: where its key comes from now, the user's own client id and secret, the
// redirect URL to register in the user's app, and Save and Clear (clients.set). The page sets
// serviceType, then calls show() with the service's row of clients.get.
Container {
    id: root
    property string serviceType: ""
    property bool mine: false
    property bool saved: false
    property bool busy: false
    property string idText: ""
    property string secretText: ""

    function show(client) {
        root.mine = client.source == "user";
        root.saved = client.hasSecret === true;
        sourceLabel.text = Services.keySourceText(client.source);
        idField.text = client.source == "user" ? client.id : "";
        secretField.text = "";
        root.idText = idField.text; // a text set from here may not send textChanging
        root.secretText = "";
        redirect.text = client.redirect;
    }

    function change(id, secret, done) {
        root.busy = true;
        Hub.call({ cmd: "clients.set", type: root.serviceType, id: id, secret: secret }, function (ok, result, code, message) {
            root.busy = false;
            if (!ok) {
                Hub.ops.say(Errors.errorText(code, message));
                return;
            }
            for (var i = 0; i < result.clients.length; i++) {
                if (result.clients[i].type == root.serviceType) {
                    root.show(result.clients[i]);
                }
            }
            Hub.emit("clients", result.clients); // the settings page under this one refreshes its list
            Hub.ops.say(done);
        });
    }

    Label {
        id: sourceLabel
        textStyle.base: SystemDefaults.TextStyles.SmallText
        textStyle.fontSize: FontSize.Medium
        textStyle.color: Color.create("#969696")
    }
    Label {
        text: qsTr("Client ID")
        topMargin: ui.du(1)
        textStyle.base: SystemDefaults.TextStyles.SmallText
        textStyle.fontSize: FontSize.Medium
        textStyle.color: Color.create("#969696")
        bottomMargin: 0
    }
    TextField {
        id: idField
        input.flags: TextInputFlag.AutoCapitalizationOff | TextInputFlag.AutoCorrectionOff | TextInputFlag.SpellCheckOff | TextInputFlag.PredictionOff
        onTextChanging: {
            root.idText = text.replace(/^\s+|\s+$/g, "");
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
        id: secretField
        // Dropbox and Yandex sign in with PKCE and take no secret (docs/protocol.md, section 8).
        hintText: root.saved ? qsTr("Saved — leave empty to keep") : (root.serviceType == "dropbox" || root.serviceType == "yandex") ? qsTr("Not needed for this service") : ""
        inputMode: TextFieldInputMode.Password
        input.flags: TextInputFlag.AutoCapitalizationOff | TextInputFlag.AutoCorrectionOff | TextInputFlag.SpellCheckOff | TextInputFlag.PredictionOff
        onTextChanging: {
            root.secretText = text;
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
        id: redirect
        editable: false
        backgroundVisible: false
        topMargin: 0
    }
    // Dropbox refuses a PKCE sign-in (usePKCE, engine/clients.go) unless the app allows public clients.
    Label {
        text: qsTr("In your Dropbox app, Settings tab, set OAuth 2 → Allow public clients to Allow: Tendrive signs in with PKCE, which that switch controls.")
        visible: root.serviceType == "dropbox"
        multiline: true
        textStyle.base: SystemDefaults.TextStyles.SmallText
        textStyle.fontSize: FontSize.Medium
        textStyle.color: Color.create("#969696")
    }
    Container {
        layout: StackLayout {
            orientation: LayoutOrientation.LeftToRight
        }
        Button {
            text: qsTr("Save")
            enabled: root.idText != "" && !root.busy
            layoutProperties: StackLayoutProperties {
                spaceQuota: 1
            }
            onClicked: {
                root.change(root.idText, root.secretText, qsTr("Saved. Accounts of this service that use this key take it at Sign in again."));
            }
        }
        Button {
            text: qsTr("Clear")
            enabled: root.mine && !root.busy
            layoutProperties: StackLayoutProperties {
                spaceQuota: 1
            }
            onClicked: {
                root.change("", "", qsTr("Cleared. Accounts you already added keep working; Sign in again will need a key."));
            }
        }
    }
}
