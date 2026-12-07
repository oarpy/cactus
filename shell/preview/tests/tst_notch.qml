// El panel del notch: sale del notch cuando lo abre el notch (o por IPC) y
// sobre el módulo cuando lo abre un módulo de los costados. La vista previa
// de Ajustes → Barra no mueve el notch. Lo corre shell/preview/test.sh.
import QtQuick
import QtTest
import Quickshell
import qs.common
import qs.config
import qs.bar
import qs.notch

Item {
    id: top
    width: 1000
    height: 700

    Item {
        id: barWin
        width: top.width
        height: 44
    }

    BarContent {
        id: content
        width: top.width
        height: 44
        barWindow: barWin
        screen: Quickshell.screens[0]
    }

    // La de Ajustes → Barra: escribe el mismo NotchState.centers.
    BarContent {
        id: preview
        width: 1600
        height: 44
        barWindow: barWin
        screen: Quickshell.screens[0]
        reportsCenter: false
    }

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
            NotchState.fromNotch = true;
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

        function module(id, notch) {
            function walk(it) {
                if (it.moduleId === id && (notch === undefined || it.inNotch === notch))
                    return it;
                for (let k = 0; k < it.children.length; k++) {
                    const r = walk(it.children[k]);
                    if (r)
                        return r;
                }
                return null;
            }
            return walk(content);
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

        function test_preview_does_not_move_the_notch() {
            NotchState.centers = ({});
            preview.width = 1200;
            wait(50);
            compare(Object.keys(NotchState.centers).length, 0, "la vista previa no reporta");
        }

        function test_module_panel_opens_over_the_module() {
            Config.bar = { mode: "split", position: "top" };
            wait(50);
            const mod = module("volume");
            verify(mod, "hay módulo de volumen");
            const center = mod.mapToItem(null, mod.width / 2, 0).x;
            mod.openPanel("volume");
            wait(50);
            const f = frame();
            verify(f, "hay marco");
            compare(Math.round(f.x + f.width / 2), Math.round(center), "el panel sale sobre el módulo");
            verify(f.y >= BarCatalog.height, "con la barra arriba, el panel queda debajo de la barra");
        }

        function test_module_panel_above_bottom_bar() {
            Config.bar = { mode: "split", position: "bottom" };
            wait(50);
            const mod = module("volume");
            verify(mod, "hay módulo de volumen");
            mod.openPanel("volume");
            wait(50);
            const f = frame();
            verify(f, "hay marco");
            verify(f.y + f.height <= win.height - BarCatalog.height, "con la barra abajo, el panel queda arriba de la barra");
        }

        function test_notch_panel_comes_from_the_notch() {
            Config.bar = { mode: "split", position: "top" };
            wait(50);
            const clock = module("clock", true);
            verify(clock, "hay reloj en el notch");
            clock.openPanel("calendar");
            wait(50);
            const f = frame();
            verify(f, "hay marco");
            compare(Math.round(f.centerX), Math.round(NotchState.centers[Quickshell.screens[0].name]), "el panel sale del notch");
        }
    }
}
