# cactus

**Español** · [English](README.en.md) · [Português](README.pt.md) · [日本語](README.ja.md)

Capa de escritorio para Linux que se instala sobre una distro existente. Por ahora soporta Arch Linux y CachyOS.

**Documentación con capturas de todo:** https://oarpy.github.io/cactus/

Tiene tres partes:

- **cactos**: el instalador. Detecta la distro, te deja elegir shell, navegador, gestor de archivos y extras, e instala todo.
- **cactushell**: la shell de escritorio sobre Niri, con dock, launcher, notificaciones, bloqueo y panel de control (pantalla, red, Bluetooth, energía, coolers y RGB).
- **Tuna**: el agente de IA. Se le habla por texto o por voz, usa modelos locales o externos y actúa sobre el sistema.

## Reglas

- Solo Wayland, nada de X11.
- Nunca `sudo`: lo que necesita root se pide con `pkexec`.

## Instalación

El comando es el mismo para las dos formas de instalar; `install.sh` se da cuenta solo de si está en el ISO o en un sistema instalado:

```bash
curl -fsSL https://oarpy.github.io/cactus/install.sh | bash
```

Es el mismo `install.sh` del repo, publicado en el sitio de la documentación (`docs/install.sh`). Para probar otra rama, la rama va dos veces: en la URL (el script que se baja) y en `CACTUS_REF` (el código que el script clona y compila, y el que después usa `cactus-continue`):

```bash
curl -fsSL https://raw.githubusercontent.com/oarpy/cactus/<rama>/install.sh | CACTUS_REF=<rama> bash
```

**Actualizar:** con cactus ya instalado no hace falta volver a correr el instalador. `cactus update` baja la última versión a `~/.local/share/cactus`, la compila, cambia el binario (si no compila, queda el que andaba) y corre `cactus setup` con el nuevo, que pone la shell nueva sin cerrar la sesión. No pide contraseña. `--greeter` también la pasa a la pantalla de inicio (eso sí la pide) y `--ref <rama>` actualiza a otra rama.

```bash
cactus update
```

**Sobre un Arch o CachyOS ya instalado:** correlo con tu usuario, no como root ni con `sudo`. Lo que necesita root lo pide con `pkexec`.

**Instalación limpia desde el ISO de Arch o de CachyOS:** correlo como root, que es el usuario del ISO, con internet conectado. Si el ISO no trae `archinstall` (como `cachyos-min-install`), se instala solo. El instalador pide idioma, teclado, zona horaria, disco, nombre del equipo, usuario y contraseña, y usa `archinstall` para instalar Arch con btrfs (con subvolúmenes listos para snapshots), systemd-boot y NetworkManager. Necesita una máquina UEFI. Antes de borrar el disco hay que escribir `erase` para confirmar. Cuando archinstall termina, cactus sigue adentro del sistema nuevo, todavía en el ISO: compila e instala lo de AUR, configura el sistema y tu usuario (shell, Niri, cactushell, tema, Tuna y su voz) y deja la pantalla de inicio con tu tema; todo en la misma pantalla de progreso. Así, al reiniciar ya está todo listo: entrás con tu usuario y arranca cactushell. Lo poco que necesita la sesión abierta (los servicios de tu usuario, el modo oscuro de las apps) se completa solo al entrar la primera vez, sin abrir nada. Si algo de esa parte falla (por ejemplo, se corta internet), `cactus-continue` lo termina en el primer inicio, como antes. Desde el ISO de CachyOS queda un CachyOS completo, como con su instalador: sus repositorios optimizados para tu procesador (x86-64-v3, v4 o znver4), sus llaves y listas de servidores, sus paquetes base y el kernel `linux-cachyos`. Los drivers de video los pone cactus (sin `chwd`, que en algunos perfiles instala drivers de X11).

**Mientras instala**, en vez de la salida de cada comando se ve el cactus que se va coloreando de abajo hacia arriba con el porcentaje y lo que está haciendo, como en Omarchy. La tecla `d` muestra u oculta el detalle; todo queda en `~/.local/state/cactus/install.log`, y si algo falla se ven las últimas líneas. La contraseña se pide una sola vez: primero se compilan como usuario los paquetes de AUR (con makepkg) y después se instala todo junto con un solo `pkexec`; en ese momento la pantalla deja ver el pedido de contraseña. Con `cactus install --verbose` se ve la salida completa como antes.

**Shells:** la que elijas queda como tu shell, con su "oh my", autocompletado y el prompt de cactus:

- **zsh** (la que viene por defecto): [oh-my-zsh](https://ohmyz.sh) (paquete `oh-my-zsh-git`), sugerencias mientras escribís (zsh-autosuggestions; flecha derecha para aceptarlas), colores en lo que escribís (zsh-syntax-highlighting), más completados (zsh-completions) y Tab con menú.
- **fish:** [oh-my-fish](https://github.com/oh-my-fish/oh-my-fish), en `~/.local/share/omf` como lo deja su instalador; el autocompletado y las sugerencias ya vienen con fish.
- **bash:** [oh-my-bash](https://ohmybash.github.io) (paquete `oh-my-bash-git`) y bash-completion (Tab completa comandos, opciones y archivos, sin distinguir mayúsculas).

El prompt es como el tema "ys" de oh-my-zsh, pero en una sola línea: `# ana at cactus in ~/Proyectos/web on git:main o [17:26:39] $`. Una "o" verde quiere decir que no hay cambios sin guardar en git; una "x" roja, que sí; `C:1` en rojo, que el último comando falló. Los colores son los de la paleta del tema. Tu `~/.zshrc` o `~/.bashrc` queda como estaba, con una línea más al final que carga lo de cactus (`~/.config/cactus/shell`); si ponés otro `ZSH_THEME` o tus `plugins` antes de esa línea, se respetan. En fish, `omf theme <nombre>` cambia el tema.

**Gestores de archivos:** [Ski](https://github.com/ilyamiro/Ski) (de ilyamiro, hecho en Rust; el que viene por defecto), Nautilus, Thunar o Yazi. El elegido abre las carpetas (`mimeapps.list`) y, si es Ski, también los diálogos de Abrir y Guardar de las apps (por su portal, en `~/.config/xdg-desktop-portal/niri-portals.conf`). Ski no está en AUR: cactus trae su PKGBUILD (`packaging/ski-bin`), que baja el binario oficial del release, verifica su suma SHA-256 y lo instala con pacman. En Wayland solo usa las bibliotecas de Wayland.

Para ver ese modo sin tocar nada:

```bash
go run ./cmd/cactus install --dry-run --fresh
```

## Después de instalar

El instalador configura solo, sin root:

- La shell elegida como predeterminada (la cambia el paso de root, así no pide contraseña aparte).
- Variables para que las apps usen Wayland (`~/.config/environment.d`).
- Flags de Wayland para VS Code y Brave, y un acceso directo de Android Studio con su modo Wayland nativo.
- El tema elegido y sus colores en la terminal, con la tipografía JetBrains Mono (con los íconos de Nerd Fonts) a 10 puntos y con interlineado amplio, como en el diseño, en todas: Ghostty, foot, kitty y Alacritty.
- Niri: teclado, atajos, colores y bordes según el estilo (en `~/.config/niri/cactus.kdl`, incluido al final de tu `config.kdl`). Necesita Niri 25.11 o más nuevo.

Además, como root y con un solo pedido de contraseña, configura la pantalla de inicio.

**Pantalla de inicio:** la de cactus (la que viene por defecto) tiene el diseño de la pantalla de bloqueo, en tu estilo y tu paleta: la hora, tu usuario con su foto (`~/.face`), la contraseña y los botones de suspender, reiniciar y apagar. Si en la compu hay más de un usuario, se cambia con las flechas (o arriba y abajo en el teclado), y recuerda el último que entró. Al entrar abre Niri. Por dentro es greetd que abre un Niri mínimo con la pantalla de cactushell (`cactus greeter install` la deja en `/usr/share/cactus/greeter` y `/etc/cactus/greeter`). Si la pantalla gráfica no llega a arrancar, greetd abre tuigreet en modo texto, así nunca te quedás sin poder entrar. La pantalla de inicio es del sistema, así que no cambia sola con el tema: en Ajustes → Tema marcá "Pantalla de inicio" al aplicar (pide la contraseña), o corré `cactus greeter update`. También se puede elegir tuigreet o ninguna.

### Probar en una máquina virtual

[docs/probar-en-vm.md](docs/probar-en-vm.md) explica cómo hacer la instalación limpia en una VM con `scripts/cactus-vm.sh` (QEMU con UEFI y aceleración 3D) y qué revisar. Para instalar otra rama, `install.sh` acepta `CACTUS_REF=<rama>`.

### cactushell

La shell de escritorio, hecha con [Quickshell](https://quickshell.org) (QML). Por ahora tiene:

- **Estilos:** Material 3 Expressive, Pixel Art, **Bento** (todo en tiles, como un tablero) y **Neobrutalismo** (bordes gruesos, sombras duras y colores planos; con la paleta clara **Papel**). Se eligen en el instalador o en Ajustes → Temas.
- **Centro de control** (`Super+A` o el botón de la barra): en tiles, la hora y el clima, Tuna, la música, Wi-Fi, Bluetooth, No molestar, Rendimiento, el volumen y el brillo, el sistema, los escritorios y las notificaciones.
- **Notch vivo:** sin un panel abierto, el notch muestra lo que está pasando: Tuna escuchando, pensando o respondiendo, una instalación del launcher con su avance y, unos segundos, lo que empezó a sonar.
- **Barra:** como en el diseño de cactus: píldoras a los lados y, en el medio, un **notch** pegado al borde con la hora y el clima; o **Notch único**, con todo adentro (el botón de las dos franjas cambia entre las dos). Al pasar el mouse por el notch se ve la fecha completa. Tocando la hora, la música, el sistema, la red, el Bluetooth, el volumen o la campanita, se **despliega desde el notch** el calendario con el pronóstico, el reproductor, el uso del procesador, la memoria, la temperatura y el disco, las redes Wi-Fi, los dispositivos Bluetooth, el sonido o las notificaciones. De entrada: launcher, workspaces de Niri, multimedia, hora, clima (de wttr.in, según tu IP), notificaciones, bandeja, sistema, teclado (clic para cambiar la distribución), red, Bluetooth, volumen, batería si hay, cambiar diseño, energía y Tuna; además, micrófono y Ajustes. Varios módulos tienen más de un diseño (por ejemplo, workspaces en píldoras, números o puntos). Al cambiar de escritorio, los workspaces tienen un efecto a elección: **Explosión** (chispas y una onda), **Gelatina** (el marcador se estira hasta el nuevo y tiembla al llegar), **Salto** (salta y levanta polvo al caer), **Portal** (el viejo se va girando y el nuevo sale de un remolino) o ninguno. Va arriba o abajo, en píldoras (Modular) o con una franja de fondo (Sólida), con el alto que elijas (de 32 a 64 px), y se puede esconder hasta llevar el mouse al borde.
- **Dock:** las apps que elegiste en el instalador más las que están abiertas, con un punto en las que corren. Clic abre la app o trae su ventana; el último botón abre el launcher. Se puede dejar siempre a la vista, en **automático** (aparece al llevar el mouse al borde de abajo y no les saca lugar a las ventanas) u **oculto**: se elige en Ajustes → Dock, y `Super+D` lo muestra u oculta en cualquier momento.
- **Íconos y animaciones:** los íconos son [Material Symbols](https://fonts.google.com/icons) (redondeados en Material 3 Expressive, rectos en Pixel Art). Ajustes, el launcher, las notificaciones y el dock entran y salen con una transición: con rebote en Material, por cuadros en Pixel Art. Se apagan en Ajustes → Dock.
- **Launcher** (`Super+Espacio`): busca apps (sin importar tildes), acciones de cactus (bloquear, fondo, energía, voz de Tuna, snapshot) y ofrece preguntarle a Tuna lo que escribiste. El filtro **Paquetes** busca mientras escribís en los repos oficiales y en AUR, como Omarchy, y Enter instala el elegido (con pkexec; los de AUR con paru o yay). Los paquetes de X11 se muestran pero no se instalan. Filtros con Tab, flechas para moverse, Enter para abrir, Esc o clic afuera para cerrar. El botón del micrófono le habla a Tuna.

- **Notificaciones:** cactushell es el servidor de notificaciones (no hace falta mako ni dunst). Las nuevas aparecen arriba a la derecha y se van solas a los 6 segundos (o cuando diga la app; con el mouse encima se quedan; las críticas no se van solas). Quedan en el **centro de notificaciones**, que se despliega desde el centro de la barra (`Super+N` o la campanita), con **No molestar**, que silencia los avisos salvo los críticos, y **Borrar todo**.
- **Launcher, paquetes:** en Paquetes, cada resultado tiene su botón **Instalar**. Se instala ahí mismo, sin abrir una terminal: el launcher pide la contraseña (la de polkit) y muestra el avance.
- **OSD:** al cambiar el volumen, el brillo, la distribución del teclado o Bloq Mayús aparece un cartelito abajo en el medio.
- **Ajustes** (`Super+S`, la red o la batería en la barra, o el launcher): una barra lateral con las secciones y sus íconos y un buscador (la lupa, o empezar a escribir).
  - **Pantalla:** brillo (`brightnessctl`, si el monitor lo permite) y, por monitor: resolución, tasa de refresco, escala, rotación, ubicación respecto del otro monitor, VRR (apagado, siempre o solo en juegos), bits de color (cuando tu versión de Niri lo permita), si es compatible con HDR (lo lee del EDID; Niri todavía no usa HDR) y prenderlo o apagarlo. Los cambios se guardan en `~/.config/niri/cactus-outputs.kdl` y quedan al reiniciar; los que pueden dejar la pantalla en negro (resolución, tasa, escala, rotación, ubicación, apagar) se deshacen solos a los 15 segundos si no tocás "Mantener". Si tu `config.kdl` ya configura ese monitor, avisa: ahí gana lo tuyo.
  - **Sonido:** volumen, silencio y qué parlantes y micrófono usar (PipeWire).
  - **Red:** Wi-Fi prendido o apagado, redes cercanas, conectar (pide la contraseña si hace falta), desconectar y olvidar; estado del cable (NetworkManager).
  - **Bluetooth:** prender, buscar, vincular, conectar y olvidar, con la batería de los dispositivos que la informan (BlueZ).
  - **Energía:** perfil Ahorro, Equilibrado o Rendimiento (power-profiles-daemon; no se activa si usás TLP o tuned), batería y minutos hasta el bloqueo automático.
  - **Coolers:** temperaturas de CPU, GPU y líquido, y ventiladores con sus rpm. Con CoolerControl, además, los modos que armes en su app (por ejemplo Silencioso y Rendimiento) se eligen desde acá; las curvas se editan en CoolerControl. Sin él, se leen los sensores del kernel.
  - **RGB:** efecto (fijo, respiración, arcoíris o apagado) y color para todos los dispositivos de OpenRGB, o **Seguir el tema**, que usa el color de acento de la paleta. Lo elegido se vuelve a aplicar al iniciar la sesión.
  - **Barra:** en una sola página, como en el diseño: **Diseño general** (barra completa o notch único, Modular o Sólida, notch central, expandir al pasar el mouse, alto, posición y ocultar sola), una **Vista previa** con la barra de verdad, la **Ubicación de los módulos** (las tres zonas con sus píldoras: los módulos se **arrastran** a otro lugar, a otra píldora, al espacio libre de una zona o a "Agregar" para sacarlos; o se tocan y se mueven con los botones ◀ Izquierda, Derecha ▶, ▲ Antes, ▼ Después, Separar de la píldora y Quitar) y el **Diseño de cada módulo**, con una muestra de cada diseño y sus opciones.
  - **Dock:** cómo se muestra el dock (siempre, automático u oculto), el tamaño de sus íconos y si la shell usa animaciones.
  - **Tema** (Apariencia y Fondos; `Super+W` abre directo los fondos): el **estilo** (Material 3 Expressive, Pixel Art, Bento o Neobrutalismo), la **paleta** (Cactus noche, Desierto, Flor de tuna, Oasis, Cactus pixel, Cactus día y Papel, que son claras, y **Del fondo**, que saca los colores del fondo de pantalla) y el **fondo**. Todo se aplica al tocarlo, sin botón: el tema cambia en el momento la shell y Niri (bordes de las ventanas) y, según lo que marques en "Aplicar también a", la terminal (también las que ya están abiertas) y tmux, las apps GTK y los navegadores (modo oscuro o claro y color de acento), las luces RGB y la pantalla de inicio. La pantalla de inicio pide la contraseña una sola vez ("Autorizar"); después sigue al tema sola. Los fondos son dos propios de cactus (Formas y Desierto pixel), que se dibujan con los colores de la paleta y cambian con ella, más las imágenes de `~/Pictures/Wallpapers`.
  - **Idioma:** español, inglés, portugués o japonés. Se aplica al tocarlo, sin reiniciar (barra, Ajustes, launcher, notificaciones, bloqueo y pantalla de inicio). De entrada es el que elegiste al instalar desde el ISO o, sobre un sistema que ya tenías, el de tu `LANG`; queda en `language` de `~/.config/cactus/shell.json`. El instalador, los mensajes de `cactus` en la terminal y las respuestas de Tuna usan el mismo idioma (`CACTUS_LANG=en` lo fuerza para un comando, también para `install.sh`).
- **Pedido de contraseña:** cactushell es el agente de polkit (no hace falta polkit-kde-agent). Cuando algo necesita permisos de root (`pkexec`, instalar un paquete), aparece una tarjeta en el medio de la pantalla, con el diseño de la de [foo-shell](https://github.com/oarpy/foo-shell): qué se pide y para qué usuario, la contraseña, Cancelar y Autorizar. Enter autoriza y Esc cancela; un clic afuera no la cierra. Si la contraseña está mal, el campo se pone rojo, tiembla y lo avisa. La contraseña va directo a polkit: no se guarda ni pasa por cactus. Con la shell corriendo, `cactus install` también la pide en esta ventana; sin la shell (por ejemplo en el primer inicio), la pide en la terminal.
- **Menú de energía** (`Super+Esc`, el botón de energía de la barra o el launcher): cinco botones grandes en el medio de la pantalla para bloquear, suspender, cerrar sesión, reiniciar o apagar. Se maneja con las flechas y Enter, con las letras B, S, C, R y A, o con el mouse; cerrar sesión, reiniciar y apagar piden un segundo Enter o clic. Si cactushell no está corriendo, `cactus power-menu` muestra uno de texto.
- **Pantalla de bloqueo** (`Super+L` o `cactus lock`): usa el protocolo de bloqueo de Wayland (el mismo que swaylock), así que si la shell se cierra la sesión sigue bloqueada. Muestra la hora, la fecha, tu usuario (y tu foto si tenés `~/.face`), cuántas notificaciones hay sin mostrar su contenido, la batería y botones para suspender, reiniciar y apagar (reiniciar y apagar piden un segundo clic). La contraseña la verifica PAM (`lock/pam/password.conf`, solo `pam_unix`: por ahora sin huella). Se bloquea sola después de 10 minutos sin uso, salvo que algo lo impida (un video, por ejemplo); se cambia en Ajustes (Energía) o con `lockAfterMinutes` en `~/.config/cactus/shell.json` (0 lo apaga; `setup` respeta tu valor). "Suspender" del menú de energía bloquea antes de suspender. Si cactushell no está corriendo, `cactus lock` usa swaylock.

Sigue el tema de `~/.config/cactus/theme.toml` (estilo y paleta) con los colores de `palette.json`, y cambia en el momento si los archivos cambian. `cactus setup` la instala en `~/.config/quickshell/cactus` (esa carpeta se rehace en cada `setup`), guarda las apps del dock en `~/.config/cactus/shell.json` y baja sus tipografías (Roboto Flex, VT323 y Press Start 2P, licencia OFL) y los íconos (Material Symbols, licencia Apache 2.0). Niri la arranca con `qs -c cactus`.

### Temas y fondos

```bash
cactus theme
```

```bash
cactus theme set --style pixel-art --palette oasis
```

```bash
cactus wallpaper list
```

`cactus theme set` guarda el tema y lo aplica; `--terminal`, `--apps` y `--rgb` (`on` u `off`) eligen a qué más se aplica. `--palette fondo` saca los colores del fondo actual, y con esa paleta, cambiar de fondo con `cactus wallpaper set` también cambia los colores. `cactus setup` respeta el tema elegido.

### Monitores

`cactus display` muestra los monitores; `cactus display set DP-1 mode 2560x1440@143.998` (y `scale`, `transform`, `vrr on|on-demand|off`, `bpc`, `position X,Y|auto`, `power on|off`) los cambia y guarda, y `cactus display reset DP-1` deja que Niri vuelva a decidir. No deja apagar el único monitor prendido. "Solo en juegos" activa VRR con los juegos de Steam y gamescope a la vista.

### Coolers, RGB y Facecam

Se eligen en el instalador (**Hardware**) y cactus activa sus servicios:

- **CoolerControl** (`coolercontrold`, de los repos oficiales). Desde su versión 4 pide contraseña hasta para leer, así que `cactus setup` crea un token de acceso para cactus con la contraseña de fábrica y lo guarda en `~/.config/cactus/coolercontrol.token`. Si ya la cambiaste, corré `cactus fans connect` (o "Dar acceso" en el panel) y escribila una vez. `cactus fans` muestra temperaturas y ventiladores, y `cactus fans mode Silencioso` activa un modo.
- **OpenRGB** (con su servicio, que detecta los dispositivos una sola vez, y el módulo `i2c-dev` para la placa madre y las memorias). `cactus rgb set static 9DD59A`, `cactus rgb set breathing FF6F91`, `cactus rgb set spectrum`, `cactus rgb set off` y `cactus rgb theme` cambian las luces y guardan lo elegido en `~/.config/cactus/rgb.toml`. Los dispositivos que no tienen un efecto avisan y siguen como estaban.
- **Elgato Facecam / Facecam 4K** con [facecam-vcam](https://github.com/oarpy/facecam-4k-elgato): copia el video de la cámara a una cámara virtual (`/dev/video10`, «Facecam Virtual») que aceptan el navegador, Zoom y OBS, con ícono en la bandeja de cactushell. No tiene binarios publicados, así que se compila del código (`packaging/facecam-vcam-git`) dentro del mismo pedido de contraseña: cactus instala `rust` y los headers de tus kernels (para que DKMS compile `v4l2loopback`), compila como tu usuario, instala el paquete y saca `rust` si no lo tenías. Después prende `facecam-vcam.service` (servicio de usuario). `facecam-vcam doctor` muestra el diagnóstico.

### Tuna

Tuna es la asistente de cactus: le pedís cosas en español y las hace en tu compu (abrir apps, cambiar el volumen, mover ventanas, instalar paquetes…).

```bash
cactus tuna "che, abrime android studio"
cactus tuna            # conversación
```

También se abre con `Super+T` en una ventana flotante.

**Con la voz:** `Ctrl+Espacio` o `Super+Shift+T` (o `cactus tuna voice`) escucha tu pedido; cuando hacés silencio deja de grabar, lo transcribe con whisper.cpp y Tuna responde en voz alta con Piper (voz rioplatense `es_AR-daniela`). Todo el audio se procesa en tu máquina. `cactus setup` descarga los modelos (unos 530 MB) en `~/.local/share/cactus/voice`. Para probar la voz: `cactus tuna say "hola"`.

**Cambiarle la voz:** `cactus tuna voice list` muestra las voces en español de Piper; `cactus tuna voice set es_MX-ald-medium` la cambia (y la descarga si falta). Cómo habla se ajusta con `cactus tuna voice style --speed 1.15 --noise-scale 0.7 --noise-w 0.9` (velocidad, entonación y ritmo; `--speaker` elige el locutor en voces que traen varios). Todo queda en `tuna.toml` (`voice`, `voice_speed`, …), que también acepta la ruta a un `.onnx` propio. También están las voces de **Kokoro** (`kokoro-dora`, mujer; `kokoro-alex`, hombre, y `kokoro-santa`, la voz grave de Papá Noel): español neutro (no rioplatense) que se entiende mejor que el de Piper; al elegirlas, `voice set` arma con `uv` un entorno de Python con kokoro-onnx en `~/.local/share/cactus/voice/kokoro` y baja el modelo Kokoro-82M (Apache 2.0, unos 350 MB). Corren en el procesador, sin placa de video; de `style`, solo usan `--speed`.

**Entrenar una voz propia** (tuya o de alguien que esté de acuerdo):

```bash
cactus tuna voice record mi-voz   # muestra frases para leer; Enter graba y Enter corta
cactus tuna voice train mi-voz    # afina una voz de Piper con esas grabaciones y la deja elegida
```

`record` sigue donde quedaste; con 50 frases ya se puede entrenar y con las 110 queda mejor. `train` instala lo que falte (git, uv, cmake, ninja), arma un entorno de PyTorch en `~/.local/share/cactus/voice/train` (con la placa de video que encuentre: NVIDIA con el driver `nvidia`, o AMD con ROCm, incluidas las RX 6000 y las integradas que PyTorch no trae, con `HSA_OVERRIDE_GFX_VERSION`; si PyTorch no puede usarla avisa en vez de seguir en el procesador, y `--cpu` entrena en el procesador igual), baja una voz de partida (`--base ald` o `davefx`, unos 850 MB) y entrena (`--epochs 1000`; con una placa de video tarda unas horas, en el procesador días). Si lo cortás con Ctrl+C, volvé a correrlo para seguir, o usá lo que hay con `cactus tuna voice export mi-voz`. Antes de empezar revisa las grabaciones (poco audio, frases saturadas o que casi no se escuchan, volumen desparejo entre frases) y, si encuentra problemas, pregunta antes de seguir. Afina con un ritmo de aprendizaje bajo (`--learning-rate`, 5e-05 por defecto): el de Piper sirve para entrenar desde cero y, al afinar, distorsiona la voz. Al terminar exporta el checkpoint con menor `val_mel`; si suena raro, `cactus tuna voice export mi-voz --list` muestra los guardados y `--epoch N` exporta otro. Para empezar de cero (por ejemplo, después de volver a grabar frases), `--restart`. Si ya tenés un audio largo de esa persona (una charla, un audio de WhatsApp; wav, mp3, ogg, m4a…), `cactus tuna voice import mi-voz audio.wav` lo corta en frases por las pausas, transcribe cada una con whisper y las suma al dataset (conviene revisar `metadata.csv` y corregir lo que whisper haya escrito mal; con 10 minutos o más sale mejor). También acepta tus grabaciones con `--dataset <carpeta>` (con `wavs/` y `metadata.csv` como `archivo.wav|texto`).

**Diciendo "Tuna":** si en el instalador elegiste la palabra de activación, un servicio (`cactus-tuna-listen`) escucha el micrófono y se activa cuando una frase empieza con "Tuna" ("Tuna, abrime Firefox", "che, Tuna, ¿qué hora es?"). Si decís solo "Tuna", suena un pitido y te escucha el pedido. Usa un modelo de whisper más chico (`base`) para detectar la palabra y el más preciso para el pedido. Se prende y apaga con `cactus tuna wake on|off`.

**En la pantalla:** Tuna tiene cara, una tuna en pixel art con los colores de tu tema. Cuando le hablás, el notch de la barra se estira y la muestra escuchando (con una onda que sigue tu voz), pensando (con lo que está haciendo) y respondiendo. Si el pedido cambió algo del sistema como root, la respuesta trae **Deshacer**: vuelve al punto de restauración de antes de ese pedido, con una sola contraseña (también `cactus tuna undo` o la acción del launcher). Lo que le preguntás desde el launcher se responde ahí mismo.

**Con la pantalla bloqueada** Tuna responde preguntas (la hora, la batería, el volumen, qué música suena o si hay conexión) y maneja la música y el volumen, igual que las teclas multimedia. Nada más: no abre apps, no ejecuta comandos ni cambia otra cosa. Cada pedido con la pantalla bloqueada empieza una conversación nueva que no se guarda, así nadie puede preguntarle por lo que le pediste antes.

- Usa **Claude con tu suscripción** (Pro o Max) a través de Claude Code, o un **modelo local** con Ollama, según `~/.config/cactus/tuna.toml` (`provider = "claude-code" | "ollama" | "auto"`). En `auto` usa Claude y, si no está disponible (sin sesión, sin conexión o sin límite del plan), pasa al modelo local. No usa la API de Claude.
- Para Claude: `cactus setup` instala Claude Code; la primera vez ejecutá `claude` e iniciá sesión con tu cuenta. cactus no ve tus credenciales.
- Para el modelo local: `ollama pull qwen3:8b` la primera vez.
- Lo que necesita root lo pide con pkexec. Todo lo que ejecuta queda registrado en `~/.local/state/cactus/tuna.log`.

### Agentes de código

En el instalador, **Agentes de código** deja elegir uno o varios agentes de IA para programar y manejar la compu desde la terminal: **Claude Code**, **Codex**, **Gemini CLI**, **OpenCode**, **Qwen Code**, **GitHub Copilot CLI** y **Kiro CLI**. El inicio de sesión de cada cuenta lo hacés vos; cactus no ve tus credenciales.

Cada agente se instala con el **kit de cactus**, escrito a partir de las reglas y el funcionamiento del proyecto:

- **Orquestador:** las instrucciones globales del agente (`~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`, `~/.config/opencode/AGENTS.md`, `~/.qwen/QWEN.md`, `~/.copilot/copilot-instructions.md`, `~/.kiro/steering/cactus.md`) le explican el sistema (solo Wayland, `pkexec` en vez de `sudo`, snapshots, dónde está cada configuración) y cómo trabajar: recordar, planificar, delegar a los subagentes, verificar y guardar lo aprendido. cactus escribe un bloque entre marcas `cactus:begin`/`cactus:end`; lo tuyo, fuera del bloque, no se toca.
- **Subagentes:** `cactus-explorer` (investiga sin cambiar nada), `cactus-sysadmin` (paquetes, servicios y root, con pkexec y snapshots), `cactus-desktop` (Niri, cactushell, temas, monitores), `cactus-packager` (PKGBUILD y AUR) y `cactus-reviewer` (revisa antes de terminar), en el formato de cada agente.
- **Skills** (formato abierto de Agent Skills): `cactus-system`, `cactus-niri`, `cactus-wayland`, `cactus-theming`, `cactus-shell-qml`, `cactus-packaging`, `cactus-hardware` y `cactus-memory`.
- **Memoria persistente con [Engram](https://github.com/Gentleman-Programming/engram)** (de Gentleman Programming): se instala `engram-bin` y se registra su servidor MCP en cada agente, así todos comparten lo que aprendieron (decisiones, causas de errores, tus preferencias) en `~/.engram`. Si ya tenías un servidor `engram`, no se toca. Tuna también la usa cuando responde con Claude Code (`memory = true` en `tuna.toml`), nunca con la pantalla bloqueada.

```bash
cactus agents              # qué agentes hay, si tienen el kit y la memoria
cactus agents apply        # instala o actualiza el kit en los agentes instalados
cactus agents apply codex  # solo en uno
```

### Snapshots

Si el disco es btrfs (como en la instalación limpia), cactus configura **snapper**:

- **snap-pac** saca un snapshot antes y después de cada instalación de paquetes.
- `cactus install` y cada comando que Tuna corre como root quedan entre dos snapshots.
- Se guardan los últimos 10 (y 5 marcados como importantes, como los que sacás a mano).

```bash
cactus snapshot list
cactus snapshot create "antes de tocar la red"
cactus snapshot undo 42
```

`undo` revierte los cambios de ese snapshot (si es un "pre", deshace solo el cambio que vino después). Los snapshots cubren el sistema, no `/home`.

### Atajos de tmux

Son los de [Omarchy](https://github.com/basecamp/omarchy) (licencia MIT). Los colores de la barra, los bordes y la selección siguen al tema: están en `~/.config/tmux/cactus-colors.conf` y, al aplicar un tema con "Terminal" marcado, se recargan en el tmux abierto sin cerrar nada. El prefijo es `Ctrl+B` (no `Ctrl+Espacio` como en Omarchy: en cactus esa tecla es para hablarle a Tuna).

| Atajo | Acción |
|---|---|
| `Alt+Enter` / `Alt+Shift+Enter` | Dividir el panel abajo / al costado |
| `Alt+Esc` | Cerrar el panel |
| `Ctrl+Alt+Flechas` | Moverse entre paneles |
| `Ctrl+Alt+Shift+Flechas` | Cambiar el tamaño del panel |
| `Alt+1…9` | Ir a una ventana |
| `Alt+Izquierda/Derecha` | Ventana anterior / siguiente |
| `Alt+Shift+Izquierda/Derecha` | Mover la ventana |
| `Alt+Arriba/Abajo` | Sesión anterior / siguiente |
| prefijo + `c` / `k` / `r` | Nueva ventana / cerrarla / renombrarla |
| prefijo + `C` / `K` / `R` | Nueva sesión / cerrarla / renombrarla |
| prefijo + `q` | Recargar la configuración |

### Atajos de Niri

Las terminales (Ghostty, Foot, Kitty y Alacritty) se abren flotantes, en el medio de la pantalla; `Super+V` pasa una al mosaico y la vuelve a hacer flotante. Cuando un escritorio tiene una sola ventana en el mosaico, queda centrada.

| Atajo | Acción |
|---|---|
| `Super+Enter` | Terminal con tmux (siempre vuelve a la sesión `main`), flotante y centrada |
| `Super+V` | Pasar la ventana de flotante a mosaico o al revés |
| `Super` + rueda arriba/abajo | Escritorio anterior o siguiente |
| `Super` + rueda a los costados (o `Super+Shift` + rueda) | Ventana de la izquierda o de la derecha en el mismo escritorio |
| `Super+Espacio` | Launcher |
| `Super+T` | Escribirle a Tuna |
| `Ctrl+Espacio` o `Super+Shift+T` | Hablarle a Tuna (responde en voz alta) |
| `Super+B` | Navegador |
| `Super+F` | Archivos |
| `Super+N` | Centro de notificaciones |
| `Super+S` | Ajustes |
| `Super+D` | Mostrar u ocultar el dock |
| `Super+Esc` | Menú de energía: bloquear, suspender, cerrar sesión, reiniciar o apagar (flechas y Enter, o las letras B, S, C, R, A; cerrar sesión, reiniciar y apagar piden confirmar) |
| `Super+L` | Bloquear la pantalla |
| `Super+W` | Elegir fondo de pantalla (Ajustes, Fondos) |
| `Super+Shift+S` | Captura de una zona |
| `Super+Q` | Cerrar ventana |
| `Super+Flechas` | Moverse entre ventanas |
| `Super+Ctrl+Flechas` o `Super+Ctrl+H/J/K/L` | Mover la ventana |
| `Super+1…9` | Ir a un escritorio |
| `Super+Ctrl+1…9` | Mandar la ventana a un escritorio |
| `Super+O` | Vista general |
| `Super+M` / `Super+Shift+F` | Maximizar / pantalla completa |
| `Super+R` | Cambiar el ancho de la columna |
| `Imprimir` | Captura de pantalla |
| `Super+Shift+/` | Ver todos los atajos |
| `Super+Shift+E` | Cerrar sesión |

cactus no pisa tu configuración: escribe sus propios archivos y los incluye desde la tuya. Para volver a aplicarla:

```bash
cactus setup
```

## Desarrollo

```bash
make build   # compila bin/cactus
make test
make lint
```

Para ver cómo queda cactushell sin Quickshell ni Wayland:

```bash
make preview
```

`make docs` además saca las del instalador (`scripts/docs-shots.sh`: la TUI de verdad con sus colores, pasada a PNG con Playwright). El sitio de documentación es `docs/index.html` (GitHub Pages, desde `main` y la carpeta `docs`).

Renderiza la barra, el dock, el launcher, las notificaciones, la pantalla de bloqueo y el panel de control reales con Qt 6, con las partes de Quickshell simuladas (`shell/preview/mocks`), y guarda las capturas de los dos estilos en `docs/capturas/`. Necesita el runtime de QML de Qt 6 con QtQuick y el plugin de SVG (en Arch: `qt6-declarative qt6-svg`).

Para probar el instalador sin instalar nada, en cualquier distro:

```bash
go run ./cmd/cactus install --dry-run
```

## Estructura

| Carpeta | Contenido |
|---|---|
| `cmd/cactus` | CLI en Go |
| `internal/distro` | Detección de la distro |
| `internal/pkg` | Abstracción del gestor de paquetes |
| `internal/privilege` | Ejecución con `pkexec` |
| `internal/wayland` | Chequeo de sesión y flags para forzar Wayland |
| `internal/theme` | Modelo de temas: estilo más paleta |
| `internal/pkgsearch` | Búsqueda e instalación de paquetes (repos oficiales y AUR) |
| `internal/snapshot` | Snapshots con snapper: configuración, pre/post y deshacer |
| `internal/voice` | Voz de Tuna: grabación con detección de silencio, whisper.cpp y Piper |
| `internal/tuna` | Tuna: herramientas, servidor MCP, prompt y backends (Claude Code y Ollama) |
| `internal/tui` | Instalador interactivo (Bubble Tea) |
| `internal/catalog` | Opciones del instalador y sus paquetes |
| `internal/plan` | Arma y ejecuta la lista de paquetes |
| `internal/hardware` | Detección de la placa de video |
| `internal/system` | Discos, UEFI, teclados, idiomas y zonas horarias |
| `internal/archinstall` | Configuración para archinstall |
| `internal/fresh` | Instalación limpia desde el ISO |
| `internal/setup` | Configuración después de instalar: shell, Wayland y tema |
| `shell/cactus` | cactushell (QML para Quickshell), embebida en el binario |
| `shell/preview` | Vista previa de cactushell con Quickshell simulado (`make preview`) |
| `themes` | Estilos (`m3-expressive`, `pixel-art`) y paletas |
| `data/polkit` | Política de polkit para `cactus-helper` |
