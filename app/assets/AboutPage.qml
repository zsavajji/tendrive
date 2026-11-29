import bb.cascades 1.4
import "hub.js" as Hub

// The versions: the app's, the engine's, rclone's, and the engine's memory limit.
Page {
    id: root
    // Fixed bars: no hiding while the list or page scrolls.
    actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
    titleBar: TitleBar {
        scrollBehavior: TitleBarScrollBehavior.Sticky
        title: qsTr("About")
    }
    // memMB under 100: the engine is under the 30 MB cap, or a patch not yet in force.
    property bool limited: false
    function setup() {
        limited = Hub.info.memMB > 0 && Hub.info.memMB < 100;
        engine.text = qsTr("Engine %1").arg(Hub.info.version);
        rclone.text = qsTr("rclone %1").arg(Hub.info.rclone);
        memory.text = Hub.info.memMB > 0 ? qsTr("The engine may use up to %1 MB.").arg(Hub.info.memMB) : qsTr("The engine's memory is not limited.");
    }
    ScrollView {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill
        Container {
            leftPadding: ui.du(2)
            rightPadding: ui.du(2)
            topPadding: ui.du(2)
            Label {
                text: "Tendrive " + appVersion
                textStyle.base: SystemDefaults.TextStyles.TitleText
            }
            Label {
                id: engine
            }
            Label {
                id: rclone
            }
            Label {
                id: memory
                multiline: true
            }
            // The offer: here only, never at launch.
            Container {
                visible: root.limited
                Label {
                    visible: memoryPatch.rootAvailable && !memoryPatch.installed
                    multiline: true
                    text: qsTr("The engine is limited to %1 MB. The memory patch raises it to 128 MB.").arg(Hub.info.memMB)
                }
                Container {
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    visible: memoryPatch.rootAvailable && !memoryPatch.installed
                    Button {
                        text: qsTr("Install the memory patch")
                        enabled: !memoryPatch.busy
                        onClicked: {
                            memoryPatch.install();
                        }
                    }
                    ActivityIndicator {
                        verticalAlignment: VerticalAlignment.Center
                        visible: memoryPatch.busy
                        running: memoryPatch.busy
                    }
                }
                // No root, or an install that failed: bound to the object, which outlives this page.
                Label {
                    visible: !memoryPatch.busy && !memoryPatch.installed && memoryPatch.headline != ""
                    multiline: true
                    text: memoryPatch.headline
                }
                Label {
                    visible: memoryPatch.installed
                    multiline: true
                    text: qsTr("The patch applies once Tendrive has closed. Close it once, then open it again.")
                }
                Container {
                    layout: StackLayout {
                        orientation: LayoutOrientation.LeftToRight
                    }
                    visible: memoryPatch.installed && memoryPatch.rootAvailable
                    Button {
                        text: qsTr("Close Tendrive")
                        enabled: !memoryPatch.busy
                        onClicked: memoryPatch.closeAll()
                    }
                    ActivityIndicator {
                        verticalAlignment: VerticalAlignment.Center
                        visible: memoryPatch.busy
                        running: memoryPatch.busy
                    }
                }
            }
            Label {
                multiline: true
                topMargin: ui.du(2)
                textStyle.base: SystemDefaults.TextStyles.SmallText
                textStyle.color: Color.create("#969696")
                text: qsTr("Shows your cloud storage in the File Manager. The engine runs in the background; the files are fetched when you open them.")
            }
        }
    }
}
