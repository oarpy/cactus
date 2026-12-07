pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io

// Qué panel está desplegado desde el notch (el centro de la barra): las
// notificaciones, el calendario, la música, la red, el Bluetooth, el sonido
// o el sistema. Uno a la vez; los abren los módulos de la barra y el IPC
// `qs -c cactus ipc call notch toggle|open <panel>` y `notch close`.
Singleton {
    id: root

    // "" si no hay ninguno.
    property string panel: ""
    // La pantalla donde se abrió (null: la primera).
    property var screen: null
    // Dónde está el módulo que lo abrió (x en la pantalla; -1: ninguno). Sin
    // notch (barra abajo), el panel sale ahí.
    property real anchorX: -1
    // El panel se abrió desde el notch (o por IPC): sale del notch. Si se
    // abrió desde un módulo de los costados, sale sobre ese módulo.
    property bool fromNotch: true

    // Dónde quedó el centro del notch en cada pantalla (por nombre): si no
    // entra en el medio, la barra lo corre, y los paneles tienen que salir
    // del mismo lugar.
    property var centers: ({})

    function setCenter(screenName, x) {
        if (root.centers[screenName] === x)
            return;
        const c = Object.assign({}, root.centers);
        c[screenName] = x;
        root.centers = c;
    }

    function open(id, screen, x, notch) {
        root.screen = screen ?? null;
        root.anchorX = x ?? -1;
        root.fromNotch = notch ?? true;
        root.panel = id;
    }

    function toggle(id, screen, x, notch) {
        if (root.panel === id)
            root.close();
        else
            root.open(id, screen, x, notch);
    }

    function close() {
        root.panel = "";
    }

    IpcHandler {
        target: "notch"

        function toggle(panel: string): void {
            root.toggle(panel, null);
        }

        function open(panel: string): void {
            root.open(panel, null);
        }

        function close(): void {
            root.close();
        }
    }
}
