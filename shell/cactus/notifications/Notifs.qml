pragma Singleton

import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Services.Notifications
import qs.common

// Servidor de notificaciones de cactushell. Las notificaciones quedan en el
// centro (un panel del notch) hasta que se cierran; además, las nuevas se muestran un rato como
// avisos emergentes, salvo con "No molestar" (los críticos se muestran igual).
Singleton {
    id: root

    property bool dnd: false
    // El centro es un panel del notch (NotchState).
    readonly property bool centerOpen: NotchState.panel === "notifications"
    // ids de las notificaciones que se están mostrando como aviso emergente.
    property var popupIds: []
    // Hora de llegada de cada notificación, para mostrar "hace 3 min".
    property var arrived: ({})

    readonly property var all: server.trackedNotifications.values.slice().reverse()
    readonly property var popups: centerOpen ? [] : all.filter(n => popupIds.includes(n.id))

    // Avisos que ya hicieron su animación de entrada (no avisa cambios: es
    // solo memoria).
    readonly property var entered: ({})

    // Cuánto le queda a cada aviso (de 1 a 0) antes de irse solo. La lista
    // se rearma cada vez que llega o se va otro aviso y las tarjetas se
    // vuelven a crear: así siguen donde estaban y no empiezan de cero (no
    // avisa cambios: es solo memoria).
    readonly property var lifeLeft: ({})

    function lifeOf(id) {
        const l = root.lifeLeft[id];
        return l === undefined ? 1 : l;
    }

    // true la primera vez que se muestra el aviso con ese id.
    function firstShow(id) {
        if (root.entered[id])
            return false;
        root.entered[id] = true;
        return true;
    }

    function hidePopup(n) {
        root.popupIds = root.popupIds.filter(id => id !== n.id);
    }

    function clear() {
        for (const n of server.trackedNotifications.values.slice())
            n.dismiss();
        root.popupIds = [];
    }

    function isCritical(n) {
        return n.urgency === NotificationUrgency.Critical;
    }

    function ago(n) {
        const t = root.arrived[n.id];
        if (!t)
            return "";
        const min = Math.floor((clock.date - t) / 60000);
        if (min < 1)
            return I18n.tr("ahora");
        if (min < 60)
            return I18n.tr("hace %1 min").arg(min);
        return I18n.tr("hace %1 h").arg(Math.floor(min / 60));
    }

    SystemClock {
        id: clock
        precision: SystemClock.Minutes
    }

    NotificationServer {
        id: server

        actionsSupported: true
        imageSupported: true
        persistenceSupported: true
        keepOnReload: true

        onNotification: notification => {
            notification.tracked = true;
            const arrived = Object.assign({}, root.arrived);
            // Del mismo reloj que usa ago(), así las dos horas coinciden.
            arrived[notification.id] = clock.date;
            root.arrived = arrived;
            if (!root.dnd || root.isCritical(notification))
                root.popupIds = root.popupIds.concat([notification.id]).slice(-4);
        }
    }

    // `qs -c cactus ipc call notifications toggle` (y show, hide, dnd, clear).
    IpcHandler {
        target: "notifications"

        function toggle(): void {
            NotchState.toggle("notifications", null);
        }

        function show(): void {
            NotchState.open("notifications", null);
        }

        function hide(): void {
            if (root.centerOpen)
                NotchState.close();
        }

        function dnd(): void {
            root.dnd = !root.dnd;
        }

        function clear(): void {
            root.clear();
        }
    }
}
