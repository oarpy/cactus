// El panel del notch no salta al medio mientras se cierra: sigue anclado
// al módulo que lo abrió (con la barra abajo). Lo corre
// shell/preview/test.sh.
import QtQuick
import QtTest
import Quickshell
import qs.common
import qs.config
import qs.notch

Item {
    id: top
    width: 1000
    height: 700

    NotchWindow {
        id: win
        width: top.width
        height: top.height
        modelData: Quickshell.screens[0]
    }

    TestCase {
        name: "Notch"
        when: windowShown

        function init() {
            failOnWarning(/TypeError|ReferenceError/);
            Config.bar = { position: "bottom" };
            NotchState.close();
            NotchState.anchorX = -1;
            wait(50);
        }

        // El marco del panel: el único con centerX y contentWidth.
        function frame() {
            function walk(it) {
                if (it.centerX !== undefined && it.contentWidth !== undefined)
                    return it;
                for (let k = 0; k < it.children.length; k++) {
                    const r = walk(it.children[k]);
                    if (r)
                        return r;
                }
                return null;
            }
            return walk(win);
        }

        function test_cierre_no_salta_al_medio() {
            const f = frame();
            verify(f, "no se encontró el marco");
            NotchState.open("notifications", null, 120);
            wait(50);
            const before = f.x;
            NotchState.close();
            compare(f.x, before, "el panel se queda donde estaba mientras se cierra");
        }
    }
}
