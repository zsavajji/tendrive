import bb.cascades 1.4

// The service's sign-in page, pushed when the engine's signin event arrives. The page ends when the reply
// of the command that waits for it arrives (the main page pops it), or on Back, which cancels the sign-in.
// No WebView: the system WebKit is too old for Google, so the sign-in runs in a third-party browser. The page asks
// source for the apps that open http links; main.qml shows the list (this page may be gone before the answer).
Page {
    id: root
    property string signinUrl: ""
    property string accountName: ""
    property bool closing: false
    property bool isSignin: true

    // Fixed bars: no hiding while the list or page scrolls.
    actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
    titleBar: TitleBar {
        scrollBehavior: TitleBarScrollBehavior.Sticky
        title: qsTr("Sign in")
    }
    actions: ActionItem {
        title: qsTr("Open in browser")
        imageSource: "asset:///images/ic_browser.png"
        ActionBar.placement: ActionBarPlacement.OnBar
        onTriggered: {
            source.findBrowsers(root.signinUrl);
        }
    }
    // The sign-in URL is first set before the page is pushed and may change while it is open: each time, the
    // list of browsers comes up (main.qml shows it).
    onSigninUrlChanged: {
        if (root.signinUrl != "") {
            source.findBrowsers(root.signinUrl);
        }
    }
    Container {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Center
        leftPadding: ui.du(3)
        rightPadding: ui.du(3)
        Label {
            text: qsTr("Sign in to the service in your browser. Come back here when it says you are done.")
            multiline: true
            horizontalAlignment: HorizontalAlignment.Fill
            textStyle.textAlign: TextAlign.Center
        }
        Button {
            text: qsTr("Open in browser")
            horizontalAlignment: HorizontalAlignment.Center
            onClicked: {
                source.findBrowsers(root.signinUrl);
            }
        }
    }
}
