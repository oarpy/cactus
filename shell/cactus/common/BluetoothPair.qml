pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Bluetooth

// El agente de Bluetooth de la shell. Quickshell no registra ninguno con
// BlueZ y, sin agente, vincular un dispositivo que pide confirmación falla
// ("No agent available for request type ..."). Mantiene un bluetoothctl con
// agente KeyboardDisplay para toda la sesión: lo hace el agente por defecto,
// confirma los códigos, y al terminar de vincular confía y conecta el
// dispositivo.
Singleton {
    id: root

    // El dispositivo que se está vinculando ("" si no hay ninguno).
    property string pairing: ""
    // Un aviso para mostrar (el código a confirmar, un error).
    property string message: ""
    // El agente ya es el de BlueZ.
    property bool registered: false
    // Lo que se manda apenas se registra.
    property var pending: []

    // auto: las confirmaciones (el código, los servicios) las responde
    // bluetoothctl solo; lo que pide un dato a la persona se avisa.
    Process {
        id: agent

        command: ["bluetoothctl", "--agent", "auto:KeyboardDisplay"]
        stdinEnabled: true

        stdout: SplitParser {
            onRead: line => root.handle(line)
        }

        onExited: {
            root.registered = false;
            root.pending = [];
            if (root.pairing !== "") {
                root.pairing = "";
                root.message = I18n.tr("Se cerró el agente de Bluetooth.");
            }
        }
    }

    // Si el dispositivo no contesta (por ejemplo, pide un PIN que nadie
    // escribe), no queda "Vinculando…" para siempre.
    Timer {
        id: watchdog
        interval: 25000
        onTriggered: {
            if (root.pairing === "")
                return;
            if (agent.running)
                agent.write("cancel-pairing " + root.pairing + "\n");
            root.pairing = "";
            root.message = I18n.tr("El dispositivo no respondió.");
        }
    }

    function send(command) {
        if (!agent.running)
            agent.running = true;
        if (root.registered)
            agent.write(command);
        else
            root.pending.push(command);
    }

    function flush() {
        root.registered = true;
        const queued = root.pending;
        root.pending = [];
        for (const command of queued)
            agent.write(command);
    }

    // Vincula (y después confía y conecta) el dispositivo.
    function pair(address) {
        root.pairing = address;
        root.message = "";
        // El adaptador tiene que aceptar vinculaciones.
        const adapter = Bluetooth.defaultAdapter;
        if (adapter)
            adapter.pairable = true;
        root.send("pair " + address + "\n");
        watchdog.restart();
    }

    function cancel(address) {
        watchdog.stop();
        root.send("cancel-pairing " + address + "\n");
        root.pairing = "";
        root.message = "";
    }

    function handle(line) {
        // bluetoothctl colorea la salida aunque no haya terminal.
        const text = line.replace(/\x1b\[[0-9;?]*[A-Za-z]/g, "").replace(/\r/g, "").trim();
        if (text === "")
            return;

        if (/Agent registered|Agent is already registered/.test(text)) {
            // Que sea el agente por defecto: si no, BlueZ no lo usa.
            if (!root.registered)
                agent.write("default-agent\n");
            return;
        }
        if (/Default agent request successful/.test(text)) {
            root.flush();
            return;
        }
        if (/Agent released|Failed to register agent|No agent is registered/.test(text)) {
            root.registered = false;
            if (root.pairing !== "")
                root.message = I18n.tr("No se pudo registrar el agente de Bluetooth.");
            return;
        }

        // Lo que pide BlueZ.
        const confirm = text.match(/Confirm passkey (\d+)/);
        if (confirm) {
            root.message = I18n.tr("Confirmá el código %1 en el dispositivo.").arg(confirm[1]);
            return;
        }
        const passkey = text.match(/Passkey: (\d+)/);
        if (passkey) {
            root.message = I18n.tr("Escribí el código %1 en el dispositivo.").arg(passkey[1]);
            return;
        }
        if (/Request confirmation|Request authorization|Authorize service|Accept pairing/.test(text)) {
            root.message = I18n.tr("Confirmá la vinculación en el dispositivo.");
            return;
        }
        if (/Enter PIN code|Enter passkey/.test(text)) {
            root.message = I18n.tr("El dispositivo pide un PIN.");
            return;
        }

        if (/Pairing successful/.test(text)) {
            watchdog.stop();
            if (root.pairing !== "") {
                agent.write("trust " + root.pairing + "\n");
                agent.write("connect " + root.pairing + "\n");
            }
            root.pairing = "";
            root.message = "";
            return;
        }
        if (/Failed to pair|Pair device failed|AuthenticationFailed|AuthenticationCanceled/.test(text)) {
            watchdog.stop();
            root.pairing = "";
            root.message = I18n.tr("No se pudo vincular el dispositivo.");
        }
    }
}
