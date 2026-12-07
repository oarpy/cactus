import QtQuick
import qs.theme
import qs.common

// Lo que tiene todo módulo de la barra. shown en false lo saca de la vista
// (por ejemplo, la batería en una compu de escritorio); si ningún módulo
// de una píldora se ve, la píldora tampoco. Dentro del notch (host es el
// NotchBar) usa los colores del notch.
Item {
    id: root

    property string moduleId
    property var barWindow
    property var screen
    // El NotchBar donde está, o null si está en una píldora.
    property var host: null
    property bool shown: true
    // Para mostrar un diseño que no es el elegido (las muestras de Ajustes).
    property string styleOverride: ""

    readonly property bool inNotch: root.host !== null
    // El mouse está sobre el notch (y está activado "Expandir al pasar el mouse").
    readonly property bool expanded: root.host ? root.host.expanded : false
    readonly property color fg: root.inNotch ? Theme.notchFg : Theme.c.text
    readonly property color fgDim: root.inNotch ? Theme.notchFgDim : Theme.c.textDim
    readonly property int fontSize: Theme.pixel ? 18 : 13

    // Despliega (o pliega) un panel del notch en esta pantalla. Desde un
    // módulo del notch el panel sale del notch; desde uno de los costados,
    // sobre ese módulo.
    function openPanel(id) {
        NotchState.toggle(id, root.screen, root.mapToItem(null, root.width / 2, 0).x, root.inNotch);
    }
}
