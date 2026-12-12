import bb.cascades 1.4

// A row of the conflicts page: the file and its two versions on the left, a Phone / Cloud toggle on the
// right. `phoneKeep` and `cloudKeep` are what `pin.resolve` takes as `keep` for each choice; without both
// (`choosable` false) the row has no toggle and the page leaves it out of Apply.
Container {
    id: row
    property string file
    property string detail
    property string phoneKeep: ""
    property string cloudKeep: ""
    property bool choosable: false
    // The side whose version is kept: "phone" or "cloud" ("" when the row is not choosable).
    property string side: ""
    horizontalAlignment: HorizontalAlignment.Fill
    topPadding: ui.du(1.5)
    bottomPadding: ui.du(1.5)
    leftPadding: ui.du(2)
    rightPadding: ui.du(2)
    layout: StackLayout {
        orientation: LayoutOrientation.LeftToRight
    }

    function select(newSide) {
        row.side = newSide;
        if (row.choosable) {
            toggle.selectedIndex = newSide == "phone" ? 0 : 1;
        }
    }

    function keep() {
        return row.side == "phone" ? row.phoneKeep : row.cloudKeep;
    }

    Container {
        verticalAlignment: VerticalAlignment.Center
        layoutProperties: StackLayoutProperties {
            spaceQuota: 1
        }
        Label {
            text: row.file
            multiline: true
            topMargin: 0
            bottomMargin: 0
            textStyle.base: SystemDefaults.TextStyles.PrimaryText
        }
        Label {
            text: row.detail
            multiline: true
            topMargin: 0
            bottomMargin: 0
            textStyle.base: SystemDefaults.TextStyles.SmallText
            textStyle.color: Color.create("#969696")
        }
        Label {
            visible: !row.choosable
            text: qsTr("Resolve it in the File Manager")
            multiline: true
            topMargin: 0
            bottomMargin: 0
            textStyle.base: SystemDefaults.TextStyles.SmallText
            textStyle.color: Color.create("#969696")
        }
    }
    // The control sits in a Container: `visible: false` on a SegmentedControl itself leaves it on screen.
    Container {
        visible: row.choosable
        verticalAlignment: VerticalAlignment.Center
        preferredWidth: ui.du(30)
        leftMargin: ui.du(3) // a clear gap from the file's text
        SegmentedControl {
            id: toggle
            horizontalAlignment: HorizontalAlignment.Fill
            Option {
                text: qsTr("Phone")
                value: "phone"
            }
            Option {
                text: qsTr("Cloud")
                value: "cloud"
            }
            onSelectedIndexChanged: {
                if (row.choosable && selectedIndex >= 0) {
                    row.side = selectedIndex == 0 ? "phone" : "cloud";
                }
            }
        }
    }
}
