import QtQuick
import Quickshell
import Quickshell.Io
import Quickshell.Bluetooth
import Quickshell.Networking
import Quickshell.Services.Mpris
import Quickshell.Services.Pipewire
import Quickshell.Services.UPower
import qs.theme
import qs.config
import qs.common
import qs.bar
import qs.notifications
import qs.tuna

// El centro de control: todo en una grilla bento de tiles de distintos
// tamaños (6 columnas × 4 filas). La hora y el clima y Tuna van grandes; la
// música, el sistema, el volumen y el brillo, medianos; Wi-Fi, Bluetooth,
// No molestar y Rendimiento son tiles que se prenden y apagan; abajo, los
// escritorios y las notificaciones. Se abre desde el notch (panel
// "control", Mod+A o el botón de la barra) y sigue el estilo: redondeado
// en Material y Bento, en bloques en Pixel Art y Neobrutalismo.
Item {
    id: root

    readonly property int cols: 6
    readonly property int rows: 4
    readonly property int gap: 10
    readonly property real cellW: (width - gap * (cols - 1)) / cols
    readonly property real cellH: Theme.pixel ? 126 : 118

    implicitWidth: Theme.pixel ? 900 : 840
    implicitHeight: rows * cellH + (rows - 1) * gap + 6

    Component.onCompleted: {
        SystemStats.watch();
        WeatherState.watch();
    }
    Component.onDestruction: {
        SystemStats.unwatch();
        WeatherState.unwatch();
    }

    SystemClock {
        id: clock
        precision: SystemClock.Minutes
    }

    readonly property var player: Mpris.players.values.find(p => p.isPlaying) ?? Mpris.players.values.find(p => p.trackTitle) ?? null
    readonly property var sink: Pipewire.defaultAudioSink
    readonly property var adapter: Bluetooth.defaultAdapter
    readonly property var report: WeatherState.report

    PwObjectTracker {
        objects: [root.sink]
    }

    // Brillo: brightnessctl (sin pantalla con brillo, el tile lo dice).
    property real brightness: -1
    Process {
        running: true
        command: ["brightnessctl", "-m", "-c", "backlight", "info"]
        stdout: StdioCollector {
            onStreamFinished: {
                const f = text.trim().split(",");
                if (f.length >= 5 && Number(f[4]) > 0)
                    root.brightness = Number(f[2]) / Number(f[4]);
            }
        }
    }
    function setBrightness(v) {
        root.brightness = v;
        Quickshell.execDetached(["brightnessctl", "-q", "-c", "backlight", "set", Math.round(v * 100) + "%"]);
    }

    // Un tile de la grilla: columna, fila y cuántas ocupa.
    component Tile: Rectangle {
        property int col
        property int row
        property int colSpan: 1
        property int rowSpan: 1
        x: col * (root.cellW + root.gap)
        y: row * (root.cellH + root.gap)
        width: colSpan * root.cellW + (colSpan - 1) * root.gap
        height: rowSpan * root.cellH + (rowSpan - 1) * root.gap
        radius: Theme.radius(Theme.bento ? 22 : 24)
        color: Theme.notchRaised
        border.width: Theme.hard ? 3 : (Theme.bento ? 1 : 0)
        border.color: Theme.hard ? Theme.notchFgDim : Theme.notchTrack
        clip: true
    }

    // Un tile que se prende y se apaga.
    component Toggle: Tile {
        id: toggle
        property string icon
        property string label
        property string status
        property bool on: false
        signal flipped

        color: toggle.on ? Theme.c.accentContainer : Theme.notchRaised

        Rectangle {
            x: 14
            y: 14
            width: 40
            height: 40
            radius: Theme.radius(20)
            color: toggle.on ? Theme.c.onAccentContainer : Theme.notchTrack

            Icon {
                anchors.centerIn: parent
                name: toggle.icon
                size: 22
                filled: true
                color: toggle.on ? Theme.c.accentContainer : Theme.notchFg
            }
        }

        Column {
            x: 14
            anchors.bottom: parent.bottom
            anchors.bottomMargin: 12
            width: parent.width - 28
            spacing: 1

            Text {
                width: parent.width
                text: toggle.label
                color: toggle.on ? Theme.c.onAccentContainer : Theme.notchFg
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 10 : 15
                font.weight: Font.Bold
                elide: Text.ElideRight
            }

            Text {
                width: parent.width
                text: toggle.status
                color: toggle.on ? Theme.c.onAccentContainer : Theme.notchFgDim
                opacity: toggle.on ? 0.8 : 1
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 17 : 12
                elide: Text.ElideRight
            }
        }

        MouseArea {
            anchors.fill: parent
            cursorShape: Qt.PointingHandCursor
            onClicked: toggle.flipped()
        }
    }

    // Un anillo de porcentaje (procesador, memoria, temperatura).
    component Ring: Item {
        id: ring
        property real value: 0
        property string label
        property string text
        property color tint: Theme.notchAccent
        width: 74
        height: 92

        Canvas {
            id: arc
            width: 74
            height: 74
            onPaint: {
                const ctx = getContext("2d");
                ctx.reset();
                ctx.lineWidth = Theme.hard ? 9 : 8;
                ctx.lineCap = Theme.hard ? "butt" : "round";
                ctx.strokeStyle = Theme.notchTrack;
                ctx.beginPath();
                ctx.arc(37, 37, 31, 0, Math.PI * 2);
                ctx.stroke();
                ctx.strokeStyle = ring.tint;
                ctx.beginPath();
                ctx.arc(37, 37, 31, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * Math.max(0.01, Math.min(1, ring.value)));
                ctx.stroke();
            }
            Connections {
                target: ring
                function onValueChanged() {
                    arc.requestPaint();
                }
                function onTintChanged() {
                    arc.requestPaint();
                }
            }
        }

        Text {
            anchors.centerIn: arc
            text: ring.text
            color: Theme.notchFg
            font.family: Theme.fontDisplay
            font.pixelSize: Theme.pixel ? 10 : 15
            font.weight: Font.Bold
        }

        Text {
            anchors.horizontalCenter: parent.horizontalCenter
            anchors.bottom: parent.bottom
            text: ring.label
            color: Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 16 : 12
        }
    }

    // ---- La hora y el clima (grande, en el color de acento) ----
    Tile {
        col: 0
        row: 0
        colSpan: 2
        rowSpan: 2
        color: Theme.notchAccent

        Text {
            x: 20
            y: 18
            text: clock.date.toLocaleDateString(I18n.locale, I18n.tr("dddd d 'de' MMMM"))
            color: Theme.notchOnAccent
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 19 : 14
            font.weight: Font.DemiBold
        }

        Icon {
            anchors.right: parent.right
            anchors.rightMargin: 18
            y: 16
            name: root.report?.icon ?? "partly_cloudy_day"
            size: 30
            filled: true
            color: Theme.notchOnAccent
        }

        Text {
            x: 16
            anchors.verticalCenter: parent.verticalCenter
            anchors.verticalCenterOffset: -4
            text: Qt.formatDateTime(clock.date, "HH:mm")
            color: Theme.notchOnAccent
            font.family: Theme.fontDisplay
            font.pixelSize: Theme.pixel ? 44 : 84
            font.weight: Font.Bold
            font.letterSpacing: Theme.pixel ? 0 : -3
        }

        Text {
            x: 20
            anchors.bottom: parent.bottom
            anchors.bottomMargin: 18
            width: parent.width - 40
            text: root.report ? root.report.temp + "° · " + root.report.desc + (root.report.days?.length ? I18n.tr(" · máx. %1°").arg(root.report.days[0].max) : "") : I18n.tr("Sin datos del clima")
            color: Theme.notchOnAccent
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 18 : 13
            font.weight: Font.Medium
            elide: Text.ElideRight
        }
    }

    // ---- Tuna (grande) ----
    Tile {
        id: tunaTile
        col: 2
        row: 0
        colSpan: 2
        rowSpan: 2
        color: Theme.mix(Theme.notchRaised, Theme.c.accent2, 0.22)

        Row {
            x: 18
            y: 16
            spacing: 12

            TunaFace {
                width: 44
                mood: TunaAsk.busy ? "think" : (TunaState.active ? TunaState.mood : "happy")
                level: TunaState.level
            }

            Column {
                anchors.verticalCenter: parent.verticalCenter
                spacing: 2

                Text {
                    text: "Tuna"
                    color: Theme.notchFg
                    font.family: Theme.fontDisplay
                    font.pixelSize: Theme.pixel ? 13 : 20
                    font.weight: Font.Bold
                }

                Text {
                    text: I18n.tr("Ctrl+Espacio o decí «Tuna»")
                    color: Theme.notchFgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 16 : 12
                }
            }
        }

        // Lo último que respondió (o lo que está haciendo).
        Text {
            x: 18
            y: 76
            width: parent.width - 36
            height: parent.height - 76 - 62
            text: {
                if (TunaAsk.busy)
                    return TunaAsk.tool !== "" ? TunaAsk.tool + "…" : I18n.tr("Pensando…");
                if (TunaAsk.error !== "")
                    return TunaAsk.error;
                if (TunaAsk.answer !== "")
                    return TunaAsk.answer;
                if (TunaState.text !== "")
                    return TunaState.text;
                return I18n.tr("Pedile algo: abrir apps, cambiar el volumen, instalar programas…");
            }
            color: TunaAsk.answer !== "" || TunaState.text !== "" ? Theme.notchFg : Theme.notchFgDim
            font.family: Theme.fontBody
            font.pixelSize: Theme.pixel ? 19 : 14
            lineHeight: Theme.pixel ? 0.95 : 1.2
            wrapMode: Text.Wrap
            elide: Text.ElideRight
        }

        // Pedirle algo escribiendo, o hablarle.
        Rectangle {
            x: 14
            anchors.bottom: parent.bottom
            anchors.bottomMargin: 14
            width: parent.width - 28
            height: 44
            radius: Theme.radius(22)
            color: Theme.notch
            border.width: Theme.hard ? 2 : 0
            border.color: Theme.notchFgDim

            Icon {
                x: 14
                anchors.verticalCenter: parent.verticalCenter
                name: "auto_awesome"
                size: 18
                color: Theme.notchFgDim
            }

            TextInput {
                id: ask
                x: 42
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width - 42 - 50
                color: Theme.notchFg
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 19 : 14
                clip: true
                Keys.onReturnPressed: {
                    TunaAsk.ask(text);
                    text = "";
                }
                Keys.onEnterPressed: {
                    TunaAsk.ask(text);
                    text = "";
                }

                Text {
                    visible: ask.text === ""
                    anchors.verticalCenter: parent.verticalCenter
                    text: I18n.tr("Pedile algo a Tuna…")
                    color: Theme.notchFgDim
                    font: ask.font
                }
            }

            Rectangle {
                anchors.right: parent.right
                anchors.rightMargin: 4
                anchors.verticalCenter: parent.verticalCenter
                width: 36
                height: 36
                radius: Theme.radius(18)
                color: Theme.c.accent2

                Icon {
                    anchors.centerIn: parent
                    name: "mic"
                    size: 20
                    filled: true
                    color: Qt.darker(Theme.c.accent2, 4)
                }

                MouseArea {
                    anchors.fill: parent
                    cursorShape: Qt.PointingHandCursor
                    onClicked: {
                        NotchState.close();
                        Quickshell.execDetached(Config.tunaVoice);
                    }
                }
            }
        }
    }

    // ---- La música ----
    Tile {
        col: 4
        row: 0
        colSpan: 2

        Rectangle {
            id: art
            x: 12
            anchors.verticalCenter: parent.verticalCenter
            width: parent.height - 24
            height: width
            radius: Theme.radius(16)
            color: Theme.mix(Theme.notchTrack, Theme.c.accent2, 0.35)
            clip: true

            Icon {
                anchors.centerIn: parent
                visible: !cover.ready
                name: "album"
                size: 30
                filled: true
                color: Theme.notchFg
            }

            CoverArt {
                id: cover
                anchors.fill: parent
                radius: Theme.radius(16)
                source: root.player?.trackArtUrl ?? ""
            }
        }

        Column {
            anchors.left: art.right
            anchors.leftMargin: 12
            anchors.right: parent.right
            anchors.rightMargin: 12
            anchors.verticalCenter: parent.verticalCenter
            spacing: 2

            Text {
                width: parent.width
                text: root.player?.trackTitle || I18n.tr("No suena nada")
                color: Theme.notchFg
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 10 : 15
                font.weight: Font.Bold
                elide: Text.ElideRight
            }

            Text {
                width: parent.width
                text: root.player?.trackArtist ?? ""
                color: Theme.notchFgDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 17 : 12
                elide: Text.ElideRight
            }

            Item {
                width: 1
                height: 6
            }

            Row {
                visible: !!root.player
                spacing: 6

                Repeater {
                    model: [
                        {
                            icon: "skip_previous",
                            go: () => root.player.previous()
                        },
                        {
                            icon: root.player?.isPlaying ? "pause" : "play_arrow",
                            go: () => root.player.togglePlaying()
                        },
                        {
                            icon: "skip_next",
                            go: () => root.player.next()
                        }
                    ]

                    delegate: Rectangle {
                        required property var modelData
                        required property int index
                        width: index === 1 ? 46 : 34
                        height: 34
                        radius: Theme.radius(17)
                        color: index === 1 ? Theme.notchAccent : Theme.notchTrack

                        Icon {
                            anchors.centerIn: parent
                            name: parent.modelData.icon
                            size: 20
                            filled: true
                            color: parent.index === 1 ? Theme.notchOnAccent : Theme.notchFg
                        }

                        MouseArea {
                            anchors.fill: parent
                            cursorShape: Qt.PointingHandCursor
                            onClicked: parent.modelData.go()
                        }
                    }
                }
            }
        }
    }

    // ---- Interruptores ----
    Toggle {
        col: 4
        row: 1
        icon: "wifi"
        label: "Wi-Fi"
        on: Networking.wifiEnabled
        status: Networking.wifiEnabled ? I18n.tr("Prendido") : I18n.tr("Apagado")
        onFlipped: Networking.wifiEnabled = !Networking.wifiEnabled
    }

    Toggle {
        col: 5
        row: 1
        icon: "bluetooth"
        label: "Bluetooth"
        on: root.adapter?.enabled ?? false
        status: !root.adapter ? I18n.tr("Sin adaptador") : (root.adapter.enabled ? I18n.tr("Prendido") : I18n.tr("Apagado"))
        onFlipped: if (root.adapter)
            root.adapter.enabled = !root.adapter.enabled
    }

    Toggle {
        col: 0
        row: 2
        icon: "do_not_disturb_on"
        label: I18n.tr("No molestar")
        on: Notifs.dnd
        status: Notifs.dnd ? I18n.tr("Los avisos esperan") : I18n.tr("Apagado")
        onFlipped: Notifs.dnd = !Notifs.dnd
    }

    Toggle {
        col: 1
        row: 2
        icon: "bolt"
        label: I18n.tr("Rendimiento")
        on: PowerProfiles.profile === PowerProfile.Performance
        status: on ? I18n.tr("Al máximo") : (PowerProfiles.profile === PowerProfile.PowerSaver ? I18n.tr("Ahorro") : I18n.tr("Equilibrado"))
        onFlipped: PowerProfiles.profile = on ? PowerProfile.Balanced : (PowerProfiles.hasPerformanceProfile ? PowerProfile.Performance : PowerProfile.Balanced)
    }

    // ---- Volumen y brillo ----
    Tile {
        col: 2
        row: 2
        colSpan: 2

        Column {
            x: 16
            anchors.verticalCenter: parent.verticalCenter
            width: parent.width - 32
            spacing: 8

            NotchSlider {
                label: I18n.tr("Volumen")
                value: root.sink?.audio?.volume ?? 0
                muted: root.sink?.audio?.muted ?? false
                onMoved: v => {
                    if (root.sink?.audio)
                        root.sink.audio.volume = v;
                }
            }

            NotchSlider {
                visible: root.brightness >= 0
                label: I18n.tr("Brillo")
                value: Math.max(0, root.brightness)
                onMoved: v => root.setBrightness(v)
            }
        }
    }

    // ---- El sistema ----
    Tile {
        col: 4
        row: 2
        colSpan: 2
        rowSpan: 2

        Text {
            x: 18
            y: 14
            text: I18n.tr("Sistema")
            color: Theme.notchFg
            font.family: Theme.fontDisplay
            font.pixelSize: Theme.pixel ? 12 : 17
            font.weight: Font.Bold
        }

        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            y: 48
            spacing: 14

            Ring {
                label: I18n.tr("CPU")
                value: SystemStats.cpu
                text: Math.round(SystemStats.cpu * 100) + "%"
            }

            Ring {
                label: I18n.tr("RAM")
                value: SystemStats.ram
                text: Math.round(SystemStats.ram * 100) + "%"
                tint: Theme.c.accent2
            }

            Ring {
                visible: SystemStats.temp >= 0
                label: I18n.tr("Temp.")
                value: SystemStats.temp / 100
                text: Math.round(SystemStats.temp) + "°"
                tint: Theme.mix(Theme.notchAccent, Theme.c.accent2, 0.5)
            }
        }

        Column {
            x: 18
            anchors.bottom: parent.bottom
            anchors.bottomMargin: 16
            width: parent.width - 36
            spacing: 6

            Item {
                width: parent.width
                height: 16

                Text {
                    text: I18n.tr("Disco /")
                    color: Theme.notchFg
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 17 : 12
                }

                Text {
                    anchors.right: parent.right
                    text: I18n.tr("%1% usado").arg(Math.round(SystemStats.disk * 100))
                    color: Theme.notchFgDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 17 : 12
                }
            }

            Rectangle {
                width: parent.width
                height: 8
                radius: Theme.radius(4)
                color: Theme.notchTrack

                Rectangle {
                    width: parent.width * Math.min(1, SystemStats.disk)
                    height: parent.height
                    radius: Theme.radius(4)
                    color: Theme.notchAccent
                }
            }
        }
    }

    // ---- Los escritorios ----
    Tile {
        col: 0
        row: 3
        colSpan: 2

        readonly property var sets: Workspaces.of(NotchState.screen ?? Quickshell.screens[0]).slice(0, 6)

        Text {
            x: 16
            y: 12
            text: I18n.tr("Escritorios")
            color: Theme.notchFg
            font.family: Theme.fontDisplay
            font.pixelSize: Theme.pixel ? 10 : 15
            font.weight: Font.Bold
        }

        Row {
            id: desks
            x: 14
            anchors.bottom: parent.bottom
            anchors.bottomMargin: 14
            spacing: 8

            Repeater {
                model: parent.parent.sets.length

                delegate: Rectangle {
                    required property int index
                    readonly property var set: desks.parent.sets[index] ?? null
                    width: (desks.parent.width - 28 - 8 * (Math.max(1, desks.parent.sets.length) - 1)) / Math.max(1, desks.parent.sets.length)
                    height: 54
                    radius: Theme.radius(12)
                    color: set?.active ? Theme.notchAccent : Theme.notchTrack

                    Text {
                        anchors.centerIn: parent
                        text: parent.index + 1
                        color: parent.set?.active ? Theme.notchOnAccent : Theme.notchFg
                        font.family: Theme.fontDisplay
                        font.pixelSize: Theme.pixel ? 12 : 18
                        font.weight: Font.Bold
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: if (parent.set?.canActivate)
                            parent.set.activate()
                    }
                }
            }
        }
    }

    // ---- Las notificaciones ----
    Tile {
        col: 2
        row: 3
        colSpan: 2

        Row {
            x: 16
            y: 12
            spacing: 8

            Text {
                text: I18n.tr("Notificaciones")
                color: Theme.notchFg
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 10 : 15
                font.weight: Font.Bold
            }

            Rectangle {
                visible: Notifs.all.length > 0
                anchors.verticalCenter: parent.verticalCenter
                width: Math.max(height, n.implicitWidth + 12)
                height: 20
                radius: Theme.radius(10)
                color: Theme.c.accent2

                Text {
                    id: n
                    anchors.centerIn: parent
                    text: Notifs.all.length
                    color: Qt.darker(Theme.c.accent2, 4)
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 16 : 12
                    font.weight: Font.Bold
                }
            }
        }

        Column {
            x: 16
            y: 40
            width: parent.width - 32
            spacing: 6

            Text {
                visible: Notifs.all.length === 0
                text: I18n.tr("No hay notificaciones")
                color: Theme.notchFgDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 18 : 13
            }

            Repeater {
                model: Notifs.all.slice(0, 2)

                delegate: Text {
                    required property var modelData
                    width: parent.width
                    text: "<b>" + (modelData.appName || I18n.tr("Aviso")) + "</b> · " + (modelData.summary || modelData.body || "")
                    textFormat: Text.StyledText
                    color: Theme.notchFg
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 17 : 13
                    elide: Text.ElideRight
                }
            }
        }

        MouseArea {
            anchors.fill: parent
            cursorShape: Qt.PointingHandCursor
            onClicked: NotchState.open("notifications", NotchState.screen, NotchState.anchorX, NotchState.fromNotch)
        }
    }
}
