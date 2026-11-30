import bb.cascades 1.4
import bb.cascades.pickers 1.0

// One field of a service's form, made by ServiceFormPage from a row of services.js (`spec`): a text or
// password field, a switch, a choice or a private key file. value() is what goes to remote.create; ""
// means "do not send".
Container {
    id: root
    property variant spec
    property string filePath: ""
    property string typed: ""
    property bool saved: false
    signal edited()

    function isFilled() {
        return !spec || !spec.required || root.saved || value() != "";
    }

    // Edit mode: the account keeps a password or a key that the form does not show.
    function setSaved(on) {
        root.saved = on;
    }

    function setValue(v) {
        if (!spec) {
            return;
        }
        if (spec.kind == "switch") {
            flag.checked = (v == "true");
        } else if (spec.kind == "choice") {
            for (var i = 0; i < spec.options.length; i++) {
                if (spec.options[i].value == v) {
                    drop.selectedIndex = i;
                }
            }
        } else if (spec.kind == "text" || spec.kind == "number" || spec.kind == "password") {
            field.text = v;
            root.typed = v;
        }
    }

    function value() {
        if (!spec) {
            return "";
        }
        if (spec.kind == "switch") {
            return flag.checked ? "true" : "";
        }
        if (spec.kind == "choice") {
            return drop.selectedValue ? String(drop.selectedValue) : "";
        }
        if (spec.kind == "file") {
            return root.filePath;
        }
        if (spec.kind == "password") {
            return root.typed;
        }
        return root.typed.replace(/^\s+|\s+$/g, "");
    }

    function fillOptions() {
        for (var i = 0; i < spec.options.length; i++) {
            var option = optionDef.createObject();
            option.text = spec.options[i].text;
            option.value = spec.options[i].value;
            drop.add(option);
        }
    }

    onSpecChanged: {
        if (spec && spec.kind == "choice") {
            root.fillOptions();
        }
    }

    topMargin: ui.du(2)
    Label {
        text: root.spec && root.spec.kind != "switch" && root.spec.kind != "choice" ? root.spec.label : ""
        textStyle.base: SystemDefaults.TextStyles.SmallText
        textStyle.fontSize: FontSize.Medium
        textStyle.color: Color.create("#969696")
        bottomMargin: 0
    }
    Container {
        visible: root.spec ? (root.spec.kind == "text" || root.spec.kind == "password" || root.spec.kind == "number") : false
        TextField {
            id: field
            hintText: root.spec && root.spec.kind == "password" && root.saved ? qsTr("Saved — leave empty to keep") : (root.spec && root.spec.hint ? root.spec.hint : "")
            inputMode: root.spec && root.spec.kind == "password" ? TextFieldInputMode.Password : TextFieldInputMode.Default
            input.flags: TextInputFlag.AutoCapitalizationOff | TextInputFlag.AutoCorrectionOff | TextInputFlag.SpellCheckOff | TextInputFlag.PredictionOff
            onTextChanging: {
                root.typed = text;
                root.edited();
            }
        }
    }
    Container {
        visible: root.spec ? root.spec.kind == "switch" : false
        layout: StackLayout {
            orientation: LayoutOrientation.LeftToRight
        }
        Label {
            text: root.spec && root.spec.kind == "switch" ? root.spec.label : ""
            multiline: true
            verticalAlignment: VerticalAlignment.Center
            layoutProperties: StackLayoutProperties {
                spaceQuota: 1
            }
        }
        ToggleButton {
            id: flag
            verticalAlignment: VerticalAlignment.Center
            onCheckedChanged: {
                root.edited();
            }
        }
    }
    Container {
        visible: root.spec ? root.spec.kind == "choice" : false
        DropDown {
            id: drop
            title: root.spec && root.spec.kind == "choice" ? root.spec.label : ""
            onSelectedIndexChanged: {
                root.edited();
            }
        }
    }
    Container {
        visible: root.spec ? root.spec.kind == "file" : false
        Button {
            text: root.filePath == "" && !root.saved ? qsTr("Choose file") : qsTr("Choose another file")
            onClicked: {
                picker.open();
            }
        }
        Label {
            text: qsTr("A key is saved")
            visible: root.saved && root.filePath == ""
            textStyle.base: SystemDefaults.TextStyles.SmallText
            textStyle.fontSize: FontSize.Medium
        }
        Label {
            text: root.filePath
            visible: root.filePath != ""
            multiline: true
            textStyle.base: SystemDefaults.TextStyles.SmallText
            textStyle.fontSize: FontSize.Medium
        }
    }
    attachedObjects: [
        ComponentDefinition {
            id: optionDef
            Option {
            }
        },
        FilePicker {
            id: picker
            mode: FilePickerMode.Picker
            type: FileType.Other
            title: qsTr("Private key")
            onFileSelected: {
                root.filePath = selectedFiles[0];
                root.edited();
            }
        }
    ]
}
