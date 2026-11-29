import bb.cascades 1.4
import "hub.js" as Hub
import "errors.js" as Errors

// The own OAuth client key of one service (`service`, a row of services.js, set before the page is pushed):
// KeyEntry holds the fields. The engine takes the first key it finds: the user's, then the one built into
// the app, then rclone's shared one (docs/protocol.md, "OAuth keys").
Page {
    id: root
    property variant service
    property variant live: null

    // Fixed bars: no hiding while the list or page scrolls.
    actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
    titleBar: TitleBar {
        scrollBehavior: TitleBarScrollBehavior.Sticky
        title: root.service ? root.service.title : ""
    }

    function setup() {
        var live = { alive: true };
        root.live = live;
        entry.serviceType = root.service.type;
        Hub.call({ cmd: "clients.get" }, function (ok, result, code, message) {
            if (!live.alive) {
                return;
            }
            if (!ok) {
                Hub.ops.say(Errors.errorText(code, message));
                return;
            }
            for (var i = 0; i < result.clients.length; i++) {
                if (result.clients[i].type == root.service.type) {
                    entry.show(result.clients[i]);
                }
            }
        });
    }

    function cleanup() {
        root.live.alive = false;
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
                multiline: true
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
                text: qsTr("Use your own app registration for a service instead of the shared one. Create the app at the service, register the redirect URL shown below, and paste its client ID and secret here.")
            }
            KeyEntry {
                id: entry
            }
        }
    }
}
