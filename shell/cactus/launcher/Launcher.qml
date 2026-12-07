import QtQuick
import Quickshell
import Quickshell.Wayland
import qs.theme
import qs.config
import qs.common
import qs.polkit
import qs.tuna

// Launcher: busca apps, acciones de cactus y le pregunta a Tuna.
// Flechas para moverse, Enter para abrir, Tab para cambiar de filtro,
// Esc o clic afuera para cerrar.
PanelWindow {
    id: win

    visible: reveal.active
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
    WlrLayershell.keyboardFocus: WlrKeyboardFocus.Exclusive
    WlrLayershell.namespace: "cactus-launcher"

    Reveal {
        id: reveal
        item: win.contentItem
        open: LauncherState.open
        distance: -24 // entra desde arriba
    }

    readonly property var modes: [
        {
            id: "all",
            label: I18n.tr("Todo")
        },
        {
            id: "apps",
            label: I18n.tr("Apps")
        },
        {
            id: "actions",
            label: I18n.tr("Acciones")
        },
        {
            id: "packages",
            label: I18n.tr("Paquetes")
        },
        {
            id: "tuna",
            label: "Tuna"
        }
    ]
    // Mientras instala un paquete con el launcher abierto, la contraseña de
    // polkit se pide acá (InstallJob) y no en la ventana de polkit.
    Binding {
        target: PolkitState
        property: "inLauncher"
        value: Packages.busy && LauncherState.open
    }

    readonly property var results: Search.results(LauncherState.query, LauncherState.mode)
    // La fila elegida es la actual de la lista: las filas la leen con
    // ListView.isCurrentItem y no con el id de la ventana (en Quickshell,
    // `win` llegó a valer undefined dentro de las filas y la marca no se
    // veía).
    property alias selected: list.currentIndex

    onResultsChanged: selected = results.length > 0 ? 0 : -1
    function prime() {
        input.text = LauncherState.query;
        input.forceActiveFocus();
        // Una respuesta vieja de Tuna no queda al volver a abrir.
        TunaAsk.dismiss();
    }

    onVisibleChanged: if (visible)
        prime()

    // Si se reabre mientras todavía se está yendo, la ventana no cambia de
    // visible: se prepara igual.
    Connections {
        target: LauncherState

        function onOpenChanged() {
            if (LauncherState.open && win.visible)
                win.prime();
        }
    }

    function run(i) {
        const r = results[i];
        if (!r || !r.run)
            return;
        if (!r.keepOpen)
            LauncherState.hide();
        r.run();
    }

    function cycleMode(step) {
        const i = modes.findIndex(m => m.id === LauncherState.mode);
        LauncherState.mode = modes[(i + step + modes.length) % modes.length].id;
    }

    // Fondo oscurecido; un clic afuera cierra.
    Rectangle {
        anchors.fill: parent
        color: Theme.hard ? "#99000000" : "#66000000"
        opacity: Theme.frames(Math.min(1, reveal.value))

        MouseArea {
            anchors.fill: parent
            onClicked: LauncherState.hide()
        }
    }

    Item {
        id: card

        width: 640
        height: body.implicitHeight + (Theme.hard ? 36 : 0) + 40
        anchors.horizontalCenter: parent.horizontalCenter
        y: Math.round(parent.height * 0.14) + reveal.shift
        opacity: reveal.opacity
        scale: reveal.scale
        transformOrigin: Item.Top

        // Que un clic en la tarjeta no la cierre.
        MouseArea {
            anchors.fill: parent
        }

        Rectangle {
            visible: Theme.hard
            x: Theme.shadowOffset + 2
            y: Theme.shadowOffset + 2
            width: parent.width
            height: parent.height
            color: Theme.c.shadow
        }

        Rectangle {
            anchors.fill: parent
            radius: Theme.radius(36)
            color: Theme.c.surface
            border.width: Theme.border
            border.color: Theme.c.outline
        }

        // Barra de título, solo en Pixel Art.
        Rectangle {
            id: titleBar
            visible: Theme.hard
            x: Theme.border
            y: Theme.border
            width: parent.width - Theme.border * 2
            height: Theme.hard ? 36 : 0
            color: Theme.c.accent

            Text {
                anchors.verticalCenter: parent.verticalCenter
                x: 12
                text: I18n.tr("Launcher")
                color: Theme.c.onAccent
                font.family: Theme.fontDisplay
                font.pixelSize: Theme.pixel ? 12 : 17
            }
        }

        Column {
            id: body

            x: 20
            y: (Theme.hard ? titleBar.height + Theme.border : 0) + 20
            width: parent.width - 40
            spacing: 14

            // Campo de búsqueda.
            Rectangle {
                width: parent.width
                height: 56
                radius: Theme.radius(28)
                // Pixel Art: una consola oscura; Neobrutalismo: un bloque con borde.
                color: Theme.pixel ? Theme.c.outline : (Theme.brutal ? Theme.c.surface : Theme.c.surfaceHigh)
                border.width: Theme.brutal ? Theme.border : 0
                border.color: Theme.c.outline

                Text {
                    id: prompt
                    anchors.verticalCenter: parent.verticalCenter
                    x: 20
                    text: Theme.hard ? ">" : I18n.tr("Buscar")
                    visible: Theme.hard || input.text === ""
                    color: Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 26 : 17
                }

                TextInput {
                    id: input

                    anchors.verticalCenter: parent.verticalCenter
                    x: Theme.hard ? 44 : 20
                    width: parent.width - x - 64
                    color: Theme.c.text
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 26 : 18
                    clip: true
                    focus: true
                    cursorDelegate: Rectangle {
                        width: Theme.hard ? 12 : 2
                        color: Theme.c.accent
                    }

                    onTextChanged: LauncherState.query = text

                    Keys.onPressed: event => {
                        switch (event.key) {
                        case Qt.Key_Escape:
                            LauncherState.hide();
                            break;
                        case Qt.Key_Down:
                            win.selected = Math.min(win.selected + 1, win.results.length - 1);
                            break;
                        case Qt.Key_Up:
                            win.selected = Math.max(win.selected - 1, 0);
                            break;
                        case Qt.Key_Tab:
                            win.cycleMode(1);
                            break;
                        case Qt.Key_Backtab:
                            win.cycleMode(-1);
                            break;
                        case Qt.Key_Return:
                        case Qt.Key_Enter:
                            win.run(win.selected);
                            break;
                        default:
                            return;
                        }
                        event.accepted = true;
                    }
                }

                // Botón de voz: le habla a Tuna.
                Rectangle {
                    anchors.verticalCenter: parent.verticalCenter
                    anchors.right: parent.right
                    anchors.rightMargin: 8
                    width: 40
                    height: 40
                    radius: Theme.radius(20)
                    color: Theme.hard ? Theme.c.surfaceHigh : Theme.c.surfaceHighest

                    Rectangle {
                        anchors.horizontalCenter: parent.horizontalCenter
                        y: 9
                        width: 10
                        height: 16
                        radius: Theme.radius(5)
                        color: Theme.c.accent
                    }

                    Rectangle {
                        anchors.horizontalCenter: parent.horizontalCenter
                        y: 28
                        width: 14
                        height: 3
                        radius: Theme.radius(1)
                        color: Theme.c.accent
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: {
                            LauncherState.hide();
                            Quickshell.execDetached(Config.tunaVoice);
                        }
                    }
                }
            }

            // Filtros.
            Row {
                spacing: 8

                Repeater {
                    model: win.modes

                    delegate: Rectangle {
                        required property var modelData
                        readonly property bool active: LauncherState.mode === modelData.id

                        width: label.implicitWidth + 28
                        height: 34
                        radius: Theme.radius(17)
                        color: active ? (Theme.hard ? Theme.c.text : Theme.c.accentContainer) : (Theme.hard ? Theme.c.surfaceHigh : "transparent")
                        border.width: active || Theme.hard ? 0 : 1
                        border.color: Theme.c.outline

                        Text {
                            id: label
                            anchors.centerIn: parent
                            text: parent.modelData.label
                            color: parent.active ? (Theme.hard ? Theme.c.onAccent : Theme.c.onAccentContainer) : Theme.c.textDim
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 20 : 14
                            font.weight: parent.active ? Font.DemiBold : Font.Normal
                        }

                        MouseArea {
                            anchors.fill: parent
                            cursorShape: Qt.PointingHandCursor
                            onClicked: {
                                LauncherState.mode = parent.modelData.id;
                                input.forceActiveFocus();
                            }
                        }
                    }
                }
            }

            // Resultados.
            ListView {
                id: list

                width: parent.width
                // Con una instalación en curso, la lista deja lugar para el
                // aviso (y para la contraseña, si la está pidiendo).
                height: Math.min(contentHeight, job.asking ? 150 : job.active ? 280 : 440)
                clip: true
                interactive: contentHeight > height
                model: win.results
                spacing: 4
                highlightMoveDuration: Theme.animMs
                onCurrentIndexChanged: if (currentIndex >= 0)
                    positionViewAtIndex(currentIndex, ListView.Contain)

                // Dónde estaba el mouse la última vez que se movió (en la
                // lista, no en su contenido: no cambia si las filas se mueven).
                property point pointer: Qt.point(-1, -1)

                // Clic en una fila.
                signal activated(int i)
                onActivated: i => win.run(i)

                section.property: "section"
                section.delegate: Text {
                    required property string section
                    width: list.width
                    height: 30
                    verticalAlignment: Text.AlignBottom
                    bottomPadding: 6
                    leftPadding: 12
                    text: section
                    color: Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 13
                }

                delegate: Rectangle {
                    id: row

                    required property var modelData
                    required property int index
                    readonly property bool current: ListView.isCurrentItem
                    // Un paquete: a la derecha va su botón (Instalar, En curso…, Instalado).
                    readonly property bool isPkg: row.modelData.pkg !== undefined

                    width: list.width
                    height: Theme.hard ? 54 : 60
                    radius: Theme.radius(30)
                    // La elegida va con el color de acento en los dos estilos:
                    // accentContainer casi no se distingue de surface en
                    // varias paletas (en cactus-dia, 1.1:1).
                    color: current ? Theme.c.accent : "transparent"

                    Row {
                        anchors.verticalCenter: parent.verticalCenter
                        x: 12
                        spacing: 14

                        Text {
                            visible: Theme.hard
                            anchors.verticalCenter: parent.verticalCenter
                            width: 14
                            text: row.current ? "▶" : ""
                            color: Theme.c.onAccent
                            font.pixelSize: 16
                        }

                        Rectangle {
                            width: 44
                            height: 44
                            radius: Theme.radius(16)
                            color: row.modelData.icon !== "" ? Theme.c.surfaceHighest : row.current ? Theme.c.onAccent : (row.modelData.section === "Tuna" ? Theme.c.accent : Theme.c.accent2)

                            Image {
                                id: appIcon
                                // Con check=true, iconPath devuelve "" si el tema no tiene el ícono
                                // (en vez del cuadrado magenta y negro de "ícono faltante").
                                readonly property string path: row.modelData.icon !== "" ? Quickshell.iconPath(row.modelData.icon, true) : ""
                                readonly property bool ok: path !== "" && status !== Image.Error
                                visible: ok
                                anchors.centerIn: parent
                                width: 30
                                height: 30
                                sourceSize: Qt.size(64, 64)
                                smooth: !Theme.pixel
                                source: path
                            }

                            // App sin ícono: la inicial de su nombre.
                            Text {
                                visible: row.modelData.icon !== "" && !appIcon.ok
                                anchors.centerIn: parent
                                text: (row.modelData.title ?? "?").trim().charAt(0).toUpperCase()
                                color: Theme.c.accent
                                font.family: Theme.fontBody
                                font.pixelSize: 22
                                font.weight: Font.Bold
                            }

                            Icon {
                                visible: row.modelData.icon === ""
                                anchors.centerIn: parent
                                name: row.modelData.symbol
                                size: 24
                                filled: row.current
                                color: row.current ? Theme.c.accent : Theme.c.onAccent
                            }
                        }

                        Column {
                            anchors.verticalCenter: parent.verticalCenter

                            Text {
                                text: row.modelData.title
                                color: row.current ? Theme.c.onAccent : Theme.c.text
                                font.family: Theme.fontBody
                                font.pixelSize: Theme.pixel ? 24 : 16
                                font.weight: Font.DemiBold
                            }

                            Text {
                                visible: text !== ""
                                // Deja lugar para la etiqueta y el botón de la derecha.
                                width: list.width - 150 - (hint.visible ? hint.implicitWidth + 24 : 0) - (action.visible ? action.width + 12 : 0)
                                elide: Text.ElideRight
                                text: row.modelData.subtitle
                                color: row.current ? Theme.c.onAccent : Theme.c.textDim
                                font.family: Theme.fontBody
                                font.pixelSize: Theme.pixel ? 18 : 13
                            }
                        }
                    }

                    Text {
                        id: hint
                        visible: row.current || (row.modelData.badge ?? "") !== ""
                        anchors.verticalCenter: parent.verticalCenter
                        anchors.right: row.isPkg ? action.left : parent.right
                        anchors.rightMargin: row.isPkg ? 12 : 18
                        text: [row.modelData.badge ?? "", row.current && row.modelData.run && !row.isPkg ? "Enter" : ""].filter(s => s !== "").join("    ")
                        color: row.current ? Theme.c.onAccent : Theme.c.textDim
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 18 : 13
                    }

                    MouseArea {
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        // Solo si el mouse se mueve: al escribir, las filas nuevas
                        // aparecen debajo del mouse quieto y no tienen que robarle
                        // la marca a la primera. Qt 6.12 avisa un movimiento
                        // cuando una fila aparece debajo del mouse quieto: por
                        // eso se compara con dónde estaba.
                        onPositionChanged: mouse => {
                            const view = row.ListView.view;
                            const p = mapToItem(view, mouse.x, mouse.y);
                            const moved = Math.abs(p.x - view.pointer.x) > 0.5 || Math.abs(p.y - view.pointer.y) > 0.5;
                            view.pointer = p;
                            if (moved && view.currentIndex !== row.index)
                                view.currentIndex = row.index;
                        }
                        onClicked: row.ListView.view.activated(row.index)
                    }

                    // Instalar, En curso…, Instalado o X11 (no se instala).
                    Rectangle {
                        id: action

                        readonly property string kind: !row.isPkg ? "" : row.modelData.x11 ? "x11" : (row.modelData.installed || (Packages.phase === "done" && Packages.job === row.modelData.pkg)) ? "installed" : (Packages.busy && Packages.job === row.modelData.pkg) ? "busy" : "install"
                        readonly property bool canInstall: kind === "install" && !Packages.busy

                        visible: row.isPkg
                        anchors.verticalCenter: parent.verticalCenter
                        anchors.right: parent.right
                        anchors.rightMargin: 12
                        width: actionLabel.implicitWidth + 28
                        height: Theme.hard ? 32 : 34
                        radius: Theme.radius(17)
                        color: kind === "install" ? (row.current ? Theme.c.onAccent : Theme.c.accent) : kind === "installed" ? (row.current ? Theme.c.onAccent : Theme.c.surfaceHighest) : "transparent"
                        opacity: kind === "install" && Packages.busy ? 0.45 : 1
                        border.width: Theme.hard && kind === "install" ? 2 : 0
                        border.color: Theme.c.outline

                        Text {
                            id: actionLabel
                            anchors.centerIn: parent
                            text: ({
                                    install: I18n.tr("Instalar"),
                                    installed: I18n.tr("Instalado"),
                                    busy: I18n.tr("En curso…"),
                                    x11: "X11"
                                })[action.kind] ?? ""
                            color: action.kind === "install" ? (row.current ? Theme.c.accent : Theme.c.onAccent) : action.kind === "installed" ? (row.current ? Theme.c.accent : Theme.c.text) : (row.current ? Theme.c.onAccent : Theme.c.accent)
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 18 : 13
                            font.weight: Font.DemiBold
                        }

                        MouseArea {
                            anchors.fill: parent
                            enabled: action.canInstall
                            cursorShape: Qt.PointingHandCursor
                            onClicked: Packages.install(row.modelData.pkg)
                        }
                    }
                }
            }

            Text {
                visible: LauncherState.mode === "packages" && (Packages.loading || Packages.error !== "")
                width: parent.width
                leftPadding: 12
                wrapMode: Text.Wrap
                text: Packages.loading ? I18n.tr("Buscando paquetes…") : Packages.error
                color: Packages.loading ? Theme.c.textDim : Theme.c.accent2
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 14
            }

            Text {
                visible: win.results.length === 0 && !(LauncherState.mode === "packages" && Packages.loading)
                width: parent.width
                leftPadding: 12
                text: LauncherState.query.trim().length < (LauncherState.mode === "packages" ? 2 : 1) ? I18n.tr("Escribí para buscar.") : I18n.tr("No encontré nada. Probá en Todo para preguntarle a Tuna.")
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 14
            }

            InstallJob {
                id: job
                width: parent.width
            }

            TunaReply {
                width: parent.width
            }

            Text {
                width: parent.width
                horizontalAlignment: Text.AlignRight
                text: job.asking ? I18n.tr("Enter autoriza    Esc cancela") : LauncherState.mode === "packages" ? (Packages.busy ? I18n.tr("Instalando con pkexec · la contraseña la pide polkit") : I18n.tr("↑↓ moverse    Enter instala    Tab filtros    Esc cerrar")) : I18n.tr("↑↓ moverse    Enter abrir    Tab filtros    Esc cerrar")
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 16 : 12
            }
        }
    }
}
