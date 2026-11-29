import bb.cascades 1.4
import bb.system 1.2
import "hub.js" as Hub
import "errors.js" as Errors

// The passphrase of the engine's accounts file: set, change or remove (vault.set). With one, the engine
// starts locked after a restart and the main page asks for it; without, the key stays on the phone.
Page {
    id: root
    property string mode: ""
    property bool busy: false
    property bool valid: false
    property string first: ""
    property string again: ""

    // Fixed bars: no hiding while the list or page scrolls.
    actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
    titleBar: TitleBar {
        scrollBehavior: TitleBarScrollBehavior.Sticky
        title: qsTr("Passphrase")
    }

    function setup() {
        Hub.call({ cmd: "vault.get" }, function (ok, result, code, message) {
            if (ok) {
                root.mode = result.mode;
            } else {
                Hub.ops.say(Errors.errorText(code, message));
            }
        });
    }

    function check() {
        var problem = "";
        if (root.first != "" && root.first.length < 8) {
            problem = qsTr("Use at least 8 characters.");
        } else if (root.again != "" && root.again != root.first) {
            problem = qsTr("The two passphrases are not the same.");
        }
        problemLabel.text = problem;
        root.valid = root.first.length >= 8 && root.first == root.again;
    }

    function change(passphrase, done) {
        root.busy = true;
        Hub.call({ cmd: "vault.set", passphrase: passphrase }, function (ok, result, code, message) {
            root.busy = false;
            if (!ok) {
                Hub.ops.say(Errors.errorText(code, message));
                return;
            }
            root.mode = result.mode;
            firstField.text = "";
            againField.text = "";
            root.first = ""; // a text set from here may not send textChanging
            root.again = "";
            root.check();
            Hub.ops.say(done);
        });
    }

    ScrollView {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill
        Container {
            leftPadding: ui.du(2)
            rightPadding: ui.du(2)
            topPadding: ui.du(2)
            bottomPadding: ui.du(2)
            Label {
                text: root.mode == "passphrase" ? qsTr("A passphrase is set.") : qsTr("No passphrase is set.")
                textStyle.base: SystemDefaults.TextStyles.TitleText
            }
            Label {
                multiline: true
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
                text: qsTr("With a passphrase, your sources stay empty after a restart until you unlock Tendrive. Without one, the key that protects your accounts stays on the phone.")
            }
            Label {
                text: qsTr("New passphrase")
                topMargin: ui.du(2)
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
                bottomMargin: 0
            }
            TextField {
                id: firstField
                inputMode: TextFieldInputMode.Password
                input.flags: TextInputFlag.AutoCapitalizationOff | TextInputFlag.AutoCorrectionOff | TextInputFlag.SpellCheckOff | TextInputFlag.PredictionOff
                onTextChanging: {
                    root.first = text;
                    root.check();
                }
            }
            Label {
                text: qsTr("Repeat the passphrase")
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
                bottomMargin: 0
            }
            TextField {
                id: againField
                inputMode: TextFieldInputMode.Password
                input.flags: TextInputFlag.AutoCapitalizationOff | TextInputFlag.AutoCorrectionOff | TextInputFlag.SpellCheckOff | TextInputFlag.PredictionOff
                onTextChanging: {
                    root.again = text;
                    root.check();
                }
            }
            Label {
                id: problemLabel
                multiline: true
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#D60000")
            }
            Button {
                text: root.mode == "passphrase" ? qsTr("Change passphrase") : qsTr("Set passphrase")
                enabled: root.valid && !root.busy
                horizontalAlignment: HorizontalAlignment.Center
                topMargin: ui.du(2)
                onClicked: {
                    root.change(root.first, qsTr("The passphrase is set."));
                }
            }
            Button {
                text: qsTr("Remove passphrase")
                visible: root.mode == "passphrase"
                enabled: !root.busy
                horizontalAlignment: HorizontalAlignment.Center
                onClicked: {
                    confirm.show();
                }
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
        SystemDialog {
            id: confirm
            title: qsTr("Remove the passphrase?")
            body: qsTr("The key will stay on the phone, and your sources will not need unlocking after a restart.")
            confirmButton.label: qsTr("Remove")
            cancelButton.label: qsTr("Cancel")
            onFinished: {
                if (value == SystemUiResult.ConfirmButtonSelection) {
                    root.change("", qsTr("The passphrase is removed."));
                }
            }
        }
    ]
}
