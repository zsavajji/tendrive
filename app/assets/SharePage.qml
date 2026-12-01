import bb.cascades 1.4
import "hub.js" as Hub
import "errors.js" as Errors
import "services.js" as Services

// The Share target, the scene when the UI is started as a card. The user picks an account, then a folder
// (FolderPage), then watches the uploads; the engine goes on when the card is closed.
NavigationPane {
    id: nav

    function openPage(kind, props, replaceSignin) {
        var page = folderDef.createObject();
        if (!page) {
            return null;
        }
        for (var key in props) {
            page[key] = props[key];
        }
        if (page.setup) {
            page.setup();
        }
        nav.push(page);
        return page;
    }

    function refill() {
        var rows = [];
        for (var i = 0; i < Hub.remotes.length; i++) {
            var remote = Hub.remotes[i];
            if (!remote.enabled) {
                continue;
            }
            var service = Services.byType(remote.type);
            rows.push({ name: remote.name, icon: service ? service.icon : "", detail: Errors.stateText(remote, tendriveOn) });
        }
        accounts.clear();
        accounts.append(rows);
        note.text = !link.connected ? qsTr("Starting the engine...") :
            (share.files.length == 0 ? qsTr("There is nothing to upload.") :
            (Hub.info.locked ? qsTr("Tendrive is locked. Open it and unlock it first.") :
            (rows.length == 0 ? qsTr("No service is on. Turn one on in Tendrive.") : "")));
    }

    // The card goes off screen: the next share starts from the accounts again.
    function reset() {
        nav.navigateTo(first);
    }

    onPopTransitionEnded: {
        if (page.cleanup) {
            page.cleanup();
        }
        page.destroy();
    }

    onNavigateToTransitionEnded: {
        for (var i = 0; i < pages.length; i++) {
            if (pages[i].cleanup) {
                pages[i].cleanup();
            }
            pages[i].destroy();
        }
    }

    onCreationCompleted: {
        Hub.init(link);
        Hub.ops = { open: nav.openPage };
        Hub.on("remotes", nav.refill);
        link.connectedChanged.connect(nav.refill);
        share.filesChanged.connect(nav.refill);
        share.pooled.connect(nav.reset);
        nav.refill();
    }

    Page {
        id: first
        // Fixed bars: no hiding while the list or page scrolls.
        actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
        titleBar: TitleBar {
            scrollBehavior: TitleBarScrollBehavior.Sticky
            title: qsTr("Upload to")
            dismissAction: ActionItem {
                title: qsTr("Close")
                onTriggered: {
                    share.done();
                }
            }
        }
        Container {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            Label {
                id: note
                multiline: true
                horizontalAlignment: HorizontalAlignment.Center
                textStyle.color: Color.create("#969696")
            }
            ListView {
                horizontalAlignment: HorizontalAlignment.Fill
                verticalAlignment: VerticalAlignment.Fill
                dataModel: ArrayDataModel {
                    id: accounts
                }
                listItemComponents: [
                    ListItemComponent {
                        type: ""
                        StandardListItem {
                            title: ListItemData.name
                            description: ListItemData.detail
                            imageSource: ListItemData.icon
                        }
                    }
                ]
                onTriggered: {
                    if (share.files.length > 0) {
                        nav.openPage("folder", { accountName: accounts.data(indexPath).name, path: "" }, false);
                    }
                }
            }
        }
    }

    attachedObjects: [
        ComponentDefinition {
            id: folderDef
            source: "FolderPage.qml"
        }
    ]
}
