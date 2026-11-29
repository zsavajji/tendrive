import bb.cascades 1.4

// A row of the Settings page that opens another page: an icon, the title and a grey line under it, lit while
// pressed. Plain rows (not a ListView) so the whole page scrolls as one.
Container {
    id: row
    property string title
    property string detail
    property string icon
    property bool pressed: false
    signal tapped()
    horizontalAlignment: HorizontalAlignment.Fill
    background: row.pressed ? Color.create("#33888888") : Color.Transparent
    layout: StackLayout {
        orientation: LayoutOrientation.LeftToRight
    }
    topPadding: ui.du(1.5)
    bottomPadding: ui.du(1.5)
    leftPadding: ui.du(2)
    rightPadding: ui.du(2)
    ImageView {
        imageSource: row.icon
        visible: row.icon != ""
        verticalAlignment: VerticalAlignment.Center
        preferredWidth: ui.du(7)
        preferredHeight: ui.du(7)
        scalingMethod: ScalingMethod.AspectFit
        rightMargin: ui.du(2)
    }
    Container {
        verticalAlignment: VerticalAlignment.Center
        layoutProperties: StackLayoutProperties {
            spaceQuota: 1
        }
        Label {
            text: row.title
            bottomMargin: 0
            textStyle.base: SystemDefaults.TextStyles.PrimaryText
        }
        Label {
            text: row.detail
            visible: row.detail != ""
            topMargin: 0
            textStyle.base: SystemDefaults.TextStyles.SmallText
            textStyle.color: Color.create("#969696")
        }
    }
    gestureHandlers: TapHandler {
        onTapped: {
            row.tapped();
        }
    }
    onTouch: {
        row.pressed = event.isDown() || event.isMove();
    }
    onTouchExit: {
        row.pressed = false;
    }
}
