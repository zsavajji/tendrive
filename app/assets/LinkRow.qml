import bb.cascades 1.4

// A row that opens a web address (About's links): the text in the primary colour, lit
// while pressed. It opens in the browser last picked for a sign-in, else the phone's own.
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
            var browser = source.lastBrowser();
            if (browser != "") {
                source.openWith(browser, row.url);
            } else {
                source.openBrowser(row.url);
            }
        }
    }
    onTouch: {
        row.pressed = event.isDown() || event.isMove();
    }
    onTouchExit: {
        row.pressed = false;
    }
}
