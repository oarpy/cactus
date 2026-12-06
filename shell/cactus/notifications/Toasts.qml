import QtQuick
import Quickshell
import qs.theme

// Avisos emergentes: arriba a la derecha, debajo de la barra. Se van solos
// a los 5 s (una barrita muestra cuánto falta) o deslizándolos a la derecha.
PanelWindow {
    id: win

    visible: Notifs.popups.length > 0
    anchors {
        top: true
        right: true
    }
    margins {
        top: 8
        right: 16
    }
    implicitWidth: 380 + Theme.shadowOffset
    implicitHeight: column.implicitHeight + Theme.shadowOffset
    exclusiveZone: 0
    color: "transparent"

    Column {
        id: column
        // El espacio entre avisos lo pone cada tarjeta (gap), para que se
        // cierre de a poco cuando una se va.
        spacing: 0

        Repeater {
            model: Notifs.popups

            delegate: NotificationCard {
                required property var modelData
                notification: modelData
                popup: true
                gap: 12
            }
        }
    }
}
