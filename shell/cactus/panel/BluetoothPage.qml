import QtQuick
import Quickshell.Bluetooth
import qs.theme
import qs.common

// Bluetooth con BlueZ: prender, buscar, vincular y conectar.
Page {
    id: root

    readonly property var adapter: Bluetooth.defaultAdapter
    readonly property bool on: adapter?.enabled ?? false
    readonly property var all: adapter ? adapter.devices.values : []
    readonly property var mine: all.filter(d => d.paired || d.bonded)
    readonly property var nearby: all.filter(d => !d.paired && !d.bonded && d.deviceName !== "")

    title: "Bluetooth"
    subtitle: !adapter ? I18n.tr("No se encontró Bluetooth") : (on ? (adapter.discovering ? I18n.tr("Buscando dispositivos…") : I18n.tr("Prendido")) : I18n.tr("Apagado"))

    header: Switch {
        visible: !!root.adapter
        checked: root.on
        onToggled: on => root.adapter.enabled = on
    }

    // Al cerrar el panel deja de buscar.
    Component.onDestruction: if (adapter && adapter.discovering)
        adapter.discovering = false

    function deviceIcon(d) {
        const icon = d.icon ?? "";
        if (icon.includes("headset") || icon.includes("headphone") || icon.includes("audio"))
            return "headphones";
        if (icon.includes("keyboard"))
            return "keyboard";
        if (icon.includes("mouse"))
            return "mouse";
        if (icon.includes("phone"))
            return "smartphone";
        if (icon.includes("gaming") || icon.includes("joystick"))
            return "sports_esports";
        return "bluetooth";
    }

    function detail(d) {
        if (d.pairing)
            return I18n.tr("Vinculando…");
        if (d.state === BluetoothDeviceState.Connecting)
            return I18n.tr("Conectando…");
        if (d.state === BluetoothDeviceState.Disconnecting)
            return I18n.tr("Desconectando…");
        const parts = [d.connected ? I18n.tr("Conectado") : I18n.tr("No conectado")];
        if (d.batteryAvailable)
            parts.push(I18n.tr("batería %1 %").arg(Math.round(d.battery * 100)));
        return parts.join(", ");
    }

    Text {
        visible: !root.adapter
        width: parent.width
        text: I18n.tr("Si la compu tiene Bluetooth, revisá que el servicio esté prendido: cactus setup lo activa.")
        color: Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 22 : 15
        wrapMode: Text.Wrap
    }

    Card {
        visible: root.on
        width: parent.width
        title: I18n.tr("Mis dispositivos")
        icon: "devices"

        Repeater {
            model: root.mine

            ItemRow {
                id: dev

                required property var modelData
                width: parent.width
                icon: root.deviceIcon(modelData)
                title: modelData.name || modelData.deviceName
                detail: root.detail(modelData)
                highlighted: modelData.connected

                Button {
                    text: I18n.tr("Olvidar")
                    onClicked: dev.modelData.forget()
                }

                Button {
                    text: dev.modelData.connected ? I18n.tr("Desconectar") : I18n.tr("Conectar")
                    filled: !dev.modelData.connected
                    onClicked: {
                        if (dev.modelData.connected)
                            dev.modelData.disconnect();
                        else
                            dev.modelData.connect();
                    }
                }
            }
        }

        Text {
            visible: root.mine.length === 0
            text: I18n.tr("Todavía no vinculaste nada.")
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
        }
    }

    Card {
        visible: root.on
        width: parent.width
        title: I18n.tr("Cerca")
        icon: "bluetooth_searching"
        subtitle: root.adapter?.discovering ? I18n.tr("Poné el dispositivo en modo de vinculación") : ""

        Button {
            text: root.adapter?.discovering ? I18n.tr("Dejar de buscar") : I18n.tr("Buscar dispositivos")
            icon: "search"
            filled: !(root.adapter?.discovering ?? false)
            onClicked: root.adapter.discovering = !root.adapter.discovering
        }

        Repeater {
            model: root.nearby

            ItemRow {
                id: near

                required property var modelData
                width: parent.width
                icon: root.deviceIcon(modelData)
                title: modelData.deviceName
                detail: (modelData.pairing || BluetoothPair.pairing === modelData.address) ? I18n.tr("Vinculando…") : modelData.address

                Button {
                    text: (near.modelData.pairing || BluetoothPair.pairing === near.modelData.address) ? I18n.tr("Cancelar") : I18n.tr("Vincular")
                    filled: !(near.modelData.pairing || BluetoothPair.pairing === near.modelData.address)
                    onClicked: {
                        if (near.modelData.pairing || BluetoothPair.pairing === near.modelData.address)
                            BluetoothPair.cancel(near.modelData.address);
                        else
                            BluetoothPair.pair(near.modelData.address);
                    }
                }
            }
        }

        Text {
            visible: BluetoothPair.message !== ""
            text: BluetoothPair.message
            color: Theme.c.textDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 22 : 15
            wrapMode: Text.Wrap
        }
    }
}
