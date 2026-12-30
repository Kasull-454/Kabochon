import QtQuick
import org.kde.kwin
import org.kde.plasma.core as PlasmaCore
import org.kde.kirigami as Kirigami

// The drag popup (src/lib/world/DragPopup.ts; the look and the way it works are Mouse Tiler's): while a window is dragged,
// a panel at the top of the screen with three rows of buttons. KWin keeps the pointer for the drag, so the popup takes no
// input at all (WindowTransparentForInput): the script asks hit() which button is under the pointer on every move, tells
// it which one to light (`hover`) and does that button's action when the drag ends over it. Like Mouse Tiler's, the window
// covers the whole screen, transparent, and the panel sits in it: KWin places a window that size where it is asked to.
PlasmaCore.Dialog {
    id: popup

    // DragPopup.Model, null while no window is dragged
    property var model: null
    // the id of the button under the pointer ("" for none)
    property string hover: ""
    // the pointer stays on previous or next: the script moves the target one more column
    signal step()

    // Plasma 6.6 and older have no WindowTransparentForInput for a Dialog: this property of theirs does the same
    property bool outputOnly: true

    readonly property var screenRect: model !== null ? model.screen : ({ x: 0, y: 0, width: 1, height: 1 })
    readonly property bool canTile: model !== null && model.canTile

    x: screenRect.x
    y: screenRect.y
    width: screenRect.width
    height: screenRect.height
    flags: Qt.BypassWindowManagerHint | Qt.FramelessWindowHint | Qt.WindowStaysOnTopHint | Qt.WindowDoesNotAcceptFocus | Qt.WindowTransparentForInput
    backgroundHints: PlasmaCore.Types.NoBackground
    location: PlasmaCore.Types.Desktop
    visible: model !== null

    onModelChanged: {
        if (model !== null) {
            panel.opacity = 0;
            fadeIn.restart();
        }
    }

    // the button under a point of the screen (global coordinates), "" where there is none
    function hit(gx, gy) {
        if (model === null) {
            return "";
        }
        const lx = gx - screenRect.x;
        const ly = gy - screenRect.y;
        for (let i = 0; i < buttons.length; i++) {
            const b = buttons[i];
            if (!b || !b.visible) {
                continue;
            }
            const p = b.mapFromItem(content, lx, ly);
            if (p.x >= 0 && p.y >= 0 && p.x < b.width && p.y < b.height) {
                return b.buttonId;
            }
        }
        return "";
    }

    // every button, for hit(); a button adds itself when it is made
    property var buttons: []
    function addButton(b) {
        const list = buttons.slice();
        list.push(b);
        buttons = list;
    }
    function removeButton(b) {
        buttons = buttons.filter(x => x !== b);
    }

    readonly property real unit: Kirigami.Units.gridUnit
    readonly property color accent: Kirigami.Theme.highlightColor
    readonly property color line: Qt.alpha(Kirigami.Theme.textColor, 0.55)

    mainItem: Item {
        id: content
        width: popup.width
        height: popup.height

        // inside the content: a Dialog's own children must be items
        Timer {
            id: repeat
            interval: popup.model !== null ? popup.model.repeatDelay : 500
            repeat: true
            running: popup.visible && (popup.hover === "prev" || popup.hover === "next")
            onTriggered: popup.step()
        }

        Rectangle {
            id: panel
            x: Math.round((content.width - width) / 2)
            y: Math.round(popup.model !== null ? popup.model.area.y - popup.screenRect.y + popup.unit : popup.unit)
            width: rows.width + popup.unit * 1.2
            height: rows.height + popup.unit * 1.2
            radius: popup.unit * 0.7
            color: Qt.alpha(Kirigami.Theme.backgroundColor, 0.94)
            border.color: Qt.alpha(Kirigami.Theme.textColor, 0.18)
            border.width: 1

            NumberAnimation { id: fadeIn; target: panel; property: "opacity"; from: 0; to: 1; duration: Kirigami.Units.shortDuration }

            Column {
                id: rows
                anchors.centerIn: parent
                spacing: popup.unit * 0.5

                // row 1: the window's controls
                Row {
                    anchors.horizontalCenter: parent.horizontalCenter
                    spacing: popup.unit * 0.4
                    Repeater {
                        model: [
                            { id: "minimize", icon: "window-minimize" },
                            { id: "maximize", icon: "window-maximize" },
                            { id: "close", icon: "window-close" },
                            { id: "fullscreen", icon: "view-fullscreen" },
                        ]
                        delegate: Cell {
                            required property var modelData
                            buttonId: modelData.id
                            width: popup.unit * 2.4
                            height: popup.unit * 2.4
                            Kirigami.Icon {
                                anchors.centerIn: parent
                                width: popup.unit * 1.2
                                height: width
                                source: modelData.icon
                                color: Kirigami.Theme.textColor
                                isMask: true
                            }
                        }
                    }
                }

                // row 2: tiled before the middle column, floating at a size, tiled after it
                Row {
                    anchors.horizontalCenter: parent.horizontalCenter
                    spacing: popup.unit * 0.4

                    Cell {
                        buttonId: "prev"
                        enabled: popup.canTile
                        width: popup.unit * 3.4
                        height: popup.shapeHeight
                        ColumnsGlyph { anchors.centerIn: parent; before: true }
                    }

                    Repeater {
                        model: popup.model !== null ? popup.model.sizes : []
                        delegate: Cell {
                            required property var modelData
                            required property int index
                            buttonId: "float:" + index
                            width: popup.shapeWidth
                            height: popup.shapeHeight
                            // the floating window's shape in the screen's
                            Rectangle {
                                anchors.centerIn: parent
                                width: Math.max(4, (parent.width - popup.unit * 0.6) * modelData.width)
                                height: Math.max(4, (parent.height - popup.unit * 0.6) * modelData.height)
                                radius: popup.unit * 0.15
                                color: "transparent"
                                border.color: parent.lit ? popup.accent : popup.line
                                border.width: 1.5
                            }
                        }
                    }

                    Cell {
                        buttonId: "next"
                        enabled: popup.canTile
                        width: popup.unit * 3.4
                        height: popup.shapeHeight
                        ColumnsGlyph { anchors.centerIn: parent; before: false }
                    }
                }

                // row 3: the desktops, then a new one
                Row {
                    anchors.horizontalCenter: parent.horizontalCenter
                    spacing: popup.unit * 0.4
                    Repeater {
                        model: popup.model !== null ? popup.model.desktops : []
                        delegate: Cell {
                            required property var modelData
                            required property int index
                            buttonId: "desktop:" + index
                            enabled: popup.canTile && !modelData.current
                            current: modelData.current
                            width: Math.max(popup.unit * 2.4, label.implicitWidth + popup.unit)
                            height: popup.unit * 2
                            Text {
                                id: label
                                anchors.centerIn: parent
                                text: modelData.name !== "" ? modelData.name : String(index + 1)
                                color: Kirigami.Theme.textColor
                                font.pixelSize: popup.unit * 0.75
                                elide: Text.ElideRight
                                width: Math.min(implicitWidth, popup.unit * 7)
                            }
                        }
                    }
                    Cell {
                        buttonId: "desktop:new"
                        enabled: popup.canTile
                        width: popup.unit * 2.4
                        height: popup.unit * 2
                        Kirigami.Icon {
                            anchors.centerIn: parent
                            width: popup.unit
                            height: width
                            source: "list-add"
                            color: Kirigami.Theme.textColor
                            isMask: true
                        }
                    }
                }
            }
        }
    }

    // the floating size buttons have the screen's shape
    readonly property real shapeHeight: unit * 3.6
    readonly property real shapeWidth: model !== null && model.screen.height > 0 ? shapeHeight * model.screen.width / model.screen.height : shapeHeight * 16 / 9

    // a button: a rounded cell, lit while the pointer is on it, dim when it does nothing for this window
    component Cell: Rectangle {
        property string buttonId: ""
        property bool current: false
        readonly property bool lit: enabled && popup.hover === buttonId
        radius: popup.unit * 0.35
        color: lit ? Qt.alpha(popup.accent, 0.28) : current ? Qt.alpha(Kirigami.Theme.textColor, 0.12) : Qt.alpha(Kirigami.Theme.textColor, 0.05)
        border.color: lit ? popup.accent : popup.line
        border.width: lit ? 2 : 1
        opacity: enabled || current ? 1 : 0.35
        Component.onCompleted: popup.addButton(this)
        Component.onDestruction: popup.removeButton(this)
    }

    // previous and next: three columns, the new one drawn in the accent before or after the middle one
    component ColumnsGlyph: Row {
        property bool before: true
        spacing: popup.unit * 0.15
        Repeater {
            model: 3
            delegate: Rectangle {
                required property int index
                readonly property bool isNew: parent.before ? index === 0 : index === 2
                width: popup.unit * 0.55
                height: popup.unit * 2
                radius: popup.unit * 0.12
                color: isNew ? Qt.alpha(popup.accent, 0.5) : "transparent"
                border.color: isNew ? popup.accent : popup.line
                border.width: 1.5
            }
        }
    }
}
