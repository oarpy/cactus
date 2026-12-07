# cactus

[Español](README.md) · [English](README.en.md) · **Português** · [日本語](README.ja.md)

Camada de desktop para Linux que se instala sobre uma distro existente. Por enquanto suporta Arch Linux e CachyOS.

**Documentação com capturas de tela de tudo:** https://oarpy.github.io/cactus/pt/

Tem três partes:

- **cactos**: o instalador. Detecta a distro, deixa você escolher shell, navegador, gerenciador de arquivos e extras, e instala tudo.
- **cactushell**: a shell de desktop sobre o Niri, com dock, launcher, notificações, bloqueio e painel de controle (tela, rede, Bluetooth, energia, coolers e RGB).
- **Tuna**: o agente de IA. Você fala com ele por texto ou por voz, usa modelos locais ou externos e age sobre o sistema.

## Regras

- Só Wayland, nada de X11.
- Nunca `sudo`: o que precisa de root é pedido com `pkexec`.

## Instalação

O comando é o mesmo para as duas formas de instalar; o `install.sh` percebe sozinho se está no ISO ou em um sistema instalado:

```bash
curl -fsSL https://oarpy.github.io/cactus/install.sh | bash
```

É o mesmo `install.sh` do repositório, publicado no site da documentação (`docs/install.sh`). Para testar outro branch, o branch aparece duas vezes: na URL (o script que é baixado) e em `CACTUS_REF` (o código que o script clona e compila, e o que depois o `cactus-continue` usa):

```bash
curl -fsSL https://raw.githubusercontent.com/oarpy/cactus/<rama>/install.sh | CACTUS_REF=<rama> bash
```

**Atualizar:** com o cactus já instalado, não é preciso rodar o instalador de novo. `cactus update` baixa a última versão para `~/.local/share/cactus`, compila, troca o binário (se não compilar, fica o que funcionava) e roda `cactus setup` com o novo, que coloca a shell nova sem encerrar a sessão. Não pede senha. `--greeter` também a passa para a tela de login (isso sim pede senha) e `--ref <rama>` atualiza para outro branch.

```bash
cactus update
```

**Sobre um Arch ou CachyOS já instalado:** rode com o seu usuário, não como root nem com `sudo`. O que precisa de root é pedido com `pkexec`.

**Instalação limpa a partir do ISO do Arch ou do CachyOS:** rode como root, que é o usuário do ISO, com a internet conectada. Se o ISO não traz o `archinstall` (como o `cachyos-min-install`), ele é instalado automaticamente. O instalador pede idioma, teclado, fuso horário, disco, nome da máquina, usuário e senha, e usa o `archinstall` para instalar o Arch com btrfs (com subvolumes prontos para snapshots), systemd-boot e NetworkManager. Precisa de uma máquina UEFI. Antes de apagar o disco é preciso digitar `erase` para confirmar. Quando o archinstall termina, o cactus continua dentro do sistema novo, ainda no ISO: compila e instala o que vem do AUR, configura o sistema e o seu usuário (shell, Niri, cactushell, tema, Tuna e a voz dela) e deixa a tela de login com o seu tema; tudo na mesma tela de progresso. Assim, ao reiniciar, já está tudo pronto: você entra com o seu usuário e o cactushell abre. O pouco que precisa da sessão aberta (os serviços do seu usuário, o modo escuro dos apps) se completa sozinho no primeiro login, sem abrir nada. Se algo dessa parte falhar (por exemplo, a internet cair), o `cactus-continue` termina no primeiro boot, como antes. A partir do ISO do CachyOS fica um CachyOS completo, como com o instalador dele: os repositórios otimizados para o seu processador (x86-64-v3, v4 ou znver4), as chaves e listas de servidores, os pacotes base e o kernel `linux-cachyos`. Os drivers de vídeo ficam por conta do cactus (sem `chwd`, que em alguns perfis instala drivers de X11).

**Durante a instalação**, em vez da saída de cada comando aparece o cactus sendo colorido de baixo para cima com a porcentagem e o que está fazendo, como no Omarchy. A tecla `d` mostra ou esconde os detalhes; tudo fica em `~/.local/state/cactus/install.log`, e se algo falhar aparecem as últimas linhas. A senha é pedida uma vez só: primeiro os pacotes do AUR são compilados como usuário (com makepkg) e depois tudo é instalado junto com um único `pkexec`; nesse momento a tela deixa ver o pedido de senha. Com `cactus install --verbose` aparece a saída completa, como antes.

**Shells:** a que você escolher fica como sua shell, com o seu "oh my", autocompletar e o prompt do cactus:

- **zsh** (a padrão): [oh-my-zsh](https://ohmyz.sh) (pacote `oh-my-zsh-git`), sugestões enquanto você digita (zsh-autosuggestions; seta para a direita para aceitar), cores no que você digita (zsh-syntax-highlighting), mais completações (zsh-completions) e Tab com menu.
- **fish:** [oh-my-fish](https://github.com/oh-my-fish/oh-my-fish), em `~/.local/share/omf` como o instalador dele deixa; o autocompletar e as sugestões já vêm com o fish.
- **bash:** [oh-my-bash](https://ohmybash.github.io) (pacote `oh-my-bash-git`) e bash-completion (Tab completa comandos, opções e arquivos, sem diferenciar maiúsculas).

O prompt é como o tema "ys" do oh-my-zsh, mas em uma linha só: `# ana at cactus in ~/Proyectos/web on git:main o [17:26:39] $`. Um "o" verde quer dizer que não há mudanças não salvas no git; um "x" vermelho, que há; `C:1` em vermelho, que o último comando falhou. As cores são as da paleta do tema. O seu `~/.zshrc` ou `~/.bashrc` fica como estava, com uma linha a mais no final que carrega o que é do cactus (`~/.config/cactus/shell`); se você definir outro `ZSH_THEME` ou os seus `plugins` antes dessa linha, eles são respeitados. No fish, `omf theme <nombre>` troca o tema.

**Gerenciadores de arquivos:** [Ski](https://github.com/ilyamiro/Ski) (do ilyamiro, feito em Rust; o padrão), Nautilus, Thunar ou Yazi. O escolhido abre as pastas (`mimeapps.list`) e, se for o Ski, também as caixas de diálogo de Abrir e Salvar dos apps (pelo portal dele, em `~/.config/xdg-desktop-portal/niri-portals.conf`). O Ski não está no AUR: o cactus traz o PKGBUILD dele (`packaging/ski-bin`), que baixa o binário oficial do release, verifica a soma SHA-256 e instala com o pacman. No Wayland ele usa só as bibliotecas do Wayland.

Para ver esse modo sem mexer em nada:

```bash
go run ./cmd/cactus install --dry-run --fresh
```

## Depois de instalar

O instalador configura sozinho, sem root:

- A shell escolhida como padrão (quem troca é o passo de root, assim não pede senha à parte).
- Variáveis para os apps usarem Wayland (`~/.config/environment.d`).
- Flags de Wayland para o VS Code e o Brave, e um atalho do Android Studio com o modo Wayland nativo.
- O tema escolhido e as cores dele no terminal, com a fonte JetBrains Mono (com os ícones das Nerd Fonts) em 10 pontos e entrelinha ampla, como no design, em todos: Ghostty, foot, kitty e Alacritty.
- Niri: teclado, atalhos, cores e bordas de acordo com o estilo (em `~/.config/niri/cactus.kdl`, incluído no final do seu `config.kdl`). Precisa do Niri 25.11 ou mais novo.

Além disso, como root e com um único pedido de senha, configura a tela de login.

**Tela de login:** a do cactus (a padrão) tem o design da tela de bloqueio, no seu estilo e na sua paleta: a hora, o seu usuário com a foto (`~/.face`), a senha e os botões de suspender, reiniciar e desligar. Se o computador tem mais de um usuário, dá para trocar com as setas (ou para cima e para baixo no teclado), e ela lembra o último que entrou. Ao entrar, abre o Niri. Por dentro é o greetd abrindo um Niri mínimo com a tela do cactushell (`cactus greeter install` a coloca em `/usr/share/cactus/greeter` e `/etc/cactus/greeter`). Se a tela gráfica não chegar a abrir, o greetd abre o tuigreet em modo texto, assim você nunca fica sem conseguir entrar. A tela de login é do sistema, então não muda sozinha com o tema: em Ajustes → Tema marque "Tela de login" ao aplicar (pede a senha), ou rode `cactus greeter update`. Também dá para escolher o tuigreet ou nenhuma.

### Testar em uma máquina virtual

[docs/probar-en-vm.md](docs/probar-en-vm.md) (em espanhol) explica como fazer a instalação limpa em uma VM com `scripts/cactus-vm.sh` (QEMU com UEFI e aceleração 3D) e o que conferir. Para instalar outro branch, o `install.sh` aceita `CACTUS_REF=<rama>`.

### cactushell

A shell de desktop, feita com [Quickshell](https://quickshell.org) (QML). Por enquanto ela tem:

- **Estilos:** Material 3 Expressive, Pixel Art, **Bento** (tudo em tiles, como um painel) e **Neobrutalismo** (bordas grossas, sombras duras e cores chapadas; com a paleta clara **Papel**). Escolhidos no instalador ou em Ajustes → Temas.
- **Central de controle** (`Super+A` ou o botão da barra): em tiles, a hora e o clima, a Tuna, a música, Wi-Fi, Bluetooth, Não perturbe, Desempenho, o volume e o brilho, o sistema, as áreas de trabalho e as notificações.
- **Notch vivo:** sem nenhum painel aberto, o notch mostra o que está acontecendo: a Tuna ouvindo, pensando ou respondendo, uma instalação do launcher com o progresso e, por alguns segundos, o que começou a tocar.
- **Barra:** como no design do cactus: pílulas nas laterais e, no meio, um **notch** colado na borda com a hora e o clima; ou **Notch único**, com tudo dentro (o botão das duas faixas alterna entre os dois). Ao passar o mouse pelo notch aparece a data completa. Clicando na hora, na música, no sistema, na rede, no Bluetooth, no volume ou no sininho, **se abre a partir do notch** o calendário com a previsão do tempo, o player, o uso do processador, a memória, a temperatura e o disco, as redes Wi-Fi, os dispositivos Bluetooth, o som ou as notificações. Por padrão: launcher, workspaces do Niri, multimídia, hora, clima (do wttr.in, pelo seu IP), notificações, bandeja, sistema, teclado (clique para trocar o layout), rede, Bluetooth, volume, bateria se houver, trocar layout da barra, energia e Tuna; além disso, microfone e Ajustes. Vários módulos têm mais de um visual (por exemplo, workspaces em pílulas, números ou pontos). Ao trocar de área de trabalho, os workspaces têm um efeito à escolha: **Explosão** (faíscas e uma onda), **Gelatina** (o marcador se estica até o novo e treme ao chegar), **Salto** (pula e levanta poeira ao cair), **Portal** (o antigo sai girando e o novo sai de um redemoinho) ou nenhum. Fica em cima ou embaixo, em pílulas (Modular) ou com uma faixa de fundo (Sólida), com a altura que você quiser (de 32 a 64 px), e pode se esconder até você levar o mouse à borda.
- **Dock:** os apps que você escolheu no instalador mais os que estão abertos, com um ponto nos que estão rodando. Clique abre o app ou traz a janela dele; o último botão abre o launcher. Pode ficar sempre visível, em **automático** (aparece ao levar o mouse à borda de baixo e não tira espaço das janelas) ou **oculto**: escolhe-se em Ajustes → Dock, e `Super+D` mostra ou esconde a qualquer momento.
- **Ícones e animações:** os ícones são [Material Symbols](https://fonts.google.com/icons) (arredondados no Material 3 Expressive, retos no Pixel Art). Ajustes, o launcher, as notificações e o dock entram e saem com uma transição: com efeito de mola no Material, quadro a quadro no Pixel Art. Dá para desligar em Ajustes → Dock.
- **Launcher** (`Super+Space`): busca apps (sem se importar com acentos), ações do cactus (bloquear, papel de parede, energia, voz da Tuna, snapshot) e oferece perguntar à Tuna o que você digitou. O filtro **Pacotes** busca enquanto você digita nos repositórios oficiais e no AUR, como o Omarchy, e Enter instala o escolhido (com pkexec; os do AUR com paru ou yay). Os pacotes de X11 aparecem, mas não são instalados. Filtros com Tab, setas para navegar, Enter para abrir, Esc ou clique fora para fechar. O botão do microfone fala com a Tuna.

- **Notificações:** o cactushell é o servidor de notificações (não precisa de mako nem dunst). As novas aparecem no canto superior direito e somem sozinhas depois de 6 segundos (ou quando o app disser; com o mouse em cima elas ficam; as críticas não somem sozinhas). Elas ficam na **central de notificações**, que se abre a partir do centro da barra (`Super+N` ou o sininho), com **Não perturbe**, que silencia os avisos exceto os críticos, e **Limpar tudo**.
- **Launcher, pacotes:** em Pacotes, cada resultado tem o seu botão **Instalar**. A instalação acontece ali mesmo, sem abrir um terminal: o launcher pede a senha (a do polkit) e mostra o progresso.
- **OSD:** ao mudar o volume, o brilho, o layout do teclado ou o Caps Lock, aparece um aviso pequeno embaixo, no meio.
- **Ajustes** (`Super+S`, a rede ou a bateria na barra, ou o launcher): uma barra lateral com as seções e seus ícones e uma busca (a lupa, ou começar a digitar).
  - **Tela:** brilho (`brightnessctl`, se o monitor permitir) e, por monitor: resolução, taxa de atualização, escala, rotação, posição em relação ao outro monitor, VRR (desligado, sempre ou só em jogos), bits de cor (quando a sua versão do Niri permitir), se é compatível com HDR (lê do EDID; o Niri ainda não usa HDR) e ligar ou desligar. As mudanças são salvas em `~/.config/niri/cactus-outputs.kdl` e continuam depois de reiniciar; as que podem deixar a tela preta (resolução, taxa, escala, rotação, posição, desligar) se desfazem sozinhas em 15 segundos se você não clicar em "Manter". Se o seu `config.kdl` já configura esse monitor, ele avisa: aí vale o seu.
  - **Som:** volume, mudo e quais alto-falantes e microfone usar (PipeWire).
  - **Rede:** Wi-Fi ligado ou desligado, redes próximas, conectar (pede a senha se precisar), desconectar e esquecer; estado do cabo (NetworkManager).
  - **Bluetooth:** ligar, procurar, parear, conectar e esquecer, com a bateria dos dispositivos que a informam (BlueZ).
  - **Energia:** perfil Economia, Equilibrado ou Desempenho (power-profiles-daemon; não é ativado se você usa TLP ou tuned), bateria e minutos até o bloqueio automático.
  - **Coolers:** temperaturas de CPU, GPU e líquido, e ventoinhas com suas rpm. Com o CoolerControl, além disso, os modos que você montar no app dele (por exemplo Silencioso e Desempenho) são escolhidos daqui; as curvas são editadas no CoolerControl. Sem ele, são lidos os sensores do kernel.
  - **RGB:** efeito (fixo, respiração, arco-íris ou desligado) e cor para todos os dispositivos do OpenRGB, ou **Seguir o tema**, que usa a cor de destaque da paleta. O que você escolher é aplicado de novo ao iniciar a sessão.
  - **Barra:** em uma página só, como no design: **Layout geral** (barra completa ou notch único, Modular ou Sólida, notch central, expandir ao passar o mouse, altura, posição e esconder sozinha), uma **Pré-visualização** com a barra de verdade, a **Posição dos módulos** (as três zonas com suas pílulas: os módulos são **arrastados** para outro lugar, para outra pílula, para o espaço livre de uma zona ou para "Adicionar" para tirá-los; ou você clica e os move com os botões ◀ Esquerda, Direita ▶, ▲ Antes, ▼ Depois, Separar da pílula e Remover) e o **Visual de cada módulo**, com uma amostra de cada visual e suas opções.
  - **Dock:** como o dock aparece (sempre, automático ou oculto), o tamanho dos ícones e se a shell usa animações.
  - **Tema** (Aparência e Papéis de parede; `Super+W` abre direto os papéis de parede): o **estilo** (Material 3 Expressive, Pixel Art, Bento ou Neobrutalismo), a **paleta** (Cactus noche, Desierto, Flor de tuna, Oasis, Cactus pixel, Cactus día e Papel, que são claras, e **Del fondo**, que tira as cores do papel de parede) e o **papel de parede**. Tudo é aplicado ao clicar, sem botão: o tema muda na hora a shell e o Niri (bordas das janelas) e, conforme o que você marcar em "Aplicar também a", o terminal (inclusive os que já estão abertos) e o tmux, os apps GTK e os navegadores (modo escuro ou claro e cor de destaque), as luzes RGB e a tela de login. A tela de login pede a senha uma vez só ("Autorizar"); depois ela segue o tema sozinha. Os papéis de parede são dois próprios do cactus (Formas e Deserto pixel), que são desenhados com as cores da paleta e mudam com ela, mais as imagens de `~/Pictures/Wallpapers`.
  - **Idioma:** espanhol, inglês, português ou japonês. Muda na hora, sem reiniciar (barra, Configurações, launcher, notificações, bloqueio e tela de login). Por padrão é o que você escolheu ao instalar pelo ISO ou, num sistema que você já tinha, o do seu `LANG`; fica em `language` no `~/.config/cactus/shell.json`. O instalador, as mensagens do `cactus` no terminal e as respostas da Tuna usam o mesmo idioma (`CACTUS_LANG=pt` força um idioma para um comando, inclusive para o `install.sh`).
- **Pedido de senha:** o cactushell é o agente do polkit (não precisa do polkit-kde-agent). Quando algo precisa de permissão de root (`pkexec`, instalar um pacote), aparece um cartão no meio da tela, com o design do [foo-shell](https://github.com/oarpy/foo-shell): o que está sendo pedido e para qual usuário, a senha, Cancelar e Autorizar. Enter autoriza e Esc cancela; um clique fora não o fecha. Se a senha estiver errada, o campo fica vermelho, treme e avisa. A senha vai direto para o polkit: não é guardada nem passa pelo cactus. Com a shell rodando, `cactus install` também pede a senha nessa janela; sem a shell (por exemplo, no primeiro boot), pede no terminal.
- **Menu de energia** (`Super+Esc`, o botão de energia da barra ou o launcher): cinco botões grandes no meio da tela para bloquear, suspender, encerrar a sessão, reiniciar ou desligar. Funciona com as setas e Enter, com as letras B, S, C, R e A, ou com o mouse; encerrar a sessão, reiniciar e desligar pedem um segundo Enter ou clique. Se o cactushell não estiver rodando, `cactus power-menu` mostra um em modo texto.
- **Tela de bloqueio** (`Super+L` ou `cactus lock`): usa o protocolo de bloqueio do Wayland (o mesmo do swaylock), então se a shell fechar, a sessão continua bloqueada. Mostra a hora, a data, o seu usuário (e a sua foto se você tiver `~/.face`), quantas notificações há sem mostrar o conteúdo, a bateria e botões para suspender, reiniciar e desligar (reiniciar e desligar pedem um segundo clique). A senha é verificada pelo PAM (`lock/pam/password.conf`, só `pam_unix`: por enquanto sem digital). Bloqueia sozinha depois de 10 minutos sem uso, a não ser que algo impeça (um vídeo, por exemplo); isso se muda em Ajustes (Energia) ou com `lockAfterMinutes` em `~/.config/cactus/shell.json` (0 desliga; o `setup` respeita o seu valor). "Suspender" no menu de energia bloqueia antes de suspender. Se o cactushell não estiver rodando, `cactus lock` usa o swaylock.

Segue o tema de `~/.config/cactus/theme.toml` (estilo e paleta) com as cores de `palette.json`, e muda na hora se os arquivos mudarem. `cactus setup` a instala em `~/.config/quickshell/cactus` (essa pasta é refeita a cada `setup`), salva os apps do dock em `~/.config/cactus/shell.json` e baixa as fontes (Roboto Flex, VT323 e Press Start 2P, licença OFL) e os ícones (Material Symbols, licença Apache 2.0). O Niri a inicia com `qs -c cactus`.

### Temas e papéis de parede

```bash
cactus theme
```

```bash
cactus theme set --style pixel-art --palette oasis
```

```bash
cactus wallpaper list
```

`cactus theme set` salva o tema e o aplica; `--terminal`, `--apps` e `--rgb` (`on` ou `off`) escolhem a que mais ele se aplica. `--palette fondo` tira as cores do papel de parede atual e, com essa paleta, trocar o papel de parede com `cactus wallpaper set` também muda as cores. `cactus setup` respeita o tema escolhido.

### Monitores

`cactus display` mostra os monitores; `cactus display set DP-1 mode 2560x1440@143.998` (e `scale`, `transform`, `vrr on|on-demand|off`, `bpc`, `position X,Y|auto`, `power on|off`) os altera e salva, e `cactus display reset DP-1` deixa o Niri decidir de novo. Não deixa desligar o único monitor ligado. "Só em jogos" ativa o VRR com os jogos da Steam e o gamescope na tela.

### Coolers, RGB e Facecam

São escolhidos no instalador (**Hardware**) e o cactus ativa os serviços deles:

- **CoolerControl** (`coolercontrold`, dos repositórios oficiais). Desde a versão 4 ele pede senha até para leitura, então `cactus setup` cria um token de acesso para o cactus com a senha de fábrica e o salva em `~/.config/cactus/coolercontrol.token`. Se você já a trocou, rode `cactus fans connect` (ou "Dar acesso" no painel) e digite-a uma vez. `cactus fans` mostra temperaturas e ventoinhas, e `cactus fans mode Silencioso` ativa um modo.
- **OpenRGB** (com o serviço dele, que detecta os dispositivos uma vez só, e o módulo `i2c-dev` para a placa-mãe e as memórias). `cactus rgb set static 9DD59A`, `cactus rgb set breathing FF6F91`, `cactus rgb set spectrum`, `cactus rgb set off` e `cactus rgb theme` mudam as luzes e salvam o que foi escolhido em `~/.config/cactus/rgb.toml`. Os dispositivos que não têm um efeito avisam e ficam como estavam.
- **Elgato Facecam / Facecam 4K** com o [facecam-vcam](https://github.com/oarpy/facecam-4k-elgato): copia o vídeo da câmera para uma câmera virtual (`/dev/video10`, «Facecam Virtual») que o navegador, o Zoom e o OBS aceitam, com ícone na bandeja do cactushell. Ele não tem binários publicados, então é compilado a partir do código (`packaging/facecam-vcam-git`) dentro do mesmo pedido de senha: o cactus instala `rust` e os headers dos seus kernels (para que o DKMS compile o `v4l2loopback`), compila como o seu usuário, instala o pacote e remove o `rust` se você não o tinha. Depois liga o `facecam-vcam.service` (serviço de usuário). `facecam-vcam doctor` mostra o diagnóstico.

### Tuna

A Tuna é a assistente do cactus: você pede coisas em espanhol e ela faz no seu computador (abrir apps, mudar o volume, mover janelas, instalar pacotes…).

```bash
cactus tuna "che, abrime android studio"
cactus tuna            # conversa
```

Também abre com `Super+T` em uma janela flutuante.

**Por voz:** `Ctrl+Space` ou `Super+Shift+T` (ou `cactus tuna voice`) ouve o seu pedido; quando você fica em silêncio ela para de gravar, transcreve com o whisper.cpp e a Tuna responde em voz alta com o Piper (voz rioplatense `es_AR-daniela`). Todo o áudio é processado na sua máquina. `cactus setup` baixa os modelos (uns 530 MB) em `~/.local/share/cactus/voice`. Para testar a voz: `cactus tuna say "hola"`.

**Trocar a voz:** `cactus tuna voice list` mostra as vozes em espanhol do Piper; `cactus tuna voice set es_MX-ald-medium` troca a voz (e baixa se faltar). O jeito de falar se ajusta com `cactus tuna voice style --speed 1.15 --noise-scale 0.7 --noise-w 0.9` (velocidade, entonação e ritmo; `--speaker` escolhe o locutor em vozes que trazem vários). Tudo fica em `tuna.toml` (`voice`, `voice_speed`, …), que também aceita o caminho para um `.onnx` próprio. Também há as vozes do **Kokoro** (`kokoro-dora`, mulher; `kokoro-alex`, homem; e `kokoro-santa`, a voz grave do Papai Noel): espanhol neutro (não rio-platense) que se entende melhor que o do Piper; ao escolher uma, `voice set` monta com `uv` um ambiente Python com kokoro-onnx em `~/.local/share/cactus/voice/kokoro` e baixa o modelo Kokoro-82M (Apache 2.0, uns 350 MB). Rodam no processador, sem placa de vídeo; do `style`, só usam `--speed`.

**Treinar uma voz própria** (sua ou de alguém que concorde):

```bash
cactus tuna voice record mi-voz   # mostra frases para ler; Enter grava e Enter para
cactus tuna voice train mi-voz    # ajusta uma voz do Piper com essas gravações e a deixa escolhida
```

O `record` continua de onde você parou; com 50 frases já dá para treinar e com as 110 fica melhor. O `train` instala o que faltar (git, uv, cmake, ninja), monta um ambiente de PyTorch em `~/.local/share/cactus/voice/train` (para a placa de vídeo que encontrar: NVIDIA com o driver `nvidia`, ou AMD com ROCm, incluindo as RX 6000 e as integradas que o PyTorch não traz, com `HSA_OVERRIDE_GFX_VERSION`; se o PyTorch não conseguir usá-la, avisa em vez de seguir no processador, e `--cpu` treina no processador mesmo assim), baixa uma voz de partida (`--base ald` ou `davefx`, uns 850 MB) e treina (`--epochs 1000`; com uma placa de vídeo leva algumas horas, no processador, dias). Se você interromper com Ctrl+C, rode de novo para continuar, ou use o que já tem com `cactus tuna voice export mi-voz`. Antes de começar, ele revisa as gravações (pouco áudio, frases saturadas ou que quase não se ouvem, volume desigual entre frases) e, se encontrar problemas, pergunta antes de seguir. Ajusta com uma taxa de aprendizado baixa (`--learning-rate`, 5e-05 por padrão): a do Piper serve para treinar do zero e, ao ajustar, distorce a voz. Ao terminar, exporta o checkpoint com menor `val_mel`; se soar estranho, `cactus tuna voice export mi-voz --list` mostra os salvos e `--epoch N` exporta outro. Para começar do zero (por exemplo, depois de regravar frases), `--restart`. Se você já tem um áudio longo dessa pessoa (uma conversa, um áudio de WhatsApp; wav, mp3, ogg, m4a…), `cactus tuna voice import mi-voz audio.wav` o corta em frases pelas pausas, transcreve cada uma com o whisper e as soma ao dataset (vale revisar o `metadata.csv` e corrigir o que o whisper tiver escrito errado; com 10 minutos ou mais fica melhor). Também aceita as suas gravações com `--dataset <carpeta>` (com `wavs/` e `metadata.csv` no formato `archivo.wav|texto`).

**Dizendo "Tuna":** se no instalador você escolheu a palavra de ativação, um serviço (`cactus-tuna-listen`) escuta o microfone e é ativado quando uma frase começa com "Tuna" ("Tuna, abrime Firefox", "che, Tuna, ¿qué hora es?"). Se você disser só "Tuna", toca um bipe e ela ouve o pedido. Usa um modelo menor do whisper (`base`) para detectar a palavra e o mais preciso para o pedido. Liga e desliga com `cactus tuna wake on|off`.

**Na tela:** a Tuna tem rosto, uma tuna (o fruto do cacto) em pixel art com as cores do seu tema. Quando você fala com ela, o notch da barra se estica e a mostra ouvindo (com uma onda que segue a sua voz), pensando (com o que está fazendo) e respondendo. Se o pedido mudou algo do sistema como root, a resposta traz **Desfazer**: volta ao ponto de restauração de antes desse pedido, com uma única senha (também `cactus tuna undo` ou a ação do launcher). O que você pergunta pelo launcher é respondido ali mesmo.

**Com a tela bloqueada**, a Tuna responde perguntas (a hora, a bateria, o volume, que música está tocando ou se há conexão) e controla a música e o volume, igual às teclas multimídia. Nada mais: não abre apps, não executa comandos nem muda outra coisa. Cada pedido com a tela bloqueada começa uma conversa nova que não é salva, assim ninguém consegue perguntar a ela o que você pediu antes.

- Usa o **Claude com a sua assinatura** (Pro ou Max) através do Claude Code, ou um **modelo local** com Ollama, conforme `~/.config/cactus/tuna.toml` (`provider = "claude-code" | "ollama" | "auto"`). Em `auto` usa o Claude e, se ele não estiver disponível (sem sessão, sem conexão ou sem limite do plano), passa para o modelo local. Não usa a API do Claude.
- Para o Claude: `cactus setup` instala o Claude Code; na primeira vez, execute `claude` e faça login com a sua conta. O cactus não vê as suas credenciais.
- Para o modelo local: `ollama pull qwen3:8b` na primeira vez.
- O que precisa de root é pedido com pkexec. Tudo o que ela executa fica registrado em `~/.local/state/cactus/tuna.log`.

### Agentes de código

No instalador, **Agentes de código** deixa escolher um ou vários agentes de IA para programar e controlar o computador pelo terminal: **Claude Code**, **Codex**, **Gemini CLI**, **OpenCode**, **Qwen Code**, **GitHub Copilot CLI** e **Kiro CLI**. O login de cada conta é feito por você; o cactus não vê as suas credenciais.

Cada agente é instalado com o **kit do cactus**, escrito a partir das regras e do funcionamento do projeto:

- **Orquestrador:** as instruções globais do agente (`~/.claude/CLAUDE.md`, `~/.codex/AGENTS.md`, `~/.gemini/GEMINI.md`, `~/.config/opencode/AGENTS.md`, `~/.qwen/QWEN.md`, `~/.copilot/copilot-instructions.md`, `~/.kiro/steering/cactus.md`) explicam o sistema (só Wayland, `pkexec` em vez de `sudo`, snapshots, onde fica cada configuração) e como trabalhar: lembrar, planejar, delegar aos subagentes, verificar e guardar o que aprendeu. O cactus escreve um bloco entre as marcas `cactus:begin`/`cactus:end`; o que é seu, fora do bloco, não é tocado.
- **Subagentes:** `cactus-explorer` (investiga sem mudar nada), `cactus-sysadmin` (pacotes, serviços e root, com pkexec e snapshots), `cactus-desktop` (Niri, cactushell, temas, monitores), `cactus-packager` (PKGBUILD e AUR) e `cactus-reviewer` (revisa antes de terminar), no formato de cada agente.
- **Skills** (formato aberto Agent Skills): `cactus-system`, `cactus-niri`, `cactus-wayland`, `cactus-theming`, `cactus-shell-qml`, `cactus-packaging`, `cactus-hardware` e `cactus-memory`.
- **Memória persistente com [Engram](https://github.com/Gentleman-Programming/engram)** (do Gentleman Programming): o `engram-bin` é instalado e o servidor MCP dele é registrado em cada agente, assim todos compartilham o que aprenderam (decisões, causas de erros, as suas preferências) em `~/.engram`. Se você já tinha um servidor `engram`, ele não é tocado. A Tuna também a usa quando responde com o Claude Code (`memory = true` em `tuna.toml`), nunca com a tela bloqueada.

```bash
cactus agents              # quais agentes existem, se têm o kit e a memória
cactus agents apply        # instala ou atualiza o kit nos agentes instalados
cactus agents apply codex  # só em um
```

### Snapshots

Se o disco é btrfs (como na instalação limpa), o cactus configura o **snapper**:

- O **snap-pac** tira um snapshot antes e depois de cada instalação de pacotes.
- `cactus install` e cada comando que a Tuna roda como root ficam entre dois snapshots.
- São mantidos os últimos 10 (e 5 marcados como importantes, como os que você tira manualmente).

```bash
cactus snapshot list
cactus snapshot create "antes de tocar la red"
cactus snapshot undo 42
```

O `undo` reverte as mudanças desse snapshot (se for um "pre", desfaz só a mudança que veio depois). Os snapshots cobrem o sistema, não o `/home`.

### Atalhos do tmux

São os do [Omarchy](https://github.com/basecamp/omarchy) (licença MIT). As cores da barra, das bordas e da seleção seguem o tema: ficam em `~/.config/tmux/cactus-colors.conf` e, ao aplicar um tema com "Terminal" marcado, são recarregadas no tmux aberto sem fechar nada. O prefixo é `Ctrl+B` (não `Ctrl+Space` como no Omarchy: no cactus essa tecla é para falar com a Tuna).

| Atalho | Ação |
|---|---|
| `Alt+Enter` / `Alt+Shift+Enter` | Dividir o painel para baixo / para o lado |
| `Alt+Esc` | Fechar o painel |
| `Ctrl+Alt+Setas` | Navegar entre painéis |
| `Ctrl+Alt+Shift+Setas` | Redimensionar o painel |
| `Alt+1…9` | Ir para uma janela |
| `Alt+Esquerda/Direita` | Janela anterior / seguinte |
| `Alt+Shift+Esquerda/Direita` | Mover a janela |
| `Alt+Cima/Baixo` | Sessão anterior / seguinte |
| prefixo + `c` / `k` / `r` | Nova janela / fechá-la / renomeá-la |
| prefixo + `C` / `K` / `R` | Nova sessão / fechá-la / renomeá-la |
| prefixo + `q` | Recarregar a configuração |

### Atalhos do Niri

Os terminais (Ghostty, Foot, Kitty e Alacritty) abrem flutuantes, no meio da tela; `Super+V` passa um para o mosaico e o torna flutuante de novo. Quando uma área de trabalho tem uma janela só no mosaico, ela fica centralizada.

| Atalho | Ação |
|---|---|
| `Super+Enter` | Terminal com tmux (sempre volta à sessão `main`), flutuante e centralizado |
| `Super+V` | Passar a janela de flutuante para mosaico ou o contrário |
| `Super` + roda para cima/baixo | Área de trabalho anterior ou seguinte |
| `Super` + roda para os lados (ou `Super+Shift` + roda) | Janela da esquerda ou da direita na mesma área de trabalho |
| `Super+Space` | Launcher |
| `Super+T` | Escrever para a Tuna |
| `Ctrl+Space` ou `Super+Shift+T` | Falar com a Tuna (responde em voz alta) |
| `Super+B` | Navegador |
| `Super+F` | Arquivos |
| `Super+N` | Central de notificações |
| `Super+S` | Ajustes |
| `Super+D` | Mostrar ou esconder o dock |
| `Super+Esc` | Menu de energia: bloquear, suspender, encerrar a sessão, reiniciar ou desligar (setas e Enter, ou as letras B, S, C, R, A; encerrar a sessão, reiniciar e desligar pedem confirmação) |
| `Super+L` | Bloquear a tela |
| `Super+W` | Escolher papel de parede (Ajustes, Papéis de parede) |
| `Super+Shift+S` | Captura de uma área |
| `Super+Q` | Fechar janela |
| `Super+Setas` | Navegar entre janelas |
| `Super+Ctrl+Setas` ou `Super+Ctrl+H/J/K/L` | Mover a janela |
| `Super+1…9` | Ir para uma área de trabalho |
| `Super+Ctrl+1…9` | Mandar a janela para uma área de trabalho |
| `Super+O` | Visão geral |
| `Super+M` / `Super+Shift+F` | Maximizar / tela cheia |
| `Super+R` | Mudar a largura da coluna |
| `Print` | Captura de tela |
| `Super+Shift+/` | Ver todos os atalhos |
| `Super+Shift+E` | Encerrar a sessão |

O cactus não sobrescreve a sua configuração: escreve os próprios arquivos e os inclui a partir da sua. Para aplicá-la de novo:

```bash
cactus setup
```

## Desenvolvimento

```bash
make build   # compila bin/cactus
make test
make lint
```

Para ver como fica o cactushell sem Quickshell nem Wayland:

```bash
make preview
```

`make docs` também gera as do instalador (`scripts/docs-shots.sh`: a TUI de verdade com suas cores, convertida para PNG com Playwright). O site da documentação é `docs/index.html` (GitHub Pages, a partir de `main` e da pasta `docs`).

Renderiza a barra, o dock, o launcher, as notificações, a tela de bloqueio e o painel de controle reais com Qt 6, com as partes do Quickshell simuladas (`shell/preview/mocks`), e salva as capturas dos dois estilos em `docs/capturas/`. Precisa do runtime QML do Qt 6 com QtQuick e o plugin de SVG (no Arch: `qt6-declarative qt6-svg`).

Para testar o instalador sem instalar nada, em qualquer distro:

```bash
go run ./cmd/cactus install --dry-run
```

## Estrutura

| Pasta | Conteúdo |
|---|---|
| `cmd/cactus` | CLI em Go |
| `internal/distro` | Detecção da distro |
| `internal/pkg` | Abstração do gerenciador de pacotes |
| `internal/privilege` | Execução com `pkexec` |
| `internal/wayland` | Verificação da sessão e flags para forçar Wayland |
| `internal/theme` | Modelo de temas: estilo mais paleta |
| `internal/pkgsearch` | Busca e instalação de pacotes (repositórios oficiais e AUR) |
| `internal/snapshot` | Snapshots com snapper: configuração, pre/post e desfazer |
| `internal/voice` | Voz da Tuna: gravação com detecção de silêncio, whisper.cpp e Piper |
| `internal/tuna` | Tuna: ferramentas, servidor MCP, prompt e backends (Claude Code e Ollama) |
| `internal/tui` | Instalador interativo (Bubble Tea) |
| `internal/catalog` | Opções do instalador e seus pacotes |
| `internal/plan` | Monta e executa a lista de pacotes |
| `internal/hardware` | Detecção da placa de vídeo |
| `internal/system` | Discos, UEFI, teclados, idiomas e fusos horários |
| `internal/archinstall` | Configuração para o archinstall |
| `internal/fresh` | Instalação limpa a partir do ISO |
| `internal/setup` | Configuração depois de instalar: shell, Wayland e tema |
| `shell/cactus` | cactushell (QML para Quickshell), embutida no binário |
| `shell/preview` | Pré-visualização do cactushell com Quickshell simulado (`make preview`) |
| `themes` | Estilos (`m3-expressive`, `pixel-art`) e paletas |
| `data/polkit` | Política do polkit para `cactus-helper` |
