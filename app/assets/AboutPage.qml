import bb.cascades 1.4
import "hub.js" as Hub

// About, from the swipe-down menu: the logo, the app's name and version, what it
// is, the engine (versions, memory, the memory patch offer), the author's GitHub, the open source
// libraries with their licences and the app's own licence, each opening in the browser.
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
        engine.text = qsTr("Engine %1").arg(Hub.info.version) + " · " + qsTr("rclone %1").arg(Hub.info.rclone);
        memory.text = Hub.info.memMB > 0 ? qsTr("The engine may use up to %1 MB.").arg(Hub.info.memMB) : qsTr("The engine's memory is not limited.");
    }
    ScrollView {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill
        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                topPadding: ui.du(3)
                leftPadding: ui.du(1.5)
                rightPadding: ui.du(1.5)
                bottomPadding: ui.du(1.5)
                // 16 du is the icon's own 144 px on the Q10.
                ImageView {
                    horizontalAlignment: HorizontalAlignment.Center
                    imageSource: "asset:///images/icon-144.png"
                    preferredWidth: ui.du(16)
                    preferredHeight: ui.du(16)
                    scalingMethod: ScalingMethod.AspectFit
                }
                Label {
                    horizontalAlignment: HorizontalAlignment.Center
                    bottomMargin: 0
                    text: "Tendrive"
                    textFormat: TextFormat.Plain
                    textStyle.base: SystemDefaults.TextStyles.BigText
                }
                Label {
                    horizontalAlignment: HorizontalAlignment.Center
                    topMargin: 0
                    text: appVersion
                    textFormat: TextFormat.Plain
                    textStyle.color: ui.palette.secondaryTextOnPlain
                }
            }
            Header {
                title: qsTr("About")
            }
            // Padding, not margins: margins only space siblings, never from the container's edge.
            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                topPadding: ui.du(1.5)
                leftPadding: ui.du(1.5)
                rightPadding: ui.du(1.5)
                bottomPadding: ui.du(1.5)
                Label {
                    horizontalAlignment: HorizontalAlignment.Fill
                    multiline: true
                    text: qsTr("Shows your cloud storage in the File Manager. The engine runs in the background; the files are fetched when you open them.")
                    textFormat: TextFormat.Plain
                }
            }
            Header {
                title: qsTr("Engine")
            }
            Container {
                horizontalAlignment: HorizontalAlignment.Fill
                topPadding: ui.du(1.5)
                leftPadding: ui.du(1.5)
                rightPadding: ui.du(1.5)
                bottomPadding: ui.du(1.5)
                Label {
                    id: engine
                    textFormat: TextFormat.Plain
                }
                Label {
                    id: memory
                    multiline: true
                    textFormat: TextFormat.Plain
                    textStyle.color: ui.palette.secondaryTextOnPlain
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
            }
            Header {
                title: qsTr("Developer")
            }
            LinkRow {
                text: "andreafagg.in"
                url: "https://andreafagg.in/"
            }
            LinkRow {
                text: "github.com/zsavajji"
                url: "https://github.com/zsavajji"
            }
            // What the engine is built from (engine/go.mod, the go-qnx toolchain), with their licences; a row
            // opens the project's page. Names and licences stay untranslated.
            Header {
                title: qsTr("Open source libraries")
            }
            LinkRow {
                text: "rclone v1.76.0 · MIT"
                url: "https://github.com/rclone/rclone"
            }
            LinkRow {
                text: "Go and go-qnx 1.27.4 · BSD 3-Clause"
                url: "https://github.com/zsavajji/go-qnx"
            }
            LinkRow {
                text: "Go x/crypto, x/net, x/sys, x/oauth2 · BSD 3-Clause"
                url: "https://cs.opensource.google/go/x"
            }
            LinkRow {
                text: "pkg/sftp · BSD 2-Clause"
                url: "https://github.com/pkg/sftp"
            }
            LinkRow {
                text: "cloudsoda/go-smb2 · BSD 2-Clause"
                url: "https://github.com/cloudsoda/go-smb2"
            }
            LinkRow {
                text: "HashiCorp go-cleanhttp, go-retryablehttp · MPL 2.0"
                url: "https://github.com/hashicorp/go-retryablehttp"
            }
            LinkRow {
                text: "Mozilla CA certificates (x509roots/fallback) · MPL 2.0"
                url: "https://wiki.mozilla.org/CA/Included_Certificates"
            }
            LinkRow {
                text: "rclone's other libraries · Apache 2.0, BSD, ISC, MIT"
                url: "https://github.com/rclone/rclone/blob/master/go.mod"
            }
            LinkRow {
                text: "headless-mem (authman-rlimit)"
                url: "https://github.com/zsavajji/authman-rlimit"
            }
            Header {
                title: qsTr("License")
            }
            LinkRow {
                text: "Tendrive · MIT"
                url: "https://opensource.org/license/mit"
            }
        }
    }
}
