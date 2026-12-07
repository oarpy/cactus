import QtQuick
import qs.theme
import qs.common

// Lo de adentro de la barra: las zonas, el notch y, en "Sólida", la franja
// de fondo. Lo usan la barra y la vista previa de Ajustes → Barra.
Item {
id: content

property var barWindow
property var screen
// La barra de verdad le cuenta al notch dónde quedó su centro. La vista
// previa de Ajustes no: escribe a la misma pantalla y dejaría los paneles
// del notch en el lugar equivocado.
property bool reportsCenter: true
readonly property bool solid: BarCatalog.style === "solid"
readonly property bool atBottom: BarCatalog.position === "bottom"

    // Estilo "barra entera": un fondo de lado a lado.
    Rectangle {
        visible: content.solid && BarCatalog.mode === "split"
        anchors.fill: parent
        color: Theme.c.surface

        Rectangle {
            width: parent.width
            height: Theme.hard ? Theme.border : 1
            y: content.atBottom ? 0 : parent.height - height
            color: Theme.hard ? Theme.c.outline : Theme.c.surfaceHighest
        }
    }

    BarZone {
        id: leftZone
        visible: BarCatalog.mode === "split"
        zone: "left"
        barWindow: content.barWindow
        screen: content.screen
        flat: content.solid
        anchors.left: parent.left
        anchors.leftMargin: 8
        anchors.verticalCenter: parent.verticalCenter
    }

    // En el medio de la pantalla; si no entra ahí (muchos módulos a un
    // lado), se corre para quedar entre las otras dos zonas. Con notch,
    // pegado al borde y con su forma oscura.
    Item {
        id: center
        readonly property var body: BarCatalog.notch ? notchBar : centerZone
        // Para que los paneles del notch salgan del mismo lugar.
        onXChanged: if (content.reportsCenter) NotchState.setCenter(content.screen?.name ?? "", x + width / 2)
        onWidthChanged: if (content.reportsCenter) NotchState.setCenter(content.screen?.name ?? "", x + width / 2)
        width: body.implicitWidth
        height: parent.height
        x: {
            const ideal = (parent.width - width) / 2;
            if (BarCatalog.mode === "island")
                return Math.round(ideal);
            const min = leftZone.x + leftZone.width + 8;
            const max = rightZone.x - 8 - width;
            return Math.round(Math.max(min, Math.min(ideal, max)));
        }

        BarZone {
            id: centerZone
            visible: !BarCatalog.notch
            zone: "center"
            barWindow: content.barWindow
            screen: content.screen
            flat: content.solid
            anchors.verticalCenter: parent.verticalCenter
        }

        NotchBar {
            id: notchBar
            visible: BarCatalog.notch
            barWindow: content.barWindow
            screen: content.screen
            zones: BarCatalog.mode === "island" ? ["left", "center", "right"] : ["center"]
            width: implicitWidth
            height: parent.height
        }
    }

    BarZone {
        id: rightZone
        visible: BarCatalog.mode === "split"
        zone: "right"
        barWindow: content.barWindow
        screen: content.screen
        flat: content.solid
        anchors.right: parent.right
        anchors.rightMargin: 8
        anchors.verticalCenter: parent.verticalCenter
    }
}
