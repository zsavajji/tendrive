import bb.cascades 1.4
import "hub.js" as Hub
import "services.js" as Services

// The eleven services; a tap opens the form of that service.
Page {
    id: root
    // Fixed bars: no hiding while the list or page scrolls.
    actionBarAutoHideBehavior: ActionBarAutoHideBehavior.Disabled
    titleBar: TitleBar {
        scrollBehavior: TitleBarScrollBehavior.Sticky
        title: qsTr("Add service")
    }
    Container {
        horizontalAlignment: HorizontalAlignment.Fill
        verticalAlignment: VerticalAlignment.Fill
        ListView {
            horizontalAlignment: HorizontalAlignment.Fill
            verticalAlignment: VerticalAlignment.Fill
            dataModel: ArrayDataModel {
                id: services
            }
            listItemComponents: [
                ListItemComponent {
                    type: ""
                    StandardListItem {
                        title: ListItemData.title
                        description: ListItemData.oauth ? qsTr("Sign in with your browser") : qsTr("Server and account details")
                        imageSource: ListItemData.icon
                    }
                }
            ]
            onTriggered: {
                Hub.ops.open("form", { service: services.data(indexPath) }, false);
            }
        }
    }
    onCreationCompleted: {
        services.append(Services.list());
    }
}
