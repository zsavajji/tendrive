import bb.cascades 1.4

// One "label: value" row of the account page's Details (made by AccountPage from a ComponentDefinition):
// a small grey label over a value that may take several lines. With `copy` the value is a read-only text
// area, so it can be selected and copied (the SFTP server key).
Container {
    id: root
    property string label: ""
    property string value: ""
    property bool copy: false

    topMargin: ui.du(1)
    Label {
        text: root.label
        multiline: true
        textStyle.base: SystemDefaults.TextStyles.SmallText
        textStyle.color: Color.create("#969696")
        bottomMargin: 0
    }
    Label {
        visible: !root.copy
        text: root.value
        multiline: true
        topMargin: 0
    }
    TextArea {
        visible: root.copy
        text: root.value
        editable: false
        backgroundVisible: false
        topMargin: 0
    }
}
