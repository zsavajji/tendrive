import bb.cascades 1.4
import "hub.js" as Hub
import "errors.js" as Errors

// A folder of an account, as the engine lists it (`list`): its folders, a tap opens one, "Upload here" sends
// the shared files into it. Then the page shows the uploads' progress (the engine's upload events); the
// card can be closed meanwhile.
Page {
    id: root
    property string accountName: ""
    property string path: ""
    property bool uploading: false
    property variant ids: []
    property variant token: null

    function lastName() {
        var parts = root.path.split("/");
        return parts[parts.length - 1];
    }

    function setup() {
        Hub.call({ cmd: "list", name: root.accountName, path: root.path }, function (ok, result, code, message) {
            progress.visible = false;
            if (!ok) {
                note.text = Errors.errorText(code, message);
                return;
            }
            folders.append(result.dirs);
            note.text = result.dirs.length == 0 ? qsTr("No folders here.") : "";
        });
    }

    function cleanup() {
        Hub.off(root.token);
    }

    function uploadsNow() {
        var rows = [];
        for (var i = 0; i < Hub.uploads.length; i++) {
            var upload = Hub.uploads[i];
            if (root.ids.indexOf(upload.id) >= 0) {
                rows.push({ name: upload.file, detail: Errors.uploadText(upload) });
            }
        }
        sent.clear();
        sent.append(rows);
    }

    function sendHere() {
        progress.visible = true;
        Hub.call({ cmd: "upload", name: root.accountName, dir: root.path, files: share.files },
            function (ok, result, code, message) {
                progress.visible = false;
                if (!ok) {
                    Hub.ops.say(Errors.errorText(code, message));
                    return;
                }
                root.ids = result.ids;
                root.uploading = true;
                root.token = Hub.on("upload", root.uploadsNow);
                root.uploadsNow();
            });
    }

    // Fixed bars: no hiding while the list or page scrolls.
    actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
    titleBar: TitleBar {
        scrollBehavior: TitleBarScrollBehavior.Sticky
        title: root.path == "" ? root.accountName : root.lastName()
    }
    actions: [
        ActionItem {
            title: qsTr("Upload here")
            imageSource: "asset:///images/ic_upload.png"
            enabled: !root.uploading
            ActionBar.placement: ActionBarPlacement.Signature
            onTriggered: {
                root.sendHere();
            }
        },
        ActionItem {
            title: qsTr("Close")
            imageSource: "asset:///images/ic_cancel.png"
            ActionBar.placement: ActionBarPlacement.OnBar
            onTriggered: {
                share.done();
            }
        }
    ]
    Container {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill
        // The list and the note over each other: the note ("No folders here.", an error) in the middle of the page.
        Container {
            visible: !root.uploading
            layout: DockLayout {
            }
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            layoutProperties: StackLayoutProperties {
                spaceQuota: 1
            }
            Label {
                id: note
                multiline: true
                horizontalAlignment: HorizontalAlignment.Center
                verticalAlignment: VerticalAlignment.Center
                textStyle.textAlign: TextAlign.Center
                textStyle.color: Color.create("#969696")
            }
            ListView {
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Fill
                dataModel: ArrayDataModel {
                    id: folders
                }
                listItemComponents: [
                    ListItemComponent {
                        type: ""
                        StandardListItem {
                            title: ListItemData
                            imageSource: "asset:///images/ic_folder.png"
                        }
                    }
                ]
                onTriggered: {
                    var dir = folders.data(indexPath);
                    Hub.ops.open("folder", { accountName: root.accountName, path: root.path == "" ? dir : root.path + "/" + dir }, false);
                }
            }
        }
        Container {
            visible: root.uploading
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            layoutProperties: StackLayoutProperties {
                spaceQuota: 1
            }
            ListView {
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Fill
                dataModel: ArrayDataModel {
                    id: sent
                }
                listItemComponents: [
                    ListItemComponent {
                        type: ""
                        StandardListItem {
                            title: ListItemData.name
                            description: ListItemData.detail
                        }
                    }
                ]
            }
        }
        ActivityIndicator {
            id: progress
            running: visible
            horizontalAlignment: HorizontalAlignment.Center
            preferredWidth: ui.du(8)
            preferredHeight: ui.du(8)
        }
    }
}
