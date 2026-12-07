# cactus

[Español](README.md) · **English** · [Português](README.pt.md) · [日本語](README.ja.md)

A desktop layer for Linux that installs on top of an existing distro. For now it supports Arch Linux and CachyOS.

**Documentation with screenshots of everything:** https://oarpy.github.io/cactus/

It has three parts:

- **cactos**: the installer. It detects the distro, lets you pick a shell, browser, file manager and extras, and installs everything.
- **cactushell**: the desktop shell on top of Niri, with a dock, launcher, notifications, lock screen and control panel (display, network, Bluetooth, power, fans and RGB).
- **Tuna**: the AI agent. You talk to it by text or voice, it uses local or external models, and it acts on the system.

## Rules

- Wayland only, no X11.
- Never `sudo`: anything that needs root is requested with `pkexec`.

## Installation

The command is the same for both ways of installing; `install.sh` figures out on its own whether it's running on the ISO or on an installed system:

```bash
curl -fsSL https://oarpy.github.io/cactus/install.sh | bash
```

It's the same `install.sh` from the repo, published on the documentation site (`docs/install.sh`). To try another branch, the branch goes in twice: in the URL (the script that gets downloaded) and in `CACTUS_REF` (the code the script clones and builds, and the one `cactus-continue` uses later):

```bash
curl -fsSL https://raw.githubusercontent.com/oarpy/cactus/<rama>/install.sh | CACTUS_REF=<rama> bash
```

**Updating:** once cactus is installed you don't need to run the installer again. `cactus update` downloads the latest version to `~/.local/share/cactus`, builds it, swaps the binary (if it doesn't build, the working one stays) and runs `cactus setup` with the new one, which puts the new shell in place without logging you out. It doesn't ask for a password. `--greeter` also applies it to the login screen (that one does ask) and `--ref <rama>` updates to another branch.

```bash
cactus update
```

**On an already installed Arch or CachyOS:** run it as your user, not as root or with `sudo`. Whatever needs root is requested with `pkexec`.

**Clean install from the Arch or CachyOS ISO:** run it as root, which is the ISO's user, with internet connected. If the ISO doesn't ship `archinstall` (like `cachyos-min-install`), it gets installed automatically. The installer asks for language, keyboard, time zone, disk, hostname, user and password, and uses `archinstall` to install Arch with btrfs (with subvolumes ready for snapshots), systemd-boot and NetworkManager. It requires a UEFI machine. Before wiping the disk you have to type `erase` to confirm. When archinstall finishes, cactus keeps going inside the new system, still from the ISO: it builds and installs the AUR packages, configures the system and your user (shell, Niri, cactushell, theme, Tuna and its voice) and sets up the login screen with your theme; all on the same progress screen. So when you reboot everything is ready: you log in with your user and cactushell starts. The few things that need an open session (your user services, dark mode for apps) are finished automatically the first time you log in, without opening anything. If something in that part fails (for example, the internet drops), `cactus-continue` finishes it on first boot, as before. From the CachyOS ISO you end up with a full CachyOS, just like with its own installer: its repositories optimized for your CPU (x86-64-v3, v4 or znver4), its keys and mirror lists, its base packages and the `linux-cachyos` kernel. Video drivers are installed by cactus (without `chwd`, which installs X11 drivers in some profiles).

**While it installs**, instead of each command's output you see the cactus filling with color from bottom to top, with the percentage and what it's doing, like in Omarchy. The `d` key shows or hides the details; everything goes to `~/.local/state/cactus/install.log`, and if something fails you see the last lines. The password is asked only once: first the AUR packages are built as your user (with makepkg) and then everything is installed together with a single `pkexec`; at that point the screen lets you see the password prompt. With `cactus install --verbose` you see the full output as before.

**Shells:** the one you pick becomes your shell, with its "oh my", completion and the cactus prompt:

- **zsh** (the default): [oh-my-zsh](https://ohmyz.sh) (package `oh-my-zsh-git`), suggestions as you type (zsh-autosuggestions; right arrow to accept them), syntax colors as you type (zsh-syntax-highlighting), more completions (zsh-completions) and Tab with a menu.
- **fish:** [oh-my-fish](https://github.com/oh-my-fish/oh-my-fish), in `~/.local/share/omf` as its installer leaves it; completion and suggestions already come with fish.
- **bash:** [oh-my-bash](https://ohmybash.github.io) (package `oh-my-bash-git`) and bash-completion (Tab completes commands, options and files, case-insensitive).

The prompt is like oh-my-zsh's "ys" theme, but on a single line: `# ana at cactus in ~/Proyectos/web on git:main o [17:26:39] $`. A green "o" means there are no uncommitted changes in git; a red "x" means there are; a red `C:1` means the last command failed. The colors come from the theme's palette. Your `~/.zshrc` or `~/.bashrc` stays as it was, with one extra line at the end that loads the cactus config (`~/.config/cactus/shell`); if you set a different `ZSH_THEME` or your own `plugins` before that line, they're respected. In fish, `omf theme <nombre>` changes the theme.

**File managers:** [Ski](https://github.com/ilyamiro/Ski) (by ilyamiro, written in Rust; the default), Nautilus, Thunar or Yazi. The one you pick opens folders (`mimeapps.list`) and, if it's Ski, also the apps' Open and Save dialogs (through its portal, in `~/.config/xdg-desktop-portal/niri-portals.conf`). Ski isn't in the AUR: cactus ships its PKGBUILD (`packaging/ski-bin`), which downloads the official release binary, verifies its SHA-256 checksum and installs it with pacman. On Wayland it only uses the Wayland libraries.

To see that mode without touching anything:

```bash
go run ./cmd/cactus install --dry-run --fresh
```

## After installing

The installer configures on its own, without root:

- The chosen shell as the default (the root step changes it, so it doesn't ask for a separate password).
- Variables so apps use Wayland (`~/.config/environment.d`).
- Wayland flags for VS Code and Brave, and an Android Studio shortcut with its native Wayland mode.
- The chosen theme and its colors in the terminal, with the JetBrains Mono font (with Nerd Fonts icons) at 10 points and generous line spacing, as in the design, in all of them: Ghostty, foot, kitty and Alacritty.
- Niri: keyboard, shortcuts, colors and borders according to the style (in `~/.config/niri/cactus.kdl`, included at the end of your `config.kdl`). Requires Niri 25.11 or newer.

Also, as root and with a single password prompt, it configures the login screen.

**Login screen:** the cactus one (the default) has the lock screen's design, in your style and palette: the time, your user with their picture (`~/.face`), the password and the suspend, reboot and power off buttons. If the computer has more than one user, you switch with the arrows (or up and down on the keyboard), and it remembers the last one who logged in. Logging in opens Niri. Under the hood it's greetd launching a minimal Niri with the cactushell screen (`cactus greeter install` puts it in `/usr/share/cactus/greeter` and `/etc/cactus/greeter`). If the graphical screen fails to start, greetd opens tuigreet in text mode, so you're never locked out. The login screen belongs to the system, so it doesn't follow the theme on its own: in Settings → Theme check "Login screen" when applying (it asks for the password), or run `cactus greeter update`. You can also choose tuigreet or none.

### Testing in a virtual machine

[docs/probar-en-vm.md](docs/probar-en-vm.md) (in Spanish) explains how to do the clean install in a VM with `scripts/cactus-vm.sh` (QEMU with UEFI and 3D acceleration) and what to check. To install another branch, `install.sh` accepts `CACTUS_REF=<rama>`.

### cactushell

The desktop shell, built with [Quickshell](https://quickshell.org) (QML). So far it has:

- **Styles:** Material 3 Expressive, Pixel Art, **Bento** (everything in tiles, like a dashboard) and **Neo-brutalism** (thick borders, hard shadows and flat colors; with the light **Papel** palette). You pick them in the installer or in Settings → Themes.
- **Control center** (`Super+A` or the bar button): in tiles, the time and weather, Tuna, music, Wi-Fi, Bluetooth, Do Not Disturb, Performance, volume and brightness, the system, workspaces and notifications.
- **Live notch:** with no panel open, the notch shows what's going on: Tuna listening, thinking or answering, a launcher install with its progress and, for a few seconds, whatever just started playing.
- **Bar:** as in the cactus design: pills on the sides and, in the middle, a **notch** attached to the edge with the time and weather; or **Single notch**, with everything inside (the two-stripe button switches between them). Hovering over the notch shows the full date. Clicking the time, music, system, network, Bluetooth, volume or the bell **drops down from the notch** the calendar with the forecast, the player, CPU, memory, temperature and disk usage, Wi-Fi networks, Bluetooth devices, sound or notifications. By default: launcher, Niri workspaces, media, time, weather (from wttr.in, based on your IP), notifications, tray, system, keyboard (click to switch layout), network, Bluetooth, volume, battery if present, switch layout, power and Tuna; plus microphone and Settings. Several modules have more than one design (for example, workspaces as pills, numbers or dots). When switching workspaces, the workspaces module has an effect of your choice: **Explosion** (sparks and a shockwave), **Jelly** (the marker stretches to the new one and wobbles when it arrives), **Bounce** (it jumps and kicks up dust when it lands), **Portal** (the old one spins away and the new one comes out of a vortex) or none. It goes at the top or bottom, as pills (Modular) or with a background stripe (Solid), at the height you choose (32 to 64 px), and it can hide until you move the mouse to the edge.
- **Dock:** the apps you picked in the installer plus the ones that are open, with a dot on the running ones. Click opens the app or brings up its window; the last button opens the launcher. It can always be visible, **automatic** (it appears when you move the mouse to the bottom edge and doesn't take space away from windows) or **hidden**: you pick that in Settings → Dock, and `Super+D` shows or hides it at any time.
- **Icons and animations:** the icons are [Material Symbols](https://fonts.google.com/icons) (rounded in Material 3 Expressive, sharp in Pixel Art). Settings, the launcher, notifications and the dock enter and leave with a transition: bouncy in Material, frame by frame in Pixel Art. You turn them off in Settings → Dock.
- **Launcher** (`Super+Space`): searches apps (accent-insensitive), cactus actions (lock, wallpaper, power, Tuna's voice, snapshot) and offers to ask Tuna whatever you typed. The **Packages** filter searches the official repos and the AUR as you type, like Omarchy, and Enter installs the selected one (with pkexec; AUR ones with paru or yay). X11 packages are shown but not installed. Tab switches filters, arrows to move, Enter to open, Esc or clicking outside to close. The microphone button talks to Tuna.

- **Notifications:** cactushell is the notification server (no need for mako or dunst). New ones appear at the top right and go away on their own after 6 seconds (or whenever the app says; they stay while the mouse is over them; critical ones don't go away on their own). They stay in the **notification center**, which drops down from the center of the bar (`Super+N` or the bell), with **Do Not Disturb**, which silences alerts except critical ones, and **Clear all**.
- **Launcher, packages:** in Packages, each result has its own **Install** button. It installs right there, without opening a terminal: the launcher asks for the password (polkit's) and shows the progress.
- **OSD:** when you change the volume, brightness, keyboard layout or Caps Lock, a small popup appears at the bottom center.
- **Settings** (`Super+S`, the network or battery in the bar, or the launcher): a sidebar with the sections and their icons, and a search box (the magnifying glass, or just start typing).
  - **Display:** brightness (`brightnessctl`, if the monitor supports it) and, per monitor: resolution, refresh rate, scale, rotation, position relative to the other monitor, VRR (off, always or games only), color depth (when your Niri version supports it), whether it supports HDR (read from the EDID; Niri doesn't use HDR yet) and turning it on or off. Changes are saved to `~/.config/niri/cactus-outputs.kdl` and persist after a reboot; the ones that could leave the screen black (resolution, rate, scale, rotation, position, turning off) revert on their own after 15 seconds unless you press "Keep". If your `config.kdl` already configures that monitor, it warns you: yours wins there.
  - **Sound:** volume, mute and which speakers and microphone to use (PipeWire).
  - **Network:** Wi-Fi on or off, nearby networks, connect (asks for the password if needed), disconnect and forget; wired status (NetworkManager).
  - **Bluetooth:** turn on, scan, pair, connect and forget, with the battery of devices that report it (BlueZ).
  - **Power:** Power Saver, Balanced or Performance profile (power-profiles-daemon; it isn't enabled if you use TLP or tuned), battery and minutes until auto-lock.
  - **Fans:** CPU, GPU and liquid temperatures, and fans with their RPM. With CoolerControl, the modes you set up in its app (for example Silent and Performance) can also be selected here; curves are edited in CoolerControl. Without it, the kernel sensors are read.
  - **RGB:** effect (static, breathing, rainbow or off) and color for all OpenRGB devices, or **Follow theme**, which uses the palette's accent color. Your choice is reapplied when the session starts.
  - **Bar:** on a single page, as in the design: **General layout** (full bar or single notch, Modular or Solid, center notch, expand on hover, height, position and auto-hide), a **Preview** with the real bar, **Module placement** (the three zones with their pills: modules can be **dragged** somewhere else, to another pill, to a zone's free space, or to "Add" to remove them; or tapped and moved with the ◀ Left, Right ▶, ▲ Before, ▼ After, Split from pill and Remove buttons) and **Module design**, with a sample of each design and its options.
  - **Dock:** how the dock is shown (always, automatic or hidden), its icon size and whether the shell uses animations.
  - **Theme** (Appearance and Wallpapers; `Super+W` opens wallpapers directly): the **style** (Material 3 Expressive, Pixel Art, Bento or Neo-brutalism), the **palette** (Cactus noche, Desierto, Flor de tuna, Oasis, Cactus pixel, Cactus día and Papel, which are light, and **From wallpaper**, which takes the colors from the wallpaper) and the **wallpaper**. Everything applies as soon as you click it, no button: the theme instantly changes the shell and Niri (window borders) and, depending on what you check in "Also apply to", the terminal (including already open ones) and tmux, GTK apps and browsers (dark or light mode and accent color), RGB lights and the login screen. The login screen asks for the password only once ("Authorize"); after that it follows the theme on its own. There are two cactus wallpapers (Formas and Desierto pixel), drawn with the palette's colors and changing with it, plus the images in `~/Pictures/Wallpapers`.
  - **Language:** Spanish, English, Portuguese or Japanese. It applies as soon as you pick it, without restarting (bar, Settings, launcher, notifications, lock screen and login screen). By default it is the one you chose when installing from the ISO or, on a system you already had, the one from your `LANG`; it is stored as `language` in `~/.config/cactus/shell.json`. The installer, the messages of `cactus` in the terminal and Tuna's answers use the same language (`CACTUS_LANG=en` forces one for a command, `install.sh` included).
- **Password prompt:** cactushell is the polkit agent (no need for polkit-kde-agent). When something needs root permissions (`pkexec`, installing a package), a card appears in the middle of the screen, designed after the one in [foo-shell](https://github.com/oarpy/foo-shell): what's being requested and for which user, the password, Cancel and Authorize. Enter authorizes and Esc cancels; clicking outside doesn't close it. If the password is wrong, the field turns red, shakes and tells you. The password goes straight to polkit: it isn't stored and doesn't go through cactus. With the shell running, `cactus install` also asks for it in this window; without the shell (for example on first boot), it asks in the terminal.
- **Power menu** (`Super+Esc`, the bar's power button or the launcher): five big buttons in the middle of the screen to lock, suspend, log out, reboot or power off. You use it with the arrows and Enter, with the letters B, S, C, R and A, or with the mouse; log out, reboot and power off require a second Enter or click. If cactushell isn't running, `cactus power-menu` shows a text one.
- **Lock screen** (`Super+L` or `cactus lock`): uses the Wayland lock protocol (the same as swaylock), so if the shell crashes the session stays locked. It shows the time, date, your user (and your picture if you have `~/.face`), how many notifications there are without showing their content, the battery and buttons to suspend, reboot and power off (reboot and power off require a second click). The password is checked by PAM (`lock/pam/password.conf`, only `pam_unix`: no fingerprint for now). It locks on its own after 10 idle minutes, unless something inhibits it (a video, for example); change it in Settings (Power) or with `lockAfterMinutes` in `~/.config/cactus/shell.json` (0 turns it off; `setup` keeps your value). "Suspend" in the power menu locks before suspending. If cactushell isn't running, `cactus lock` uses swaylock.

It follows the theme in `~/.config/cactus/theme.toml` (style and palette) with the colors from `palette.json`, and changes instantly if the files change. `cactus setup` installs it in `~/.config/quickshell/cactus` (that folder is rebuilt on every `setup`), saves the dock apps in `~/.config/cactus/shell.json` and downloads its fonts (Roboto Flex, VT323 and Press Start 2P, OFL license) and icons (Material Symbols, Apache 2.0 license). Niri starts it with `qs -c cactus`.

### Themes and wallpapers

```bash
cactus theme
```

```bash
cactus theme set --style pixel-art --palette oasis
```

```bash
cactus wallpaper list
```

`cactus theme set` saves the theme and applies it; `--terminal`, `--apps` and `--rgb` (`on` or `off`) choose what else it applies to. `--palette fondo` takes the colors from the current wallpaper, and with that palette, changing the wallpaper with `cactus wallpaper set` also changes the colors. `cactus setup` respects the chosen theme.

### Monitors

`cactus display` shows the monitors; `cactus display set DP-1 mode 2560x1440@143.998` (and `scale`, `transform`, `vrr on|on-demand|off`, `bpc`, `position X,Y|auto`, `power on|off`) changes and saves them, and `cactus display reset DP-1` lets Niri decide again. It won't let you turn off the only monitor that's on. "Games only" enables VRR when Steam games and gamescope are on screen.

### Fans, RGB and Facecam

You pick them in the installer (**Hardware**) and cactus enables their services:

- **CoolerControl** (`coolercontrold`, from the official repos). Since version 4 it asks for a password even for reading, so `cactus setup` creates an access token for cactus with the default password and saves it in `~/.config/cactus/coolercontrol.token`. If you already changed it, run `cactus fans connect` (or "Grant access" in the panel) and type it once. `cactus fans` shows temperatures and fans, and `cactus fans mode Silencioso` activates a mode.
- **OpenRGB** (with its service, which detects devices only once, and the `i2c-dev` module for the motherboard and RAM). `cactus rgb set static 9DD59A`, `cactus rgb set breathing FF6F91`, `cactus rgb set spectrum`, `cactus rgb set off` and `cactus rgb theme` change the lights and save your choice in `~/.config/cactus/rgb.toml`. Devices that don't support an effect say so and stay as they were.
- **Elgato Facecam / Facecam 4K** with [facecam-vcam](https://github.com/oarpy/facecam-4k-elgato): it copies the camera's video to a virtual camera (`/dev/video10`, "Facecam Virtual") that browsers, Zoom and OBS accept, with a tray icon in cactushell. It has no published binaries, so it's built from source (`packaging/facecam-vcam-git`) within the same password prompt: cactus installs `rust` and the headers for your kernels (so DKMS can build `v4l2loopback`), builds as your user, installs the package and removes `rust` if you didn't have it. Then it turns on `facecam-vcam.service` (a user service). `facecam-vcam doctor` shows the diagnostics.

### Tuna

Tuna is cactus's assistant: you ask it for things in Spanish and it does them on your computer (open apps, change the volume, move windows, install packages…).

```bash
cactus tuna "che, abrime android studio"
cactus tuna            # conversation
```

It also opens with `Super+T` in a floating window.

**By voice:** `Ctrl+Space` or `Super+Shift+T` (or `cactus tuna voice`) listens to your request; when you go quiet it stops recording, transcribes it with whisper.cpp and Tuna answers out loud with Piper (Rioplatense Spanish voice `es_AR-daniela`). All audio is processed on your machine. `cactus setup` downloads the models (about 530 MB) to `~/.local/share/cactus/voice`. To test the voice: `cactus tuna say "hola"`.

**Changing its voice:** `cactus tuna voice list` shows Piper's Spanish voices; `cactus tuna voice set es_MX-ald-medium` changes it (and downloads it if missing). How it speaks is tuned with `cactus tuna voice style --speed 1.15 --noise-scale 0.7 --noise-w 0.9` (speed, intonation and rhythm; `--speaker` picks the speaker in voices that have several). Everything is stored in `tuna.toml` (`voice`, `voice_speed`, …), which also accepts the path to your own `.onnx`. There are also **Kokoro** voices (`kokoro-dora`, female; `kokoro-alex`, male; and `kokoro-santa`, a deep Santa Claus voice): neutral Spanish (not Rioplatense) that is easier to understand than Piper's; when you pick one, `voice set` uses `uv` to build a Python environment with kokoro-onnx in `~/.local/share/cactus/voice/kokoro` and downloads the Kokoro-82M model (Apache 2.0, about 350 MB). They run on the CPU, no graphics card needed; of `style`, they only use `--speed`.

**Training your own voice** (yours or someone who agrees to it):

```bash
cactus tuna voice record mi-voz   # shows sentences to read; Enter records and Enter stops
cactus tuna voice train mi-voz    # fine-tunes a Piper voice with those recordings and selects it
```

`record` picks up where you left off; with 50 sentences you can already train, and with all 110 it comes out better. `train` installs whatever is missing (git, uv, cmake, ninja), sets up a PyTorch environment in `~/.local/share/cactus/voice/train` (for the graphics card it finds: NVIDIA with the `nvidia` driver, or AMD with ROCm, including the RX 6000 series and integrated GPUs that PyTorch doesn't ship, through `HSA_OVERRIDE_GFX_VERSION`; if PyTorch can't use it, it says so instead of falling back to the CPU, and `--cpu` trains on the CPU anyway), downloads a base voice (`--base ald` or `davefx`, about 850 MB) and trains (`--epochs 1000`; with a GPU it takes a few hours, on the CPU days). If you stop it with Ctrl+C, run it again to resume, or use what you have with `cactus tuna voice export mi-voz`. Before starting it checks the recordings (too little audio, clipping or barely audible phrases, uneven volume between phrases) and, if it finds problems, asks before going on. It fine-tunes with a low learning rate (`--learning-rate`, 5e-05 by default): Piper's own is meant for training from scratch and, when fine-tuning, distorts the voice. When it finishes it exports the checkpoint with the lowest `val_mel`; if it sounds odd, `cactus tuna voice export mi-voz --list` shows the saved ones and `--epoch N` exports another. To start from scratch (for example, after re-recording phrases), `--restart`. If you already have a long recording of that person (a talk, a WhatsApp voice message; wav, mp3, ogg, m4a…), `cactus tuna voice import mi-voz audio.wav` splits it into sentences at the pauses, transcribes each one with whisper and adds them to the dataset (it's worth reviewing `metadata.csv` and fixing whatever whisper got wrong; 10 minutes or more works better). It also accepts your own recordings with `--dataset <carpeta>` (with `wavs/` and `metadata.csv` as `archivo.wav|texto`).

**Saying "Tuna":** if you chose the wake word in the installer, a service (`cactus-tuna-listen`) listens to the microphone and activates when a sentence starts with "Tuna" ("Tuna, abrime Firefox", "che, Tuna, ¿qué hora es?"). If you just say "Tuna", it beeps and listens for your request. It uses a smaller whisper model (`base`) to detect the word and the most accurate one for the request. Turn it on and off with `cactus tuna wake on|off`.

**On screen:** Tuna has a face, a prickly pear in pixel art with your theme's colors. When you talk to it, the bar's notch stretches and shows it listening (with a waveform that follows your voice), thinking (with what it's doing) and answering. If the request changed something in the system as root, the answer comes with **Undo**: it goes back to the restore point from before that request, with a single password (also `cactus tuna undo` or the launcher action). Whatever you ask from the launcher is answered right there.

**With the screen locked** Tuna answers questions (the time, battery, volume, what music is playing or whether there's a connection) and controls music and volume, just like the media keys. Nothing else: it doesn't open apps, run commands or change anything else. Each request with the screen locked starts a new conversation that isn't saved, so nobody can ask it about what you asked before.

- It uses **Claude with your subscription** (Pro or Max) through Claude Code, or a **local model** with Ollama, according to `~/.config/cactus/tuna.toml` (`provider = "claude-code" | "ollama" | "auto"`). In `auto` it uses Claude and, if it isn't available (no session, no connection or out of plan limits), it falls back to the local model. It doesn't use the Claude API.
- For Claude: `cactus setup` installs Claude Code; the first time, run `claude` and sign in with your account. cactus doesn't see your credentials.
- For the local model: `ollama pull qwen3:8b` the first time.
- Whatever needs root is requested with pkexec. Everything it runs is logged in `~/.local/state/cactus/tuna.log`.

### Coding agents

In the installer, **Coding agents** lets you pick one or more AI agents to code and drive the computer from the terminal: **Claude Code**, **Codex**, **Gemini CLI**, **OpenCode**, **Qwen Code**, **GitHub Copilot CLI** and **Kiro CLI**. You sign in to each account yourself; cactus doesn't see your credentials.

Each agent is installed with the **cactus kit**, written from the project's rules and how it works:

- **Orchestrator:** the agent's global instructions (`~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`, `~/.config/opencode/AGENTS.md`, `~/.qwen/QWEN.md`, `~/.copilot/copilot-instructions.md`, `~/.kiro/steering/cactus.md`) explain the system (Wayland only, `pkexec` instead of `sudo`, snapshots, where each config lives) and how to work: recall, plan, delegate to subagents, verify and save what was learned. cactus writes a block between `cactus:begin`/`cactus:end` markers; your content, outside the block, is left alone.
- **Subagents:** `cactus-explorer` (investigates without changing anything), `cactus-sysadmin` (packages, services and root, with pkexec and snapshots), `cactus-desktop` (Niri, cactushell, themes, monitors), `cactus-packager` (PKGBUILD and AUR) and `cactus-reviewer` (reviews before finishing), in each agent's format.
- **Skills** (open Agent Skills format): `cactus-system`, `cactus-niri`, `cactus-wayland`, `cactus-theming`, `cactus-shell-qml`, `cactus-packaging`, `cactus-hardware` and `cactus-memory`.
- **Persistent memory with [Engram](https://github.com/Gentleman-Programming/engram)** (by Gentleman Programming): `engram-bin` is installed and its MCP server is registered in each agent, so they all share what they learned (decisions, causes of bugs, your preferences) in `~/.engram`. If you already had an `engram` server, it's left alone. Tuna also uses it when it answers with Claude Code (`memory = true` in `tuna.toml`), never with the screen locked.

```bash
cactus agents              # which agents there are, whether they have the kit and memory
cactus agents apply        # installs or updates the kit in the installed agents
cactus agents apply codex  # just one
```

### Snapshots

If the disk is btrfs (as in the clean install), cactus configures **snapper**:

- **snap-pac** takes a snapshot before and after every package install.
- `cactus install` and every command Tuna runs as root are wrapped between two snapshots.
- The last 10 are kept (plus 5 marked as important, like the ones you take manually).

```bash
cactus snapshot list
cactus snapshot create "antes de tocar la red"
cactus snapshot undo 42
```

`undo` reverts the changes from that snapshot (if it's a "pre", it only undoes the change that came after it). Snapshots cover the system, not `/home`.

### tmux shortcuts

They're the ones from [Omarchy](https://github.com/basecamp/omarchy) (MIT license). The colors of the status bar, borders and selection follow the theme: they live in `~/.config/tmux/cactus-colors.conf` and, when you apply a theme with "Terminal" checked, they're reloaded in the running tmux without closing anything. The prefix is `Ctrl+B` (not `Ctrl+Space` as in Omarchy: in cactus that key is for talking to Tuna).

| Shortcut | Action |
|---|---|
| `Alt+Enter` / `Alt+Shift+Enter` | Split the pane below / to the side |
| `Alt+Esc` | Close the pane |
| `Ctrl+Alt+Arrows` | Move between panes |
| `Ctrl+Alt+Shift+Arrows` | Resize the pane |
| `Alt+1…9` | Go to a window |
| `Alt+Left/Right` | Previous / next window |
| `Alt+Shift+Left/Right` | Move the window |
| `Alt+Up/Down` | Previous / next session |
| prefix + `c` / `k` / `r` | New window / close it / rename it |
| prefix + `C` / `K` / `R` | New session / close it / rename it |
| prefix + `q` | Reload the config |

### Niri shortcuts

Terminals (Ghostty, Foot, Kitty and Alacritty) open floating, centered on the screen; `Super+V` moves one into the tiling layout and makes it floating again. When a workspace has a single tiled window, it stays centered.

| Shortcut | Action |
|---|---|
| `Super+Enter` | Terminal with tmux (always reattaches to the `main` session), floating and centered |
| `Super+V` | Toggle the window between floating and tiling |
| `Super` + wheel up/down | Previous or next workspace |
| `Super` + wheel sideways (or `Super+Shift` + wheel) | Window to the left or right in the same workspace |
| `Super+Space` | Launcher |
| `Super+T` | Type to Tuna |
| `Ctrl+Space` or `Super+Shift+T` | Talk to Tuna (answers out loud) |
| `Super+B` | Browser |
| `Super+F` | Files |
| `Super+N` | Notification center |
| `Super+S` | Settings |
| `Super+D` | Show or hide the dock |
| `Super+Esc` | Power menu: lock, suspend, log out, reboot or power off (arrows and Enter, or the letters B, S, C, R, A; log out, reboot and power off ask for confirmation) |
| `Super+L` | Lock the screen |
| `Super+W` | Pick a wallpaper (Settings, Wallpapers) |
| `Super+Shift+S` | Screenshot of a region |
| `Super+Q` | Close window |
| `Super+Arrows` | Move between windows |
| `Super+Ctrl+Arrows` or `Super+Ctrl+H/J/K/L` | Move the window |
| `Super+1…9` | Go to a workspace |
| `Super+Ctrl+1…9` | Send the window to a workspace |
| `Super+O` | Overview |
| `Super+M` / `Super+Shift+F` | Maximize / fullscreen |
| `Super+R` | Change the column width |
| `Print` | Screenshot |
| `Super+Shift+/` | Show all shortcuts |
| `Super+Shift+E` | Log out |

cactus doesn't overwrite your configuration: it writes its own files and includes them from yours. To reapply it:

```bash
cactus setup
```

## Development

```bash
make build   # builds bin/cactus
make test
make lint
```

To see how cactushell looks without Quickshell or Wayland:

```bash
make preview
```

`make docs` also takes the installer screenshots (`scripts/docs-shots.sh`: the real TUI with its colors, converted to PNG with Playwright). The documentation site is `docs/index.html` (GitHub Pages, from `main` and the `docs` folder).

It renders the real bar, dock, launcher, notifications, lock screen and control panel with Qt 6, with the Quickshell parts mocked (`shell/preview/mocks`), and saves screenshots of both styles in `docs/capturas/`. It needs the Qt 6 QML runtime with QtQuick and the SVG plugin (on Arch: `qt6-declarative qt6-svg`).

To try the installer without installing anything, on any distro:

```bash
go run ./cmd/cactus install --dry-run
```

## Layout

| Folder | Contents |
|---|---|
| `cmd/cactus` | Go CLI |
| `internal/distro` | Distro detection |
| `internal/pkg` | Package manager abstraction |
| `internal/privilege` | Running with `pkexec` |
| `internal/wayland` | Session check and flags to force Wayland |
| `internal/theme` | Theme model: style plus palette |
| `internal/pkgsearch` | Package search and install (official repos and AUR) |
| `internal/snapshot` | Snapshots with snapper: setup, pre/post and undo |
| `internal/voice` | Tuna's voice: recording with silence detection, whisper.cpp and Piper |
| `internal/tuna` | Tuna: tools, MCP server, prompt and backends (Claude Code and Ollama) |
| `internal/tui` | Interactive installer (Bubble Tea) |
| `internal/catalog` | Installer options and their packages |
| `internal/plan` | Builds and runs the package list |
| `internal/hardware` | GPU detection |
| `internal/system` | Disks, UEFI, keyboards, languages and time zones |
| `internal/archinstall` | archinstall configuration |
| `internal/fresh` | Clean install from the ISO |
| `internal/setup` | Post-install configuration: shell, Wayland and theme |
| `shell/cactus` | cactushell (QML for Quickshell), embedded in the binary |
| `shell/preview` | cactushell preview with mocked Quickshell (`make preview`) |
| `themes` | Styles (`m3-expressive`, `pixel-art`) and palettes |
| `data/polkit` | polkit policy for `cactus-helper` |
