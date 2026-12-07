import QtQml
// Simulación: en vez de ejecutar el comando, devuelve una respuesta guardada
// en shell/preview/data según el comando (búsqueda de paquetes real de AUR,
// brillo, monitores, coolers, RGB, capturas y una respuesta de Tuna).
QtObject {
    property var command
    property bool running
    property bool stdinEnabled: false
    property QtObject stdout
    property QtObject stderr
    signal started()
    signal exited(int exitCode)
    // Lo que se le escribe al proceso (bluetoothctl).
    property var written: []
    function write(data) { written.push(data) }
    function fixture() {
        const c = (command ?? []).join(" ");
        if (c.includes("tuna ask")) return "tuna-ask.jsonl";
        if (c.includes("capture windows")) return "capture-windows.json";
        if (c.includes("capture settings")) return "capture-settings.json";
        if (c.includes("capture shot")) return "capture-shot.jsonl";
        if (c.includes("capture record")) return "capture-record.jsonl";
        if (c.includes("/proc/stat")) return "proc.txt";
        if (c.includes("weather")) return "weather.json";
        if (c.includes("event-stream")) return "event-stream.jsonl";
        if (c.includes("watch-capslock")) return "capslock.txt";
        if (c.includes("brightnessctl")) return "brightness.txt";
        if (c.includes("display")) return "display.json";
        if (c.includes("theme")) return "themes-@STYLE@.json";
        if (c.includes("wallpaper")) return "wallpapers-@STYLE@.json";
        if (c.includes("niri")) return "outputs.json";
        if (c.includes("fans")) return "fans.json";
        if (c.includes("rgb")) return "rgb.json";
        if (c.includes("pkg install")) return "install.jsonl";
        return "packages.json";
    }
    // running: true puede llegar antes que command: se espera a que el
    // objeto esté completo.
    property bool ready: false
    Component.onCompleted: { ready = true; if (running) run(); }
    onRunningChanged: if (running && ready) run();
    function run() {
        started();
        // bluetoothctl queda corriendo (es el agente);
        if ((command ?? []).join(" ").includes("bluetoothctl"))
            return;
        const x = new XMLHttpRequest();
        x.open("GET", "file://@DATA@/" + fixture(), false);
        x.send();
        if (stdout && stdout.read !== undefined) {
            // SplitParser: una línea por vez.
            for (const line of x.responseText.split("\n"))
                if (line !== "")
                    stdout.read(line);
        } else if (stdout) {
            // Las rutas de las miniaturas apuntan a la carpeta de datos.
            stdout.text = x.responseText.split("{{DATA}}").join("@DATA@");
            stdout.streamFinished();
        }
        // Una grabación sigue hasta que se la detiene.
        if ((command ?? []).join(" ").includes("capture record"))
            return;
        running = false;
        exited(0);
    }
}
