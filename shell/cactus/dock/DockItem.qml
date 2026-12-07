import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme

Item {
    id: root

    property var entry: null
    property string appId: ""
    property int size: 56

    // Ventanas abiertas de esta app.
    readonly property var windows: ToplevelManager.toplevels.values.filter(t => {
        if (root.appId !== "")
            return t.appId === root.appId;
        const e = DesktopEntries.heuristicLookup(t.appId);
        return e && root.entry && e.id === root.entry.id;
    })
    readonly property bool running: windows.length > 0
    readonly property bool focused: windows.some(t => t.activated)

    width: size
    height: size

    Rectangle {
        id: tile

        width: parent.width
        height: parent.height
        // Con el mouse encima: en Material crece con rebote; en Pixel Art salta.
        y: Theme.hard && area.containsMouse ? -4 : 0
        scale: !Theme.hard && area.containsMouse ? 1.12 : 1
        transformOrigin: Item.Bottom
        // Material: la app enfocada pasa de cuadrado redondeado a círculo.
        radius: Theme.radius(root.focused ? root.size / 2 : root.size * 0.32)

        Behavior on scale {
            NumberAnimation {
                duration: Theme.animMs
                easing.type: Easing.OutBack
                easing.overshoot: 2
            }
        }
        color: root.focused ? Theme.c.accentContainer : Theme.c.surfaceHigh
        border.width: Theme.border
        border.color: root.focused && Theme.hard ? Theme.c.accent : Theme.c.outline

        Behavior on radius {
            NumberAnimation {
                duration: Theme.animMs
                easing.type: Easing.OutBack
            }
        }

        Image {
            id: appIcon
            // Con check=true, iconPath devuelve "" si el tema no tiene el ícono.
            readonly property string path: Quickshell.iconPath(root.entry?.icon || root.appId, true)
            readonly property bool ok: path !== "" && status !== Image.Error
            visible: ok
            anchors.centerIn: parent
            width: Math.round(root.size * 0.57)
            height: width
            sourceSize: Qt.size(128, 128)
            smooth: !Theme.pixel
            source: path
        }

        // App sin ícono: la inicial de su nombre.
        Text {
            visible: !appIcon.ok
            anchors.centerIn: parent
            text: ((root.entry?.name || root.appId || "?").trim().charAt(0)).toUpperCase()
            color: Theme.c.accent
            font.family: Theme.fontBody
            font.pixelSize: Math.round(root.size * 0.42)
            font.weight: Font.Bold
        }
    }

    // Indicador de app abierta.
    Rectangle {
        visible: root.running
        anchors.horizontalCenter: parent.horizontalCenter
        anchors.top: parent.bottom
        anchors.topMargin: 4
        width: Theme.hard ? 8 : 6
        height: Theme.hard ? 4 : 6
        radius: Theme.radius(3)
        color: Theme.c.accent
    }

    MouseArea {
        id: area
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: {
            if (root.running) {
                // Si ya está enfocada, pasa a la siguiente ventana de la app.
                const i = root.windows.findIndex(t => t.activated);
                root.windows[(i + 1) % root.windows.length].activate();
            } else if (root.entry) {
                root.entry.execute();
            }
        }
    }
}
