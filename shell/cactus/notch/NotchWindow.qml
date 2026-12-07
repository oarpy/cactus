import QtQuick
import Quickshell
import Quickshell.Wayland
import Quickshell.Services.Mpris
import qs.theme
import qs.common
import qs.bar
import qs.notifications
import qs.launcher
import qs.tuna
import qs.capture

// El panel que se despliega desde el notch: arriba lo mismo que el notch de
// la barra (que queda tapado) y abajo el panel elegido en NotchState:
// notificaciones, calendario, reproductor, Wi-Fi, Bluetooth, sonido o
// sistema. Con la barra abajo (o sin notch), una tarjeta pegada a la barra
// sobre el módulo tocado. Un clic afuera o Esc lo cierra.
//
// Sin panel abierto, el notch está vivo: muestra lo que pasa (activity) sin
// tomar el teclado y dejando pasar los clics fuera de él: Tuna escuchando,
// pensando o respondiendo (TunaState), una instalación del launcher
// (Packages, con el launcher cerrado) y, unos segundos, lo que empezó a
// sonar, y la cuenta regresiva o la grabación de una captura (CaptureState).
PanelWindow {
    id: win

    required property var modelData
    screen: modelData

    readonly property bool here: (NotchState.screen === null ? Quickshell.screens[0]?.name : NotchState.screen?.name) === modelData?.name
    readonly property bool open: NotchState.panel !== "" && here

    // Lo que está pasando, si no hay un panel abierto: "capture", "tuna",
    // "install", "media" o "".
    readonly property string activity: {
        if (!win.here || NotchState.panel !== "")
            return "";
        // La cuenta regresiva de una captura y la grabación de una región
        // (grabando la pantalla entera, el notch saldría en el video).
        if (CaptureState.countdown > 0 || ((CaptureState.recording || CaptureState.starting) && CaptureState.recordRect !== null))
            return "capture";
        // Lo que se le pide desde el launcher se ve ahí (TunaReply).
        if (TunaState.active && !(LauncherState.open && TunaAsk.active))
            return "tuna";
        if ((Packages.busy || win.installFlash) && Packages.job !== "" && !LauncherState.open)
            return "install";
        if (win.mediaFlash && win.player)
            return "media";
        return "";
    }
    readonly property bool showing: win.open || win.activity !== ""
    // La última actividad: se sigue viendo mientras se va.
    property string shownActivity: ""
    onActivityChanged: if (activity !== "")
        shownActivity = activity

    // Al terminar una instalación, el aviso queda unos segundos.
    property bool installFlash: false
    Connections {
        target: Packages
        function onPhaseChanged() {
            if (Packages.phase === "done") {
                win.installFlash = true;
                installTimer.restart();
            }
        }
    }
    Timer {
        id: installTimer
        interval: 4000
        onTriggered: win.installFlash = false
    }

    // Lo que suena: cuando cambia el tema y está sonando, se muestra un rato.
    readonly property var player: Mpris.players.values.find(p => p.isPlaying) ?? null
    readonly property string track: win.player ? (win.player.trackTitle ?? "") + "\u0001" + (win.player.trackArtist ?? "") : ""
    property bool mediaFlash: false
    property bool mediaReady: false
    onTrackChanged: if (win.mediaReady && win.player && win.player.trackTitle) {
        win.mediaFlash = true;
        mediaTimer.restart();
    }
    Timer {
        id: mediaTimer
        interval: 5000
        onTriggered: win.mediaFlash = false
    }
    // Lo que ya sonaba al arrancar la shell no se anuncia.
    Timer {
        interval: 3000
        running: true
        onTriggered: win.mediaReady = true
    }
    // El último panel abierto: se sigue viendo mientras se cierra.
    property string shown: ""
    onOpenChanged: if (open)
        shown = NotchState.panel
    Connections {
        target: NotchState
        function onPanelChanged() {
            if (NotchState.panel !== "") {
                win.shown = NotchState.panel;
                win.shownActivity = "";
            }
        }
    }

    visible: reveal.active

    // Con un panel abierto, toda la pantalla (un clic afuera lo cierra);
    // con una actividad, solo el notch.
    mask: Region {
        item: hit
    }

    Item {
        id: hit
        x: win.open ? 0 : frame.x + frame.flare
        y: win.open ? 0 : frame.y
        width: win.open ? parent.width : Math.max(0, frame.width - frame.flare * 2)
        height: win.open ? parent.height : frame.height
    }
    anchors {
        top: true
        bottom: true
        left: true
        right: true
    }
    exclusionMode: ExclusionMode.Ignore
    focusable: true
    color: "transparent"
    WlrLayershell.layer: WlrLayer.Overlay
    WlrLayershell.keyboardFocus: win.open ? WlrKeyboardFocus.OnDemand : WlrKeyboardFocus.None
    WlrLayershell.namespace: "cactus-notch"

    // Con la barra arriba y notch, el panel sale del notch. Si no (barra
    // abajo, sin notch o abierto desde un módulo de los costados), es una
    // tarjeta pegada a la barra, sobre el módulo que se tocó.
    readonly property bool attached: BarCatalog.notch && NotchState.fromNotch
    readonly property bool atBottom: BarCatalog.position === "bottom"
    // La tarjeta de un módulo va debajo de la barra si está arriba y arriba
    // de la barra si está abajo.
    readonly property bool below: !win.atBottom

    Reveal {
        id: reveal
        item: win.contentItem
        open: win.showing
        distance: win.atBottom ? 12 : -12
    }

    MouseArea {
        anchors.fill: parent
        enabled: win.open
        onClicked: NotchState.close()
    }

    Item {
        id: frame

        readonly property real flare: win.attached ? notch.flare : 0
        readonly property real headHeight: win.attached ? BarCatalog.height : 0
        readonly property real contentWidth: Math.max(win.attached ? head.implicitWidth - notch.flare * 2 : 0, loader.item ? loader.item.implicitWidth + 32 : 0)
        // Centrado donde está el notch de la barra o el módulo tocado (o en
        // el medio), sin salirse de la pantalla.
        readonly property real centerX: {
            if (win.attached)
                return NotchState.centers[win.modelData?.name ?? ""] ?? parent.width / 2;
            // El panel sale del módulo que lo abrió, también mientras se va
            // (en la salida win.open ya es false): si no, el fantasma salta al
            // medio. Las actividades van centradas.
            if (NotchState.anchorX >= 0 && (win.open || (win.activity === "" && win.shownActivity === "")))
                return NotchState.anchorX;
            return parent.width / 2;
        }

        focus: win.open
        Keys.onEscapePressed: NotchState.close()

        x: Math.round(Math.max(win.attached ? 0 : 8, Math.min(parent.width - width - (win.attached ? 0 : 8), centerX - width / 2)))
        // Con notch, pegado al borde de la barra (arriba o abajo); sin notch,
        // una tarjeta al lado de la barra, sobre el módulo: debajo si la
        // barra está arriba y arriba si está abajo.
        y: win.attached ? (win.atBottom ? parent.height - height : 0) : (win.below ? BarCatalog.height + 8 : parent.height - BarCatalog.height - 8 - height)
        width: contentWidth + flare * 2
        height: headHeight + (loader.item ? loader.item.implicitHeight + (win.attached ? 18 : 32) : 0)
        opacity: reveal.opacity
        transform: Translate {
            y: win.attached ? (win.atBottom ? Math.max(0, reveal.shift) : Math.min(0, reveal.shift)) : reveal.shift
        }

        NotchShape {
            id: notch
            visible: win.attached
            anchors.fill: parent
            flipped: win.atBottom
        }

        Rectangle {
            visible: !win.attached
            anchors.fill: parent
            radius: Theme.radius(24)
            color: Theme.notch
            border.width: Theme.border
            border.color: Theme.c.outline
        }

        // Que un clic adentro no lo cierre. En una actividad, tocar la
        // música abre el reproductor y tocar la instalación, el launcher.
        MouseArea {
            x: frame.flare
            width: parent.width - frame.flare * 2
            height: parent.height
            cursorShape: !win.open && (win.shownActivity === "media" || win.shownActivity === "install") ? Qt.PointingHandCursor : Qt.ArrowCursor
            onClicked: {
                if (win.open)
                    return;
                if (win.shownActivity === "media")
                    NotchState.open("media", win.modelData);
                else if (win.shownActivity === "install")
                    LauncherState.show();
            }
        }

        // Lo mismo que el notch de la barra, en el mismo lugar.
        NotchBar {
            id: head
            visible: win.attached
            anchors.horizontalCenter: parent.horizontalCenter
            // Con la barra abajo, el notch queda abajo y el panel crece hacia arriba.
            y: win.atBottom ? frame.height - frame.headHeight : 0
            width: implicitWidth
            height: frame.headHeight
            barWindow: win
            screen: win.modelData
            zones: BarCatalog.mode === "island" ? ["left", "center", "right"] : ["center"]
            hoverEnabled: false
        }

        Loader {
            id: loader
            x: frame.flare + 16
            y: win.attached && !win.atBottom ? frame.headHeight : (win.attached ? 18 : 16)
            width: frame.contentWidth - 32
            sourceComponent: win.open || win.activity === "" && win.shownActivity === "" ? (({
                        notifications: notificationsPanel,
                        control: controlPanel,
                        calendar: calendarPanel,
                        media: mediaPanel,
                        network: networkPanel,
                        bluetooth: bluetoothPanel,
                        volume: volumePanel,
                        system: systemPanel
                    })[win.shown] ?? null) : (({
                        capture: captureActivity,
                        tuna: tunaActivity,
                        install: installActivity,
                        media: mediaActivity
                    })[win.shownActivity] ?? null)
        }
    }

    Component {
        id: captureActivity
        CaptureActivity {}
    }
    Component {
        id: tunaActivity
        TunaActivity {}
    }
    Component {
        id: installActivity
        InstallActivity {}
    }
    Component {
        id: mediaActivity
        MediaActivity {
            player: win.player
        }
    }
    Component {
        id: controlPanel
        ControlPanel {}
    }
    Component {
        id: notificationsPanel
        NotificationsPanel {}
    }
    Component {
        id: calendarPanel
        CalendarPanel {}
    }
    Component {
        id: mediaPanel
        MediaPanel {}
    }
    Component {
        id: networkPanel
        NetworkPanel {}
    }
    Component {
        id: bluetoothPanel
        BluetoothPanel {}
    }
    Component {
        id: volumePanel
        VolumePanel {}
    }
    Component {
        id: systemPanel
        SystemPanel {}
    }
}
