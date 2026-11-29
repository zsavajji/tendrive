import bb.cascades 1.4
import "hub.js" as Hub

// One of rclone's own questions (a Step of docs/protocol.md), laid out by its type: a yes/no question is
// answered with one of two buttons, a choice by tapping it in the list (its value is never shown: the first
// line of its help is the title, the rest the description), anything else in a text field with Next (the
// only case with that action; under the list when the question also takes free text). The answer goes with
// remote.answer.
Page {
    id: root
    property string accountName: ""
    property variant question
    property bool busy: false

    function isBool() {
        return question && question.type == "bool";
    }

    function hasChoices() {
        return question && !root.isBool() && question.choices && question.choices.length > 0;
    }

    function showField() {
        return question && !root.isBool() && (!root.hasChoices() || !question.exclusive);
    }

    // The non-empty lines of a text, trimmed.
    function textLines(text) {
        var parts = text ? String(text).split("\n") : [];
        var lines = [];
        for (var i = 0; i < parts.length; i++) {
            var line = parts[i].replace(/^\s+|\s+$/g, "");
            if (line != "") {
                lines.push(line);
            }
        }
        return lines;
    }

    function answer(value) {
        root.busy = true;
        Hub.call({ cmd: "remote.answer", name: root.accountName, state: root.question.state, result: value },
            function (ok, result, code, message) {
                root.busy = false;
                Hub.ops.step(ok, result, code, message, root.accountName);
            });
    }

    function setup() {
        if (!root.showField()) {
            root.removeAction(nextAction);
        } else if (!root.hasChoices()) {
            // With a list the default is one of its values, an internal one: the field starts empty.
            answerField.text = question["default"] ? String(question["default"]) : "";
        }
        if (root.hasChoices()) {
            var rows = [];
            for (var i = 0; i < question.choices.length; i++) {
                var lines = root.textLines(question.choices[i].help);
                rows.push({
                    value: question.choices[i].value,
                    title: lines.length > 0 ? lines[0] : question.choices[i].value,
                    description: lines.slice(1).join(" ")
                });
            }
            choices.append(rows);
        }
    }

    // Fixed bars: no hiding while the list or page scrolls.
    actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
    titleBar: TitleBar {
        scrollBehavior: TitleBarScrollBehavior.Sticky
        title: qsTr("Setting up %1").arg(root.accountName)
    }
    actions: ActionItem {
        id: nextAction
        title: qsTr("Next")
        imageSource: "asset:///images/ic_ok.png"
        ActionBar.placement: ActionBarPlacement.Signature
        enabled: !root.busy && !(root.question && root.question.required && answerField.text == "")
        onTriggered: {
            root.answer(answerField.text);
        }
    }

    Container {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill
        leftPadding: ui.du(2)
        rightPadding: ui.du(2)
        topPadding: ui.du(2)
        ScrollView {
            horizontalAlignment: HorizontalAlignment.Fill
            // The list of choices has the rest of the screen; a long text then scrolls in its own part.
            maxHeight: root.hasChoices() ? ui.du(24) : ui.du(200)
            Label {
                multiline: true
                text: root.question ? root.textLines(root.question.help).join("\n") : ""
                textStyle.base: SystemDefaults.TextStyles.TitleText
            }
        }
        Container {
            visible: root.isBool()
            horizontalAlignment: HorizontalAlignment.Fill
            topMargin: ui.du(4)
            Button {
                text: qsTr("Yes")
                horizontalAlignment: HorizontalAlignment.Fill
                enabled: !root.busy
                onClicked: {
                    root.answer("true");
                }
            }
            Button {
                text: qsTr("No")
                horizontalAlignment: HorizontalAlignment.Fill
                topMargin: ui.du(2)
                enabled: !root.busy
                onClicked: {
                    root.answer("false");
                }
            }
        }
        ListView {
            visible: root.hasChoices()
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            topMargin: ui.du(2)
            layoutProperties: StackLayoutProperties {
                spaceQuota: 1
            }
            dataModel: ArrayDataModel {
                id: choices
            }
            listItemComponents: [
                ListItemComponent {
                    type: ""
                    StandardListItem {
                        title: ListItemData.title
                        description: ListItemData.description
                    }
                }
            ]
            onTriggered: {
                root.answer(choices.data(indexPath).value);
            }
        }
        Container {
            visible: root.showField()
            topMargin: ui.du(2)
            Label {
                visible: root.hasChoices()
                text: qsTr("Or type it:")
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
                bottomMargin: 0
            }
            TextField {
                id: answerField
                inputMode: root.question && root.question.password ? TextFieldInputMode.Password : TextFieldInputMode.Default
                input.flags: TextInputFlag.AutoCapitalizationOff | TextInputFlag.AutoCorrectionOff | TextInputFlag.SpellCheckOff | TextInputFlag.PredictionOff
            }
        }
        ActivityIndicator {
            running: root.busy
            horizontalAlignment: HorizontalAlignment.Center
            preferredWidth: ui.du(8)
            preferredHeight: ui.du(8)
        }
    }
}
