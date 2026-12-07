import QtQuick
import Quickshell.Bluetooth
import qs.theme
import qs.common
import qs.panel

// Bluetooth desde el notch: prenderlo y apagarlo, los dispositivos
// vinculados (clic para conectar o desconectar) y los de cerca: buscar y
// vincular (clic en uno para vincular o cancelar).
Item {
    id: root

    readonly property var adapter: Bluetooth.defaultAdapter
    readonly property var all: root.adapter?.devices.values ?? []
    readonly property var mine: root.all.filter(d => d.paired || d.bonded)
    readonly property var nearby: root.all.filter(d => !d.paired && !d.bonded && d.deviceName !== "")

    implicitWidth: 300
    implicitHeight: column.implicitHeight

    // Al cerrar el panel deja de buscar.
    Component.onDestruction: if (root.adapter && root.adapter.discovering)
        root.adapter.discovering = false

    function icon(d) {
        const i = d.icon ?? "";
        if (i.includes("headset") || i.includes("headphone") || i.includes("audio"))
            return "headphones";
        if (i.includes("keyboard"))
            return "keyboard";
        if (i.includes("mouse"))
            return "mouse";
        if (i.includes("phone"))
            return "smartphone";
        if (i.includes("gaming") || i.includes("joystick"))
            return "sports_esports";
        return "bluetooth";
    }

    Column {
        id: column
        width: parent.width
        spacing: 4

        NotchHeader {
            text: "Bluetooth"
            hasSwitch: !!root.adapter
            checked: root.adapter?.enabled ?? false
            onToggled: on => root.adapter.enabled = on
        }

        Text {
            visible: !root.adapter || (root.adapter.enabled && root.mine.length === 0)
            width: parent.width
            topPadding: 8
            bottomPadding: 8
            horizontalAlignment: Text.AlignHCenter
            wrapMode: Text.Wrap
            text: !root.adapter ? I18n.tr("No hay Bluetooth en esta compu.") : I18n.tr("Todavía no vinculaste nada.")
            color: Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 13
        }

        Repeater {
            model: root.adapter?.enabled ? root.mine : []

            delegate: NotchRow {
                required property var modelData
                icon: root.icon(modelData)
                label: modelData.name || modelData.deviceName
                detail: modelData.connected ? (modelData.batteryAvailable ? I18n.tr("Conectado · %1%").arg(Math.round(modelData.battery * 100)) : I18n.tr("Conectado")) : I18n.tr("Vinculado")
                highlighted: modelData.connected
                onClicked: modelData.connected ? modelData.disconnect() : modelData.connect()
            }
        }

        NotchButton {
            visible: !!root.adapter && root.adapter.enabled
            text: root.adapter?.discovering ? I18n.tr("Dejar de buscar") : I18n.tr("Buscar dispositivos")
            onClicked: root.adapter.discovering = !root.adapter.discovering
        }

        Repeater {
            model: root.adapter?.enabled ? root.nearby : []

            delegate: NotchRow {
                required property var modelData
                icon: root.icon(modelData)
                label: modelData.deviceName
                detail: (modelData.pairing || BluetoothPair.pairing === modelData.address) ? I18n.tr("Vinculando…") : modelData.address
                onClicked: (modelData.pairing || BluetoothPair.pairing === modelData.address) ? BluetoothPair.cancel(modelData.address) : BluetoothPair.pair(modelData.address)
            }
        }

        Text {
            visible: BluetoothPair.message !== ""
            width: parent.width
            topPadding: 4
            wrapMode: Text.Wrap
            text: BluetoothPair.message
            color: Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 13
        }

        Item {
            width: 1
            height: 6
        }

        NotchButton {
            text: I18n.tr("Configuración de Bluetooth")
            onClicked: {
                NotchState.close();
                PanelState.show("bluetooth");
            }
        }
    }
}
