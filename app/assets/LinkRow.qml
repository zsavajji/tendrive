import bb.cascades 1.4

// A row that opens a web address (About's links, the guide): the text in the primary colour, lit
// while pressed. The user picks the app that opens it (main.qml's "Open with", the last choice selected).
Container {
    id: row
    property string text
    property string url
    property bool pressed: false
    horizontalAlignment: HorizontalAlignment.Fill
    background: row.pressed ? Color.create("#33888888") : Color.Transparent
    topPadding: ui.du(1.5)
    leftPadding: ui.du(1.5)
    rightPadding: ui.du(1.5)
    bottomPadding: ui.du(1.5)
    Label {
        multiline: true
        text: row.text
        textFormat: TextFormat.Plain
        textStyle.color: ui.palette.primary
    }
    gestureHandlers: TapHandler {
        onTapped: {
            source.findBrowsers(row.url, true);
        }
    }
    onTouch: {
        row.pressed = event.isDown() || event.isMove();
    }
    onTouchExit: {
        row.pressed = false;
    }
}
