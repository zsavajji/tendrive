import bb.cascades 1.4

// A row of the account page's Offline folders: the folder, how its last sync went (red when it needs
// attention) and where the copy is on the phone. A long press gives what can be done with it; the row is
// lit while pressed and while its menu is open. Plain rows (not a ListView) so the whole page scrolls as one.
Container {
    id: row
    property string title
    property string detail
    property bool problem: false
    property bool synced: false // the last run went well: the detail is green
    property string local
    property bool needsResync: false
    property int conflicts: 0
    property bool pressed: false
    property bool menuOpen: false
    signal syncNow()
    signal fullSync()
    signal resolve()
    signal stopKeeping()
    horizontalAlignment: HorizontalAlignment.Fill
    background: row.pressed || row.menuOpen ? Color.create("#33888888") : Color.Transparent
    onTouch: {
        row.pressed = event.isDown() || event.isMove();
    }
    onTouchExit: {
        row.pressed = false;
    }
    contextMenuHandler: ContextMenuHandler {
        id: menuHandler
        onVisualStateChanged: {
            row.menuOpen = menuHandler.visualState != ContextMenuVisualState.Hidden;
        }
    }
    contextActions: [
        ActionSet {
            title: row.title
            ActionItem {
                title: qsTr("Sync now")
                imageSource: "asset:///images/ic_sync.png"
                onTriggered: {
                    row.syncNow();
                }
            }
            ActionItem {
                title: qsTr("Full sync")
                imageSource: "asset:///images/ic_resync.png"
                enabled: row.needsResync
                onTriggered: {
                    row.fullSync();
                }
            }
            ActionItem {
                title: qsTr("Resolve conflicts")
                imageSource: "asset:///images/ic_conflict.png"
                enabled: row.conflicts > 0
                onTriggered: {
                    row.resolve();
                }
            }
            DeleteActionItem {
                title: qsTr("Stop keeping offline")
                imageSource: "asset:///images/ic_delete.png"
                onTriggered: {
                    row.stopKeeping();
                }
            }
        }
    ]
    topPadding: ui.du(1.5)
    bottomPadding: ui.du(1.5)
    leftPadding: ui.du(2)
    rightPadding: ui.du(2)
    Label {
        text: row.title
        bottomMargin: 0
        textStyle.base: SystemDefaults.TextStyles.PrimaryText
    }
    Label {
        text: row.detail
        multiline: true
        topMargin: 0
        bottomMargin: 0
        textStyle.base: SystemDefaults.TextStyles.SmallText
        textStyle.color: row.problem ? Color.create("#D60000") : row.synced ? Color.create("#4CB648") : Color.create("#969696")
    }
    Label {
        text: row.local
        multiline: true
        topMargin: 0
        textStyle.base: SystemDefaults.TextStyles.SmallText
        textStyle.color: Color.create("#969696")
    }
}
