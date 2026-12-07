import QtQuick
import Quickshell
import qs.theme
import qs.config
import qs.common
import qs.bar

// Ajustes → Barra: el diseño general (barra completa o notch único, estilo,
// notch, alto), una vista previa en vivo, dónde va cada módulo y el diseño
// de cada uno. Los módulos se arrastran: a otra posición de una píldora, a
// otra píldora, a una zona (queda en una píldora nueva) o a "Agregar" (se
// saca); también desde "Agregar" a la barra. Con un clic se eligen y los
// botones los mueven. Diseño del panel de cactus (ilyamiro/serpantinum de
// idea, sin su código).
Page {
    id: root

    title: I18n.tr("Barra")
    subtitle: I18n.tr("Diseño general, ubicación de cada módulo y su estilo")

    header: Text {
        text: I18n.tr("Los cambios se aplican al instante")
        color: Theme.c.textDim
        font.family: Theme.fontBody
        font.pixelSize: Theme.pixel ? 18 : 12
    }

    // El módulo que se tocó en el diseño; current es ese mismo mientras siga
    // en la barra (si se quita, no queda ninguno elegido).
    property string selected: ""
    readonly property string current: BarCatalog.available.some(m => m.id === root.selected) ? "" : root.selected
    // La pestaña de "Diseño de cada módulo".
    property string styleTab: "workspaces"

    // Arrastrar y soltar: el módulo que se arrastra y dónde caería
    // ({zone, group, index}; group -1 es una píldora nueva; remove: true lo saca).
    property string dragId: ""
    property var target: null
    readonly property bool dragging: root.dragId !== ""
    readonly property string dragKey: "cactus-bar-module"

    // Mientras se arrastra, la página no se desplaza.
    interactive: !root.dragging

    // Al apretar: la copia queda centrada donde se apretó, lista para
    // arrastrar (así sigue al mouse aunque se agarre una fila ancha).
    function prepareDrag(id, from, x, y) {
        root.pendingId = id;
        const p = from.mapToItem(root.contentItem, x, y);
        ghost.x = p.x - ghost.width / 2;
        ghost.y = p.y - ghost.height / 2;
        root.target = null;
    }
    property string pendingId: ""

    function endDrag() {
        const id = root.dragId;
        const t = root.target;
        root.dragId = "";
        root.target = null;
        if (!id || !t)
            return;
        if (t.remove) {
            BarCatalog.remove(id);
            if (root.selected === id)
                root.selected = "";
            return;
        }
        BarCatalog.place(id, t.zone, t.group, t.index);
        root.selected = id;
    }

    // Lo que se arrastra: una copia del módulo que sigue al mouse.
    Rectangle {
        id: ghost

        parent: root.contentItem
        z: 1000
        visible: root.dragging
        width: ghostRow.implicitWidth + 20
        height: Theme.hard ? 34 : 32
        radius: Theme.radius(16)
        color: Theme.c.accent
        border.width: Theme.hard ? 2 : 0
        border.color: Theme.c.outline
        opacity: 0.92
        scale: Theme.hard ? 1 : 1.06

        Drag.active: root.dragging
        Drag.keys: [root.dragKey]
        Drag.hotSpot.x: width / 2
        Drag.hotSpot.y: height / 2

        Row {
            id: ghostRow
            anchors.centerIn: parent
            spacing: 6

            Icon {
                anchors.verticalCenter: parent.verticalCenter
                name: BarCatalog.module(root.pendingId)?.icon ?? ""
                size: 18
                filled: true
                color: Theme.c.onAccent
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: BarCatalog.module(root.pendingId)?.label ?? ""
                color: Theme.c.onAccent
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 13
                font.weight: Font.DemiBold
            }
        }
    }

    // Lo que hace arrastrable a un módulo: en el diseño o en "Agregar". Un
    // clic sin arrastrar llama a tapped.
    component DragArea: MouseArea {
        id: area

        property string moduleId
        signal tapped

        property bool moved: false

        anchors.fill: parent
        hoverEnabled: true
        cursorShape: root.dragging ? Qt.ClosedHandCursor : Qt.OpenHandCursor
        preventStealing: true
        drag.target: ghost
        drag.threshold: 6
        // Sin esto, la copia arranca corrida la distancia del umbral.
        drag.smoothed: false
        drag.onActiveChanged: {
            if (drag.active) {
                area.moved = true;
                root.dragId = root.pendingId;
            } else if (area.moved) {
                root.endDrag();
            }
        }
        onPressed: mouse => {
            area.moved = false;
            root.prepareDrag(area.moduleId, area, mouse.x, mouse.y);
        }
        onReleased: if (!area.moved)
            area.tapped()
        onCanceled: {
            root.dragId = "";
            root.target = null;
        }
    }

    readonly property var selectedInfo: BarCatalog.module(root.current)
    readonly property var can: BarCatalog.can(root.current)
    readonly property var zoneNames: ({
            left: I18n.tr("Izquierda"),
            center: BarCatalog.mode === "island" ? I18n.tr("Centro (todo va al notch)") : (BarCatalog.notch ? I18n.tr("Centro · notch") : I18n.tr("Centro")),
            right: I18n.tr("Derecha")
        })

    // Un módulo en el diseño: ícono y nombre; el elegido, con color de acento.
    component Chip: Rectangle {
        id: chip

        property string moduleId
        readonly property var info: BarCatalog.module(moduleId)
        // root puede no estar mientras se borra el chip (Qt 6.12).
        readonly property bool active: !!root && root.current === moduleId

        width: chipRow.implicitWidth + 20
        height: Theme.hard ? 32 : 30
        radius: Theme.radius(chipArea.containsMouse && !active ? 15 : 8)
        color: active ? Theme.c.accentContainer : (chipArea.containsMouse ? Theme.c.surfaceHighest : Theme.c.surfaceHigh)
        border.width: Theme.hard ? 2 : 1
        border.color: active ? Theme.c.accentContainer : Theme.c.outline

        Behavior on color {
            ColorAnimation {
                duration: Theme.animMs / 2
            }
        }

        Row {
            id: chipRow
            anchors.centerIn: parent
            spacing: 6

            Icon {
                anchors.verticalCenter: parent.verticalCenter
                name: chip.info?.icon ?? ""
                size: 16
                filled: chip.active
                color: chip.active ? Theme.c.onAccentContainer : Theme.c.accent
            }

            Text {
                anchors.verticalCenter: parent.verticalCenter
                text: chip.info?.label ?? chip.moduleId
                color: chip.active ? Theme.c.onAccentContainer : Theme.c.text
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 20 : 13
                font.weight: chip.active ? Font.DemiBold : Font.Normal
            }
        }

        // Soltar sobre un módulo: antes o después de él, según la mitad.
        property string zone
        property int groupIndex: -1
        property int chipIndex: -1
        readonly property bool dropHere: root.target !== null && !root.target.remove && root.target.zone === chip.zone && root.target.group === chip.groupIndex && (root.target.index === chip.chipIndex || root.target.index === chip.chipIndex + 1)
        opacity: root.dragId === chip.moduleId ? 0.35 : 1

        DropArea {
            anchors.fill: parent
            keys: [root.dragKey]
            onEntered: drag => update(drag)
            onPositionChanged: drag => update(drag)
            function update(drag) {
                root.target = {
                    zone: chip.zone,
                    group: chip.groupIndex,
                    index: chip.chipIndex + (drag.x > chip.width / 2 ? 1 : 0)
                };
            }
        }

        // Dónde entraría el módulo que se arrastra.
        Rectangle {
            visible: chip.dropHere
            x: root.target && root.target.index === chip.chipIndex ? -5 : parent.width + 2
            y: 2
            width: 3
            height: parent.height - 4
            radius: 1
            color: Theme.c.accent2
        }

        DragArea {
            id: chipArea
            moduleId: chip.moduleId
            onTapped: root.selected = root.current === chip.moduleId ? "" : chip.moduleId
        }
    }

    Card {
        width: parent.width
        title: I18n.tr("Diseño general")

        CardRow {
            title: I18n.tr("Diseño")
            description: I18n.tr("Píldoras a los lados con notch central, o todo dentro de un notch")

            Segmented {
                options: [
                    {
                        id: "split",
                        label: I18n.tr("Barra completa")
                    },
                    {
                        id: "island",
                        label: I18n.tr("Notch único")
                    }
                ]
                current: BarCatalog.mode
                onPicked: id => BarCatalog.setMode(id)
            }
        }

        CardRow {
            title: I18n.tr("Estilo")
            description: I18n.tr("Cada grupo en su píldora o una franja de fondo")

            Segmented {
                options: [
                    {
                        id: "pills",
                        label: I18n.tr("Modular")
                    },
                    {
                        id: "solid",
                        label: I18n.tr("Sólida")
                    }
                ]
                current: BarCatalog.style
                onPicked: id => Config.setBar("style", id)
            }
        }

        CardRow {
            title: I18n.tr("Notch central")
            description: BarCatalog.mode === "island" ? I18n.tr("En notch único, todo va en el notch") : (BarCatalog.position === "bottom" ? I18n.tr("Solo con la barra arriba") : I18n.tr("Los paneles se despliegan desde el notch"))

            Switch {
                checked: BarCatalog.notch
                opacity: BarCatalog.mode === "split" && BarCatalog.position === "top" ? 1 : 0.4
                onToggled: on => {
                    if (BarCatalog.mode === "split" && BarCatalog.position === "top")
                        Config.setBar("notch", on);
                }
            }
        }

        CardRow {
            title: I18n.tr("Expandir al pasar el mouse")
            description: I18n.tr("Muestra la fecha completa")

            Switch {
                checked: BarCatalog.expand
                onToggled: on => Config.setBar("expand", on)
            }
        }

        CardRow {
            title: I18n.tr("Alto de la barra")

            Row {
                spacing: 10

                component Step: Rectangle {
                    property string icon
                    signal tapped
                    anchors.verticalCenter: parent ? parent.verticalCenter : undefined
                    width: 30
                    height: 30
                    radius: Theme.radius(15)
                    color: stepArea.containsMouse ? Theme.c.surfaceHighest : "transparent"

                    Icon {
                        anchors.centerIn: parent
                        name: parent.icon
                        size: 18
                        color: Theme.c.text
                    }

                    MouseArea {
                        id: stepArea
                        anchors.fill: parent
                        hoverEnabled: true
                        cursorShape: Qt.PointingHandCursor
                        onClicked: parent.tapped()
                    }
                }

                Step {
                    icon: "remove"
                    onTapped: Config.setBar("height", Math.max(BarCatalog.minHeight, BarCatalog.height - 2))
                }

                Slider {
                    anchors.verticalCenter: parent.verticalCenter
                    width: 180
                    value: (BarCatalog.height - BarCatalog.minHeight) / (BarCatalog.maxHeight - BarCatalog.minHeight)
                    // De a 2 px; la barra cambia en vivo y se guarda al soltar.
                    onMoved: v => {
                        BarCatalog.draftHeight = BarCatalog.minHeight + Math.round(v * (BarCatalog.maxHeight - BarCatalog.minHeight) / 2) * 2;
                        saveHeight.restart();
                    }
                }

                Step {
                    icon: "add"
                    onTapped: Config.setBar("height", Math.min(BarCatalog.maxHeight, BarCatalog.height + 2))
                }

                Text {
                    anchors.verticalCenter: parent.verticalCenter
                    width: 48
                    horizontalAlignment: Text.AlignRight
                    text: BarCatalog.height + " px"
                    color: Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 12
                }

                Timer {
                    id: saveHeight
                    interval: 400
                    onTriggered: {
                        Config.setBar("height", BarCatalog.draftHeight);
                        BarCatalog.draftHeight = 0;
                    }
                }
            }
        }

        CardRow {
            title: I18n.tr("Posición")
            description: I18n.tr("Arriba o abajo de la pantalla")

            Segmented {
                options: [
                    {
                        id: "top",
                        label: I18n.tr("Arriba")
                    },
                    {
                        id: "bottom",
                        label: I18n.tr("Abajo")
                    }
                ]
                current: BarCatalog.position
                onPicked: id => Config.setBar("position", id)
            }
        }

        CardRow {
            title: I18n.tr("Ocultar sola")
            description: I18n.tr("Aparece al llevar el mouse al borde; las ventanas usan todo el alto")

            Switch {
                checked: BarCatalog.autohide
                onToggled: on => Config.setBar("autohide", on)
            }
        }
    }

    // La barra de verdad, en chiquito.
    Card {
        width: parent.width
        title: I18n.tr("Vista previa")

        Rectangle {
            id: previewBox
            width: parent.width
            height: Math.round(BarCatalog.height * preview.scale) + 40
            radius: Theme.radius(16)
            color: Theme.c.bg
            border.width: Theme.hard ? 2 : 0
            border.color: Theme.c.outline
            clip: true

            BarContent {
                id: preview
                width: 1600
                height: BarCatalog.height
                scale: previewBox.width / width
                transformOrigin: Item.TopLeft
                screen: Quickshell.screens[0] ?? null
                reportsCenter: false
                enabled: false
            }
        }
    }

    Card {
        width: parent.width
        title: I18n.tr("Ubicación de los módulos")
        subtitle: I18n.tr("Tocá o arrastrá un módulo · los que están juntos comparten píldora")

        // La barra en chiquito: tres zonas lado a lado.
        Row {
            id: zones
            width: parent.width
            spacing: 12

            Repeater {
                model: ["left", "center", "right"]

                Rectangle {
                    id: zoneBox

                    required property string modelData

                    width: (zones.width - zones.spacing * 2) / 3
                    height: Math.max(zoneColumn.implicitHeight + 24, 132)
                    radius: Theme.radius(18)
                    color: Theme.hard ? Theme.c.surface : Theme.c.surface
                    border.width: Theme.hard ? Theme.border : (zoneDrop.newPillHere ? 2 : 1)
                    border.color: zoneDrop.newPillHere ? Theme.c.accent2 : (Theme.hard ? Theme.c.outline : Theme.c.surfaceHighest)

                    readonly property var groups: BarCatalog.layout[zoneBox.modelData] ?? []

                    // Soltar en la zona, fuera de las píldoras: una píldora nueva
                    // donde se soltó (entre las que hay).
                    DropArea {
                        id: zoneDrop

                        readonly property bool newPillHere: root.target !== null && !root.target.remove && root.target.zone === zoneBox.modelData && root.target.group === -1

                        anchors.fill: parent
                        keys: [root.dragKey]
                        onEntered: drag => update(drag)
                        onPositionChanged: drag => update(drag)
                        function update(drag) {
                            let index = zoneBox.groups.length;
                            for (let i = 0; i < groupRepeater.count; i++) {
                                const g = groupRepeater.itemAt(i);
                                if (g && drag.y < zoneColumn.y + g.y + g.height / 2) {
                                    index = i;
                                    break;
                                }
                            }
                            root.target = {
                                zone: zoneBox.modelData,
                                group: -1,
                                index: index
                            };
                        }
                    }

                    // La línea donde quedaría la píldora nueva.
                    Rectangle {
                        visible: zoneDrop.newPillHere
                        x: 12
                        width: parent.width - 24
                        height: 3
                        radius: 1
                        color: Theme.c.accent2
                        y: {
                            const t = root.target;
                            if (!t || groupRepeater.count === 0)
                                return zoneColumn.y + 30;
                            const i = Math.min(t.index, groupRepeater.count);
                            const g = groupRepeater.itemAt(i < groupRepeater.count ? i : groupRepeater.count - 1);
                            if (!g)
                                return zoneColumn.y + 30;
                            return zoneColumn.y + (i < groupRepeater.count ? g.y - 6 : g.y + g.height + 4);
                        }
                    }

                    Column {
                        id: zoneColumn
                        x: 12
                        y: 12
                        width: parent.width - 24
                        spacing: 10

                        Text {
                            text: root.zoneNames[zoneBox.modelData]
                            color: Theme.c.textDim
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 18 : 12
                            font.weight: Font.Medium
                        }

                        Repeater {
                            id: groupRepeater
                            model: zoneBox.groups

                            // Una píldora: sus módulos, uno al lado del otro (o abajo si no entran).
                            Rectangle {
                                id: group

                                required property var modelData
                                required property int index
                                readonly property bool dropHere: root.target !== null && !root.target.remove && root.target.zone === zoneBox.modelData && root.target.group === group.index

                                width: zoneColumn.width
                                height: groupFlow.implicitHeight + 12
                                radius: Theme.radius(22)
                                color: group.dropHere ? Qt.rgba(Theme.c.accent2.r, Theme.c.accent2.g, Theme.c.accent2.b, 0.12) : "transparent"
                                border.width: Theme.hard ? 2 : (group.dropHere ? 2 : 1)
                                border.color: group.dropHere ? Theme.c.accent2 : (group.modelData.includes(root.current) ? Theme.c.accent : Theme.c.outline)

                                // Soltar en la píldora (no sobre un módulo): al final.
                                DropArea {
                                    anchors.fill: parent
                                    keys: [root.dragKey]
                                    onEntered: root.target = {
                                        zone: zoneBox.modelData,
                                        group: group.index,
                                        index: group.modelData.length
                                    }
                                }

                                Flow {
                                    id: groupFlow
                                    x: 6
                                    y: 6
                                    width: parent.width - 12
                                    spacing: 6

                                    Repeater {
                                        model: group.modelData

                                        Chip {
                                            required property string modelData
                                            required property int index
                                            moduleId: modelData
                                            zone: zoneBox.modelData
                                            groupIndex: group.index
                                            chipIndex: index
                                        }
                                    }
                                }
                            }
                        }

                        Text {
                            visible: (BarCatalog.layout[zoneBox.modelData] ?? []).length === 0
                            width: parent.width
                            text: I18n.tr("Vacía")
                            color: Theme.c.textDim
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 18 : 12
                        }
                    }
                }
            }
        }

        // Lo que se puede hacer con el módulo elegido.
        Flow {
            width: parent.width
            spacing: 8

            Text {
                height: 36
                verticalAlignment: Text.AlignVCenter
                rightPadding: 4
                text: root.current === "" ? I18n.tr("Elegí un módulo") : I18n.tr("Seleccionado: %1").arg(root.selectedInfo?.label ?? "")
                color: Theme.c.textDim
                font.family: Theme.fontBody
                font.pixelSize: Theme.pixel ? 19 : 13
            }

            component Tool: Rectangle {
                id: tool
                property string text
                property bool active: true
                property bool danger: false
                signal clicked
                width: toolLabel.implicitWidth + 28
                height: 36
                radius: Theme.radius(18)
                color: danger ? Theme.c.accent2 : Theme.c.accentContainer
                opacity: active ? 1 : 0.38

                Text {
                    id: toolLabel
                    anchors.centerIn: parent
                    text: tool.text
                    color: tool.danger ? Theme.c.onAccent : Theme.c.onAccentContainer
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 19 : 13
                    font.weight: Font.Medium
                }

                MouseArea {
                    anchors.fill: parent
                    enabled: tool.active
                    cursorShape: Qt.PointingHandCursor
                    onClicked: tool.clicked()
                }
            }

            Tool {
                visible: root.current !== ""
                text: I18n.tr("◀ Izquierda")
                active: root.can.zoneLeft
                onClicked: BarCatalog.moveZone(root.current, -1)
            }

            Tool {
                visible: root.current !== ""
                text: I18n.tr("Derecha ▶")
                active: root.can.zoneRight
                onClicked: BarCatalog.moveZone(root.current, 1)
            }

            Tool {
                visible: root.current !== ""
                text: I18n.tr("▲ Antes")
                active: root.can.before
                onClicked: BarCatalog.step(root.current, -1)
            }

            Tool {
                visible: root.current !== ""
                text: I18n.tr("▼ Después")
                active: root.can.after
                onClicked: BarCatalog.step(root.current, 1)
            }

            Tool {
                visible: root.current !== ""
                text: root.can.split ? I18n.tr("Separar de la píldora") : I18n.tr("Unir con el anterior")
                active: root.can.split || root.can.join
                onClicked: root.can.split ? BarCatalog.split(root.current) : BarCatalog.joinPrevious(root.current)
            }

            Tool {
                visible: root.current !== ""
                text: I18n.tr("Quitar")
                danger: true
                onClicked: {
                    BarCatalog.remove(root.current);
                    root.selected = "";
                }
            }

            Tool {
                visible: root.current === ""
                text: I18n.tr("Volver al diseño de cactus")
                onClicked: BarCatalog.resetLayout()
            }
        }

        // Los que no están: se agregan con un clic (a la derecha) o
        // arrastrándolos; soltar uno de la barra acá lo saca.
        Rectangle {
            id: addBox
            width: parent.width
            height: addFlow.implicitHeight + 20
            radius: Theme.radius(16)
            color: root.target?.remove === true ? Qt.rgba(Theme.c.accent2.r, Theme.c.accent2.g, Theme.c.accent2.b, 0.12) : "transparent"
            border.width: root.target?.remove === true ? 2 : 1
            border.color: root.target?.remove === true ? Theme.c.accent2 : Theme.c.outline

            DropArea {
                anchors.fill: parent
                keys: [root.dragKey]
                onEntered: root.target = BarCatalog.available.some(m => m.id === root.dragId) ? null : {
                    remove: true
                }
            }

            Flow {
                id: addFlow
                x: 10
                y: 10
                width: parent.width - 20
                spacing: 6

                Text {
                    height: 30
                    verticalAlignment: Text.AlignVCenter
                    rightPadding: 6
                    text: root.dragging && !BarCatalog.available.some(m => m.id === root.dragId) ? I18n.tr("Soltalo acá para sacarlo") : (BarCatalog.available.length === 0 ? I18n.tr("Ya están todos en la barra") : I18n.tr("Agregar:"))
                    color: Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 19 : 13
                }

                Repeater {
                    model: BarCatalog.available

                    Rectangle {
                        id: extra
                        required property var modelData
                        readonly property bool extraChip: true
                        width: extraRow.implicitWidth + 20
                        height: Theme.hard ? 32 : 30
                        radius: Theme.radius(15)
                        color: extraArea.containsMouse ? Theme.c.surfaceHighest : "transparent"
                        border.width: Theme.hard ? 2 : 1
                        border.color: Theme.c.outline
                        opacity: root.dragId === modelData.id ? 0.35 : 1

                        Row {
                            id: extraRow
                            anchors.centerIn: parent
                            spacing: 6

                            Icon {
                                anchors.verticalCenter: parent.verticalCenter
                                name: "add"
                                size: 16
                                color: Theme.c.accent
                            }

                            Text {
                                anchors.verticalCenter: parent.verticalCenter
                                text: extra.modelData.label
                                color: Theme.c.text
                                font.family: Theme.fontBody
                                font.pixelSize: Theme.pixel ? 19 : 13
                            }
                        }

                        DragArea {
                            id: extraArea
                            moduleId: extra.modelData.id
                            onTapped: {
                                BarCatalog.add(extra.modelData.id, "right");
                                root.selected = extra.modelData.id;
                            }
                        }
                    }
                }
            }
        }
    }

    // Los módulos de la barra que tienen diseños u opciones.
    readonly property var styleModules: BarCatalog.modules.filter(m => ((m.styles ?? []).length > 0 || (m.options ?? []).length > 0) && !BarCatalog.available.some(a => a.id === m.id))
    readonly property var tabInfo: root.styleModules.find(m => m.id === root.styleTab) ?? root.styleModules[0] ?? null

    // Al elegir un módulo arriba, su pestaña abajo.
    onCurrentChanged: if (root.styleModules.some(m => m.id === root.current))
        root.styleTab = root.current

    Card {
        width: parent.width
        title: I18n.tr("Diseño de cada módulo")

        Flow {
            width: parent.width
            spacing: 6

            Repeater {
                model: root.styleModules

                Rectangle {
                    id: tab
                    required property var modelData
                    readonly property bool active: root.tabInfo?.id === modelData.id
                    width: tabLabel.implicitWidth + 24
                    height: Theme.hard ? 32 : 30
                    radius: Theme.radius(8)
                    color: active ? Theme.c.accentContainer : "transparent"
                    border.width: Theme.hard ? 2 : 1
                    border.color: active ? Theme.c.accentContainer : Theme.c.outline

                    Text {
                        id: tabLabel
                        anchors.centerIn: parent
                        text: tab.modelData.label
                        color: tab.active ? Theme.c.onAccentContainer : Theme.c.text
                        font.family: Theme.fontBody
                        font.pixelSize: Theme.pixel ? 19 : 13
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: root.styleTab = tab.modelData.id
                    }
                }
            }
        }

        // Una tarjeta por diseño, con el módulo de verdad en ese diseño.
        Row {
            id: designs
            visible: (root.tabInfo?.styles ?? []).length > 0
            width: parent.width
            spacing: 10

            Repeater {
                model: root.tabInfo?.styles ?? []

                Rectangle {
                    id: design
                    required property var modelData
                    readonly property bool active: BarCatalog.moduleStyle(root.tabInfo.id) === modelData.id
                    width: (designs.width - designs.spacing * 2) / 3
                    height: 112
                    radius: Theme.radius(16)
                    color: Theme.hard ? Theme.c.surface : Theme.c.surface
                    border.width: active ? 2 : (Theme.hard ? 2 : 0)
                    border.color: active ? Theme.c.accent : Theme.c.outline

                    // La muestra: el módulo en una píldora.
                    Rectangle {
                        id: sample
                        x: 12
                        y: 12
                        width: Math.min(parent.width - 24, (sampleLoader.item?.implicitWidth ?? 40) + 24)
                        height: 32
                        radius: Theme.radius(16)
                        color: Theme.c.surfaceHigh
                        clip: true

                        Loader {
                            id: sampleLoader
                            anchors.verticalCenter: parent.verticalCenter
                            x: 12
                            Component.onCompleted: setSource(Qt.resolvedUrl("../bar/" + root.tabInfo.file), {
                                moduleId: root.tabInfo.id,
                                styleOverride: design.modelData.id,
                                screen: Quickshell.screens[0] ?? null
                            })
                        }
                    }

                    Column {
                        x: 12
                        anchors.bottom: parent.bottom
                        anchors.bottomMargin: 12
                        width: parent.width - 24
                        spacing: 2

                        Text {
                            text: design.modelData.label
                            color: Theme.c.text
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 20 : 14
                            font.weight: Font.Medium
                        }

                        Text {
                            width: parent.width
                            elide: Text.ElideRight
                            text: design.modelData.description
                            color: Theme.c.textDim
                            font.family: Theme.fontBody
                            font.pixelSize: Theme.pixel ? 17 : 12
                        }
                    }

                    MouseArea {
                        anchors.fill: parent
                        cursorShape: Qt.PointingHandCursor
                        onClicked: BarCatalog.setModuleStyle(root.tabInfo.id, design.modelData.id)
                    }
                }
            }
        }

        // Las opciones del módulo: interruptores…
        Repeater {
            model: (root.tabInfo?.options ?? []).filter(o => !o.choices)

            CardRow {
                id: optionRow
                required property var modelData
                title: modelData.label
                description: modelData.description

                Switch {
                    checked: BarCatalog.option(root.tabInfo.id, optionRow.modelData.key) === true
                    onToggled: on => BarCatalog.setOption(root.tabInfo.id, optionRow.modelData.key, on)
                }
            }
        }

        // …y opciones de elegir una (como la animación de los workspaces).
        Repeater {
            model: (root.tabInfo?.options ?? []).filter(o => !!o.choices)

            Column {
                id: choiceRow
                required property var modelData
                width: parent.width
                spacing: 8
                topPadding: 4
                bottomPadding: 6

                Text {
                    width: parent.width
                    text: choiceRow.modelData.label
                    color: Theme.c.text
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 21 : 14
                    wrapMode: Text.Wrap
                }

                Text {
                    visible: (choiceRow.modelData.description ?? "") !== ""
                    width: parent.width
                    text: choiceRow.modelData.description ?? ""
                    color: Theme.c.textDim
                    font.family: Theme.fontBody
                    font.pixelSize: Theme.pixel ? 18 : 12
                    wrapMode: Text.Wrap
                }

                Segmented {
                    options: choiceRow.modelData.choices
                    current: BarCatalog.option(root.tabInfo.id, choiceRow.modelData.key)
                    onPicked: id => {
                        BarCatalog.setOption(root.tabInfo.id, choiceRow.modelData.key, id);
                        BarCatalog.effectDemo++;
                    }
                }
            }
        }
    }
}
