# cactus

[Español](README.md) · [English](README.en.md) · [Português](README.pt.md) · **日本語**

既存のディストリビューションの上にインストールする、Linux 用のデスクトップレイヤーです。現在は Arch Linux と CachyOS に対応しています。

**すべての画面のスクリーンショット付きドキュメント:** https://oarpy.github.io/cactus/

次の 3 つで構成されています。

- **cactos**: インストーラーです。ディストリビューションを検出し、シェル、ブラウザー、ファイルマネージャー、追加機能を選ばせて、すべてインストールします。
- **cactushell**: Niri 上で動くデスクトップシェルです。ドック、ランチャー、通知、ロック画面、コントロールパネル（ディスプレイ、ネットワーク、Bluetooth、電源、クーラー、RGB）を備えています。
- **Tuna**: AI エージェントです。テキストでも音声でも話しかけられ、ローカルモデルと外部モデルのどちらも使え、システムを実際に操作します。

## ルール

- Wayland のみ。X11 は一切使いません。
- `sudo` は使いません。root が必要な処理は `pkexec` で権限を求めます。

## インストール

2 通りのインストール方法で同じコマンドを使います。ISO 上で動いているのか、インストール済みのシステム上なのかは `install.sh` が自分で判断します。

```bash
curl -fsSL https://oarpy.github.io/cactus/install.sh | bash
```

これはリポジトリの `install.sh` と同じもので、ドキュメントサイトで公開しています（`docs/install.sh`）。別のブランチを試す場合は、ブランチ名を 2 か所に指定します。URL（ダウンロードするスクリプト）と `CACTUS_REF`（スクリプトがクローンしてビルドするコード。あとで `cactus-continue` もこれを使います）です。

```bash
curl -fsSL https://raw.githubusercontent.com/oarpy/cactus/<rama>/install.sh | CACTUS_REF=<rama> bash
```

**アップデート:** cactus をインストール済みなら、インストーラーを再実行する必要はありません。`cactus update` が最新版を `~/.local/share/cactus` にダウンロードしてビルドし、バイナリを差し替え（ビルドに失敗した場合は動いていたものが残ります）、新しいバイナリで `cactus setup` を実行します。これでセッションを閉じずに新しいシェルに切り替わります。パスワードは求められません。`--greeter` を付けるとログイン画面にも反映します（こちらはパスワードが必要です）。`--ref <rama>` で別のブランチに更新できます。

```bash
cactus update
```

**インストール済みの Arch または CachyOS の上に入れる場合:** root や `sudo` ではなく、自分のユーザーで実行してください。root が必要な処理は `pkexec` で求めます。

**Arch または CachyOS の ISO からのクリーンインストール:** ISO のユーザーである root で、インターネットに接続した状態で実行してください。ISO に `archinstall` が入っていない場合（`cachyos-min-install` など）は自動でインストールします。インストーラーは言語、キーボード、タイムゾーン、ディスク、ホスト名、ユーザー名、パスワードを尋ね、`archinstall` を使って Arch を btrfs（スナップショット用のサブボリューム付き）、systemd-boot、NetworkManager でインストールします。UEFI マシンが必要です。ディスクを消去する前に、確認のため `erase` と入力する必要があります。archinstall が終わると、cactus はまだ ISO 上のまま新しいシステムの中で処理を続けます。AUR のパッケージをビルドしてインストールし、システムとユーザー（シェル、Niri、cactushell、テーマ、Tuna とその音声）を設定し、ログイン画面をあなたのテーマにします。すべて同じ進行状況画面の中で行います。そのため、再起動した時点ですべて準備ができています。自分のユーザーでログインすれば cactushell が起動します。セッションが開いていないとできないわずかな処理（ユーザーサービスや、アプリのダークモード）は、初回ログイン時に何も開かずに自動で完了します。この部分で何か失敗した場合（たとえばネット接続が切れた場合）は、従来どおり初回起動時に `cactus-continue` が残りを片付けます。CachyOS の ISO からは、公式インストーラーと同じく完全な CachyOS になります。CPU に合わせて最適化されたリポジトリ（x86-64-v3、v4、znver4）、キーリングとミラーリスト、ベースパッケージ、`linux-cachyos` カーネルが入ります。グラフィックドライバーは cactus が入れます（`chwd` は使いません。プロファイルによっては X11 のドライバーを入れてしまうためです）。

**インストール中は**、各コマンドの出力の代わりに、下から上へ色が付いていくサボテンと、進捗率、実行中の処理が表示されます（Omarchy と同じ方式です）。`d` キーで詳細の表示・非表示を切り替えられます。すべての出力は `~/.local/state/cactus/install.log` に残り、失敗した場合は最後の数行が表示されます。パスワードを求めるのは 1 回だけです。まず AUR のパッケージをユーザー権限でビルドし（makepkg）、そのあと 1 回の `pkexec` でまとめてインストールします。その時点で画面がパスワード入力を見えるようにします。`cactus install --verbose` を使うと、従来どおり出力をすべて表示します。

**シェル:** 選んだシェルが、その "oh my"、補完、cactus のプロンプト付きでログインシェルになります。

- **zsh**（デフォルト）: [oh-my-zsh](https://ohmyz.sh)（パッケージ `oh-my-zsh-git`）、入力中の候補表示（zsh-autosuggestions。右矢印キーで確定）、入力内容の色付け（zsh-syntax-highlighting）、追加の補完（zsh-completions）、メニュー付きの Tab 補完。
- **fish:** [oh-my-fish](https://github.com/oh-my-fish/oh-my-fish)。公式インストーラーと同じく `~/.local/share/omf` に入ります。補完と候補表示は fish に最初から入っています。
- **bash:** [oh-my-bash](https://ohmybash.github.io)（パッケージ `oh-my-bash-git`）と bash-completion（Tab でコマンド、オプション、ファイルを大文字・小文字を区別せずに補完します）。

プロンプトは oh-my-zsh の "ys" テーマに似ていますが、1 行にまとまっています: `# ana at cactus in ~/Proyectos/web on git:main o [17:26:39] $`。緑の "o" は git に未コミットの変更がないこと、赤の "x" は変更があることを示します。赤の `C:1` は直前のコマンドが失敗したことを表します。色はテーマのパレットに従います。`~/.zshrc` や `~/.bashrc` はそのまま残り、末尾に cactus の設定（`~/.config/cactus/shell`）を読み込む 1 行が追加されるだけです。その行より前に別の `ZSH_THEME` や `plugins` を書けば、そちらが優先されます。fish では `omf theme <nombre>` でテーマを変更できます。

**ファイルマネージャー:** [Ski](https://github.com/ilyamiro/Ski)（ilyamiro 作、Rust 製。デフォルト）、Nautilus、Thunar、Yazi から選べます。選んだものがフォルダーを開くのに使われ（`mimeapps.list`）、Ski の場合はアプリの「開く」「保存」ダイアログにも使われます（ポータル経由。`~/.config/xdg-desktop-portal/niri-portals.conf`）。Ski は AUR にないため、cactus が PKGBUILD（`packaging/ski-bin`）を同梱しています。リリースから公式バイナリをダウンロードし、SHA-256 チェックサムを検証して pacman でインストールします。Wayland 上では Wayland のライブラリだけを使います。

このモードを何も変更せずに確認するには:

```bash
go run ./cmd/cactus install --dry-run --fresh
```

## インストール後

インストーラーは root を使わずに次を自動で設定します。

- 選んだシェルをデフォルトに設定（root のステップで変更するので、別途パスワードは求めません）。
- アプリに Wayland を使わせるための環境変数（`~/.config/environment.d`）。
- VS Code と Brave 用の Wayland フラグ、ネイティブ Wayland モードで起動する Android Studio のショートカット。
- 選んだテーマとその色をターミナルに適用。フォントは JetBrains Mono（Nerd Fonts のアイコン付き）の 10 ポイントで、デザインどおり行間を広めにとります。Ghostty、foot、kitty、Alacritty のすべてが対象です。
- Niri: キーボード、ショートカット、スタイルに合わせた色と枠線（`~/.config/niri/cactus.kdl` に書き、あなたの `config.kdl` の末尾から読み込みます）。Niri 25.11 以降が必要です。

さらに、root 権限でパスワード入力 1 回のうちにログイン画面を設定します。

**ログイン画面:** cactus のもの（デフォルト）は、ロック画面と同じデザインで、あなたのスタイルとパレットで表示されます。時刻、ユーザーとその写真（`~/.face`）、パスワード欄、サスペンド・再起動・シャットダウンのボタンがあります。コンピューターに複数のユーザーがいる場合は矢印（またはキーボードの上下キー）で切り替えられ、最後にログインしたユーザーを覚えています。ログインすると Niri が起動します。内部では greetd が最小構成の Niri を起動し、その上で cactushell の画面を表示しています（`cactus greeter install` が `/usr/share/cactus/greeter` と `/etc/cactus/greeter` に配置します）。グラフィカルな画面が起動できなかった場合は、greetd がテキストモードの tuigreet を開くので、ログインできなくなることはありません。ログイン画面はシステム全体のものなので、テーマを変えても自動では変わりません。設定 → テーマで適用時に「ログイン画面」にチェックを入れる（パスワードが必要です）か、`cactus greeter update` を実行してください。tuigreet を選ぶことも、ログイン画面なしにすることもできます。

### 仮想マシンで試す

[docs/probar-en-vm.md](docs/probar-en-vm.md)（スペイン語）で、`scripts/cactus-vm.sh`（UEFI と 3D アクセラレーション付きの QEMU）を使って VM にクリーンインストールする方法と、確認すべき点を説明しています。別のブランチをインストールするには、`install.sh` に `CACTUS_REF=<rama>` を指定します。

### cactushell

[Quickshell](https://quickshell.org)（QML）で作ったデスクトップシェルです。現在の機能は次のとおりです。

- **スタイル:** Material 3 Expressive、Pixel Art、**Bento**（ダッシュボードのようにすべてタイルで構成）、**ネオブルータリズム**（太い枠線、くっきりした影、フラットな色。明るいパレット **Papel** と組み合わせます）。インストーラーか、設定 → テーマで選べます。
- **コントロールセンター**（`Super+A` またはバーのボタン）: タイル形式で、時刻と天気、Tuna、音楽、Wi-Fi、Bluetooth、おやすみモード、パフォーマンス、音量と明るさ、システム、ワークスペース、通知が並びます。
- **ライブ notch:** パネルを開いていないとき、notch には今起きていることが表示されます。Tuna が聞いている・考えている・答えている様子、ランチャーからのインストールの進捗、そして数秒間だけ再生が始まった曲です。
- **バー:** cactus のデザインどおり、左右にピル、中央に画面端に接する **notch** があり、時刻と天気を表示します。すべてをその中に収める **Notch のみ** モードもあります（2 本線のボタンで切り替えます）。notch にマウスを乗せると完全な日付が表示されます。時刻、音楽、システム、ネットワーク、Bluetooth、音量、ベルをクリックすると、**notch から展開** して、天気予報付きのカレンダー、プレーヤー、CPU・メモリ・温度・ディスクの使用状況、Wi-Fi ネットワーク、Bluetooth デバイス、サウンド、通知が表示されます。初期状態のモジュールは、ランチャー、Niri のワークスペース、メディア、時刻、天気（wttr.in から、IP アドレスに基づく）、通知、トレイ、システム、キーボード（クリックで配列を切り替え）、ネットワーク、Bluetooth、音量、バッテリー（ある場合）、レイアウト切り替え、電源、Tuna です。ほかにマイクと設定も追加できます。いくつかのモジュールには複数のデザインがあります（たとえばワークスペースはピル、数字、ドット）。ワークスペースを切り替えたときのエフェクトも選べます。**爆発**（火花と波紋）、**ゼリー**（マーカーが新しい位置まで伸び、着地すると揺れる）、**ジャンプ**（跳ねて、着地で土ぼこりが立つ）、**ポータル**（古いものが回転しながら消え、新しいものが渦から現れる）、またはなしです。バーは上か下に置け、ピル（モジュラー）か背景の帯（ソリッド）かを選べます。高さは 32〜64 px で好きに設定でき、マウスを画面端に持っていくまで隠しておくこともできます。
- **ドック:** インストーラーで選んだアプリと、開いているアプリが並び、実行中のものにはドットが付きます。クリックでアプリを起動するか、そのウィンドウを前面に出します。最後のボタンはランチャーを開きます。常に表示、**自動**（マウスを画面下端に持っていくと現れ、ウィンドウの領域を狭めません）、**非表示** から選べます。設定 → ドックで選択でき、`Super+D` でいつでも表示・非表示を切り替えられます。
- **アイコンとアニメーション:** アイコンは [Material Symbols](https://fonts.google.com/icons) です（Material 3 Expressive では丸み付き、Pixel Art では角張ったもの）。設定、ランチャー、通知、ドックはトランジション付きで出入りします。Material ではバウンド、Pixel Art ではコマ送りです。設定 → ドックでオフにできます。
- **ランチャー**（`Super+Space`）: アプリ（アクセント記号の有無を区別しません）や cactus のアクション（ロック、壁紙、電源、Tuna の音声、スナップショット）を検索し、入力した内容を Tuna に質問することもできます。**パッケージ** フィルターでは、Omarchy と同じように入力しながら公式リポジトリと AUR を検索し、Enter で選んだものをインストールします（pkexec を使用。AUR のものは paru か yay）。X11 のパッケージは表示されますがインストールはできません。Tab でフィルターを切り替え、矢印キーで移動、Enter で開き、Esc か外側をクリックで閉じます。マイクのボタンで Tuna に話しかけられます。

- **通知:** cactushell が通知サーバーです（mako や dunst は不要です）。新しい通知は右上に表示され、6 秒後（またはアプリの指定どおり）に自動で消えます。マウスを乗せている間は残り、緊急の通知は自動では消えません。通知はバーの中央から展開する **通知センター**（`Super+N` またはベル）に残ります。緊急のもの以外を静かにする **おやすみモード** と **すべて削除** があります。
- **ランチャーのパッケージ:** パッケージでは、各検索結果に **インストール** ボタンがあります。ターミナルを開かずにその場でインストールできます。ランチャーがパスワード（polkit のもの）を求め、進捗を表示します。
- **OSD:** 音量、明るさ、キーボード配列、Caps Lock を変更すると、画面下中央に小さな表示が出ます。
- **設定**（`Super+S`、バーのネットワークやバッテリー、またはランチャーから）: セクションとアイコンが並んだサイドバーと、検索欄（虫めがね、またはそのまま入力し始める）があります。
  - **ディスプレイ:** 明るさ（`brightnessctl`。モニターが対応している場合）と、モニターごとの解像度、リフレッシュレート、スケール、回転、もう一方のモニターとの位置関係、VRR（オフ、常時、ゲームのみ）、色深度（Niri のバージョンが対応している場合）、HDR 対応かどうか（EDID から読み取ります。Niri はまだ HDR を使いません）、オン・オフ。変更は `~/.config/niri/cactus-outputs.kdl` に保存され、再起動後も維持されます。画面が真っ暗になりうる変更（解像度、リフレッシュレート、スケール、回転、位置、オフ）は、「維持」を押さなければ 15 秒後に自動で元に戻ります。あなたの `config.kdl` がすでにそのモニターを設定している場合は警告が出ます。その場合はあなたの設定が優先されます。
  - **サウンド:** 音量、ミュート、使用するスピーカーとマイク（PipeWire）。
  - **ネットワーク:** Wi-Fi のオン・オフ、近くのネットワーク、接続（必要ならパスワードを尋ねます）、切断、削除。有線の状態（NetworkManager）。
  - **Bluetooth:** オン、検索、ペアリング、接続、削除。バッテリー残量を報告するデバイスはその残量も表示します（BlueZ）。
  - **電源:** 省電力、バランス、パフォーマンスのプロファイル（power-profiles-daemon。TLP や tuned を使っている場合は有効にしません）、バッテリー、自動ロックまでの分数。
  - **クーラー:** CPU、GPU、冷却液の温度と、ファンとその回転数。CoolerControl がある場合は、そのアプリで作ったモード（たとえば「静音」と「パフォーマンス」）をここから選べます。カーブは CoolerControl で編集します。ない場合はカーネルのセンサーを読み取ります。
  - **RGB:** OpenRGB のすべてのデバイスに対するエフェクト（固定、ブリージング、レインボー、オフ）と色。または **テーマに合わせる** を選ぶと、パレットのアクセントカラーを使います。選んだ設定はセッション開始時に再適用されます。
  - **バー:** デザインどおり 1 ページにまとまっています。**全体のデザイン**（フルバーか Notch のみか、モジュラーかソリッドか、中央の notch、マウスを乗せたときの展開、高さ、位置、自動で隠す）、実物のバーを使った **プレビュー**、**モジュールの配置**（ピルを含む 3 つのゾーン。モジュールは別の場所、別のピル、ゾーンの空き領域に **ドラッグ** でき、「追加」にドラッグすると取り除けます。またはクリックして ◀ 左、右 ▶、▲ 前へ、▼ 後ろへ、ピルから分離、削除 のボタンで動かせます）、そして各デザインのサンプルとオプション付きの **各モジュールのデザイン** です。
  - **ドック:** ドックの表示方法（常時、自動、非表示）、アイコンのサイズ、シェルでアニメーションを使うかどうか。
  - **テーマ**（外観と壁紙。`Super+W` で壁紙を直接開きます）: **スタイル**（Material 3 Expressive、Pixel Art、Bento、ネオブルータリズム）、**パレット**（Cactus noche、Desierto、Flor de tuna、Oasis、Cactus pixel、明るいパレットの Cactus día と Papel、そして壁紙から色を取り出す **Del fondo**）、**壁紙** を選びます。適用ボタンはなく、クリックした時点で反映されます。テーマを変えるとシェルと Niri（ウィンドウの枠線）がその場で変わり、「次にも適用」でチェックした内容に応じて、ターミナル（すでに開いているものも含む）と tmux、GTK アプリとブラウザー（ダーク・ライトモードとアクセントカラー）、RGB ライト、ログイン画面にも反映されます。ログイン画面は一度だけパスワードを求め（「許可」）、以降は自動でテーマに追従します。壁紙は cactus 独自の 2 種類（Formas と Desierto pixel）があり、パレットの色で描かれてパレットと一緒に変わります。加えて `~/Pictures/Wallpapers` の画像も使えます。
  - **言語:** スペイン語・英語・ポルトガル語・日本語から選べます。選ぶとすぐに反映され、再起動は不要です（バー、設定、ランチャー、通知、ロック画面、ログイン画面）。初期値は ISO からインストールしたときに選んだ言語、既存のシステムでは `LANG` の言語で、`~/.config/cactus/shell.json` の `language` に保存されます。インストーラー、ターミナルでの `cactus` のメッセージ、Tuna の返答も同じ言語になります（`CACTUS_LANG=ja` でコマンドごとに指定でき、`install.sh` にも効きます）。
- **パスワード入力:** cactushell が polkit エージェントです（polkit-kde-agent は不要です）。root 権限が必要な処理（`pkexec`、パッケージのインストール）があると、画面中央にカードが表示されます。デザインは [foo-shell](https://github.com/oarpy/foo-shell) のものを使っています。何を、どのユーザーとして求めているか、パスワード欄、キャンセルと許可のボタンがあります。Enter で許可、Esc でキャンセルします。外側をクリックしても閉じません。パスワードが違うと入力欄が赤くなって揺れ、その旨を表示します。パスワードは直接 polkit に渡され、保存されることも cactus を経由することもありません。シェルが動いている間は、`cactus install` もこのウィンドウでパスワードを求めます。シェルがない場合（たとえば初回起動時）はターミナルで求めます。
- **電源メニュー**（`Super+Esc`、バーの電源ボタン、またはランチャー）: 画面中央に 5 つの大きなボタンが表示され、ロック、サスペンド、ログアウト、再起動、シャットダウンを選べます。矢印キーと Enter、B・S・C・R・A のキー、またはマウスで操作します。ログアウト、再起動、シャットダウンには 2 回目の Enter かクリックが必要です。cactushell が動いていない場合、`cactus power-menu` はテキスト版のメニューを表示します。
- **ロック画面**（`Super+L` または `cactus lock`）: Wayland のロックプロトコル（swaylock と同じもの）を使うので、シェルが終了してもセッションはロックされたままです。時刻、日付、ユーザー（`~/.face` があれば写真も）、内容を伏せた未読通知の件数、バッテリー、サスペンド・再起動・シャットダウンのボタンを表示します（再起動とシャットダウンは 2 回目のクリックが必要です）。パスワードは PAM が検証します（`lock/pam/password.conf`、`pam_unix` のみ。現時点では指紋認証は未対応です）。10 分間操作がないと自動でロックします（動画再生中など、何かがそれを抑止している場合を除きます）。設定（電源）か、`~/.config/cactus/shell.json` の `lockAfterMinutes` で変更できます（0 で無効。`setup` はあなたの値を維持します）。電源メニューの「サスペンド」は、サスペンドする前にロックします。cactushell が動いていない場合、`cactus lock` は swaylock を使います。

シェルは `~/.config/cactus/theme.toml` のテーマ（スタイルとパレット）と `palette.json` の色に従い、ファイルが変わるとその場で切り替わります。`cactus setup` がシェルを `~/.config/quickshell/cactus` にインストールし（このフォルダーは `setup` のたびに作り直されます）、ドックのアプリを `~/.config/cactus/shell.json` に保存し、フォント（Roboto Flex、VT323、Press Start 2P。OFL ライセンス）とアイコン（Material Symbols。Apache 2.0 ライセンス）をダウンロードします。Niri は `qs -c cactus` でシェルを起動します。

### テーマと壁紙

```bash
cactus theme
```

```bash
cactus theme set --style pixel-art --palette oasis
```

```bash
cactus wallpaper list
```

`cactus theme set` はテーマを保存して適用します。`--terminal`、`--apps`、`--rgb`（`on` または `off`）で、ほかに何へ適用するかを選べます。`--palette fondo` は現在の壁紙から色を取り出します。このパレットの場合、`cactus wallpaper set` で壁紙を変えると色も変わります。`cactus setup` は選択済みのテーマを維持します。

### モニター

`cactus display` でモニターを表示します。`cactus display set DP-1 mode 2560x1440@143.998`（ほかに `scale`、`transform`、`vrr on|on-demand|off`、`bpc`、`position X,Y|auto`、`power on|off`）で変更して保存し、`cactus display reset DP-1` で Niri の自動判断に戻します。唯一オンになっているモニターはオフにできません。「ゲームのみ」は、Steam のゲームや gamescope が表示されているときに VRR を有効にします。

### クーラー、RGB、Facecam

インストーラーの **ハードウェア** で選ぶと、cactus がそのサービスを有効にします。

- **CoolerControl**（`coolercontrold`、公式リポジトリから）。バージョン 4 以降は読み取りだけでもパスワードが必要なため、`cactus setup` が初期パスワードで cactus 用のアクセストークンを作成し、`~/.config/cactus/coolercontrol.token` に保存します。パスワードをすでに変更している場合は、`cactus fans connect`（またはパネルの「アクセスを許可」）を実行して一度入力してください。`cactus fans` で温度とファンを表示し、`cactus fans mode Silencioso` でモードを有効にします。
- **OpenRGB**（デバイスを一度だけ検出するサービスと、マザーボードとメモリー用の `i2c-dev` モジュール付き）。`cactus rgb set static 9DD59A`、`cactus rgb set breathing FF6F91`、`cactus rgb set spectrum`、`cactus rgb set off`、`cactus rgb theme` でライトを変更し、選んだ設定を `~/.config/cactus/rgb.toml` に保存します。そのエフェクトに対応していないデバイスは警告を出し、そのままの状態を保ちます。
- **Elgato Facecam / Facecam 4K**（[facecam-vcam](https://github.com/oarpy/facecam-4k-elgato) を使用）。カメラの映像を仮想カメラ（`/dev/video10`、「Facecam Virtual」）にコピーし、ブラウザー、Zoom、OBS で使えるようにします。cactushell のトレイにアイコンも表示されます。公開されたバイナリーがないため、同じパスワード入力の中でソースコード（`packaging/facecam-vcam-git`）からビルドします。cactus は `rust` とお使いのカーネルのヘッダー（DKMS が `v4l2loopback` をビルドするため）をインストールし、あなたのユーザーとしてビルドしてパッケージをインストールし、もともと `rust` がなかった場合は削除します。そのあと `facecam-vcam.service`（ユーザーサービス）を有効にします。`facecam-vcam doctor` で診断結果を表示します。

### Tuna

Tuna は cactus のアシスタントです。スペイン語で頼むと、あなたのコンピューターでそれを実行します（アプリを開く、音量を変える、ウィンドウを動かす、パッケージをインストールする…）。

```bash
cactus tuna "che, abrime android studio"
cactus tuna            # 会話
```

`Super+T` でフローティングウィンドウとしても開けます。

**音声で:** `Ctrl+Space` か `Super+Shift+T`（または `cactus tuna voice`）で依頼を聞き取ります。黙ると録音を止め、whisper.cpp で文字起こしし、Tuna が Piper（リオプラテンセ方言の音声 `es_AR-daniela`）で声に出して答えます。音声はすべてあなたのマシン上で処理されます。`cactus setup` がモデル（約 530 MB）を `~/.local/share/cactus/voice` にダウンロードします。音声を試すには `cactus tuna say "hola"` を実行します。

**声を変える:** `cactus tuna voice list` で Piper のスペイン語音声を一覧表示し、`cactus tuna voice set es_MX-ald-medium` で変更します（なければダウンロードします）。話し方は `cactus tuna voice style --speed 1.15 --noise-scale 0.7 --noise-w 0.9` で調整できます（速度、抑揚、リズム。複数の話者を含む音声では `--speaker` で話者を選びます）。設定はすべて `tuna.toml`（`voice`、`voice_speed`、…）に保存され、自作の `.onnx` へのパスも指定できます。**Kokoro** の声（女性の `kokoro-dora`、男性の `kokoro-alex`、サンタクロースの低い声の `kokoro-santa`）もあります。ラプラタ方言ではなく中立的なスペイン語で、Piper より聞き取りやすい声です。選ぶと `voice set` が `uv` で `~/.local/share/cactus/voice/kokoro` に kokoro-onnx の Python 環境を作り、Kokoro-82M モデル（Apache 2.0、約 350 MB）をダウンロードします。グラフィックカードは不要で CPU で動きます。`style` のうち使われるのは `--speed` だけです。

**自分の声を学習させる**（あなた自身か、同意を得た人の声）:

```bash
cactus tuna voice record mi-voz   # 読み上げる文を表示する。Enter で録音開始、Enter で停止
cactus tuna voice train mi-voz    # その録音で Piper の音声をファインチューニングし、選択状態にする
```

`record` は前回の続きから再開します。50 文あれば学習でき、110 文すべてあるとより良くなります。`train` は足りないもの（git、uv、cmake、ninja）をインストールし、`~/.local/share/cactus/voice/train` に PyTorch 環境を作り（見つかった GPU 向け: `nvidia` ドライバーの NVIDIA、または ROCm の AMD。PyTorch が対応していない RX 6000 シリーズや内蔵 GPU も `HSA_OVERRIDE_GFX_VERSION` で使います。PyTorch が GPU を使えない場合は CPU に切り替えずに知らせます。`--cpu` を付けると CPU で学習します）、ベースとなる音声（`--base ald` または `davefx`、約 850 MB）をダウンロードして学習します（`--epochs 1000`。GPU があれば数時間、CPU では数日かかります）。Ctrl+C で中断した場合は、もう一度実行すれば続きから再開します。あるいは `cactus tuna voice export mi-voz` でその時点のものを使えます。開始前に録音を確認し（音声が少ない、音割れやほとんど聞こえないフレーズ、フレーズ間の音量差）、問題があれば続けるかどうか尋ねます。低い学習率（`--learning-rate`、既定値 5e-05）でファインチューニングします。Piper の既定値はゼロからの学習向けで、ファインチューニングでは声が歪みます。終了時には `val_mel` が最小のチェックポイントを書き出します。違和感があれば、`cactus tuna voice export mi-voz --list` で保存済みのものを確認し、`--epoch N` で別のものを書き出せます。最初からやり直すには（フレーズを録り直した後など）`--restart` を使います。その人の長い音声（講演や WhatsApp の音声メッセージなど。wav、mp3、ogg、m4a…）がすでにあるなら、`cactus tuna voice import mi-voz audio.wav` で無音部分を区切りにして文ごとに切り分け、それぞれを whisper で文字起こしし、データセットに追加します（`metadata.csv` を確認して、whisper の聞き間違いを直すのがおすすめです。10 分以上あると良い結果になります）。`--dataset <carpeta>` で自分の録音を渡すこともできます（`wavs/` と、`archivo.wav|texto` 形式の `metadata.csv` を含むフォルダー）。

**「Tuna」と呼びかける:** インストーラーでウェイクワードを選んだ場合、サービス（`cactus-tuna-listen`）がマイクを聞き、文が「Tuna」で始まると起動します（"Tuna, abrime Firefox"、"che, Tuna, ¿qué hora es?"）。「Tuna」とだけ言うとビープ音が鳴り、依頼を聞き取ります。ウェイクワードの検出には小さめの whisper モデル（`base`）を、依頼の文字起こしにはより精度の高いモデルを使います。`cactus tuna wake on|off` でオン・オフを切り替えます。

**画面上では:** Tuna には顔があります。あなたのテーマの色で描かれた、ピクセルアートのウチワサボテンの実（tuna）です。話しかけるとバーの notch が伸びて、聞いている様子（あなたの声に合わせて動く波形付き）、考えている様子（実行中の処理付き）、答えている様子を表示します。依頼によってシステムが root 権限で変更された場合、答えには **元に戻す** が付きます。その依頼の前の復元ポイントに、パスワード 1 回で戻します（`cactus tuna undo` やランチャーのアクションでも可能です）。ランチャーからの質問には、その場で答えます。

**画面ロック中は**、Tuna は質問（時刻、バッテリー、音量、再生中の音楽、接続の有無）に答え、マルチメディアキーと同じように音楽と音量を操作します。それ以外のことはしません。アプリを開いたり、コマンドを実行したり、ほかの設定を変えたりはしません。ロック中の依頼はそれぞれ保存されない新しい会話として始まるので、以前に頼んだ内容を誰かが聞き出すことはできません。

- `~/.config/cactus/tuna.toml`（`provider = "claude-code" | "ollama" | "auto"`）に応じて、Claude Code 経由で **あなたのサブスクリプション（Pro または Max）の Claude** か、Ollama の **ローカルモデル** を使います。`auto` では Claude を使い、利用できない場合（セッションがない、接続がない、プランの上限に達した）はローカルモデルに切り替えます。Claude の API は使いません。
- Claude を使う場合: `cactus setup` が Claude Code をインストールします。初回は `claude` を実行して、自分のアカウントでログインしてください。cactus はあなたの認証情報を見ません。
- ローカルモデルを使う場合: 初回に `ollama pull qwen3:8b` を実行します。
- root が必要な処理は pkexec で求めます。実行した内容はすべて `~/.local/state/cactus/tuna.log` に記録されます。

### コーディングエージェント

インストーラーの **コーディングエージェント** では、ターミナルからプログラミングやコンピューター操作を行う AI エージェントを 1 つ以上選べます。**Claude Code**、**Codex**、**Gemini CLI**、**OpenCode**、**Qwen Code**、**GitHub Copilot CLI**、**Kiro CLI** です。各アカウントへのログインはあなたが行います。cactus はあなたの認証情報を見ません。

各エージェントには、プロジェクトのルールと仕組みをもとに書かれた **cactus キット** がインストールされます。

- **オーケストレーター:** エージェントのグローバル指示ファイル（`~/.claude/CLAUDE.md`、`~/.codex/AGENTS.md`、`~/.gemini/GEMINI.md`、`~/.config/opencode/AGENTS.md`、`~/.qwen/QWEN.md`、`~/.copilot/copilot-instructions.md`、`~/.kiro/steering/cactus.md`）で、システムのこと（Wayland のみ、`sudo` ではなく `pkexec`、スナップショット、各設定の場所）と作業の進め方（思い出す、計画する、サブエージェントに任せる、検証する、学んだことを保存する）を伝えます。cactus は `cactus:begin`/`cactus:end` のマーカーで囲んだブロックを書きます。ブロックの外にあるあなたの記述には手を付けません。
- **サブエージェント:** `cactus-explorer`（何も変更せずに調査する）、`cactus-sysadmin`（パッケージ、サービス、root 権限。pkexec とスナップショットを使用）、`cactus-desktop`（Niri、cactushell、テーマ、モニター）、`cactus-packager`（PKGBUILD と AUR）、`cactus-reviewer`（終わる前にレビューする）。それぞれのエージェントの形式で入ります。
- **スキル**（Agent Skills のオープンな形式）: `cactus-system`、`cactus-niri`、`cactus-wayland`、`cactus-theming`、`cactus-shell-qml`、`cactus-packaging`、`cactus-hardware`、`cactus-memory`。
- **[Engram](https://github.com/Gentleman-Programming/engram) による永続メモリー**（Gentleman Programming 作）: `engram-bin` をインストールし、その MCP サーバーを各エージェントに登録します。これで、すべてのエージェントが学んだこと（決定事項、エラーの原因、あなたの好み）を `~/.engram` で共有します。すでに `engram` サーバーがある場合は変更しません。Tuna も Claude Code で答えるとき（`tuna.toml` で `memory = true`）にこれを使います。画面ロック中は使いません。

```bash
cactus agents              # どのエージェントがあり、キットとメモリーが入っているか
cactus agents apply        # インストール済みのエージェントにキットを入れる・更新する
cactus agents apply codex  # 1 つだけに適用
```

### スナップショット

ディスクが btrfs の場合（クリーンインストールではそうなります）、cactus は **snapper** を設定します。

- **snap-pac** がパッケージのインストールのたびに、前後でスナップショットを作成します。
- `cactus install` と、Tuna が root で実行する各コマンドは、2 つのスナップショットで挟まれます。
- 最新 10 件（と、手動で作ったものなど重要としてマークされた 5 件）が保存されます。

```bash
cactus snapshot list
cactus snapshot create "antes de tocar la red"
cactus snapshot undo 42
```

`undo` はそのスナップショットの変更を取り消します（"pre" の場合は、その直後に行われた変更だけを取り消します）。スナップショットの対象はシステムで、`/home` は含みません。

### tmux のショートカット

[Omarchy](https://github.com/basecamp/omarchy)（MIT ライセンス）のものを使っています。ステータスバー、枠線、選択範囲の色はテーマに従います。色は `~/.config/tmux/cactus-colors.conf` にあり、「ターミナル」にチェックを入れてテーマを適用すると、開いている tmux に何も閉じずに再読み込みされます。プレフィックスは `Ctrl+B` です（Omarchy の `Ctrl+Space` ではありません。cactus ではこのキーは Tuna に話しかけるためのものです）。

| ショートカット | 動作 |
|---|---|
| `Alt+Enter` / `Alt+Shift+Enter` | ペインを下 / 横に分割 |
| `Alt+Esc` | ペインを閉じる |
| `Ctrl+Alt+矢印` | ペイン間を移動 |
| `Ctrl+Alt+Shift+矢印` | ペインのサイズを変更 |
| `Alt+1…9` | ウィンドウに移動 |
| `Alt+左/右` | 前 / 次のウィンドウ |
| `Alt+Shift+左/右` | ウィンドウを移動 |
| `Alt+上/下` | 前 / 次のセッション |
| プレフィックス + `c` / `k` / `r` | 新しいウィンドウ / 閉じる / 名前を変更 |
| プレフィックス + `C` / `K` / `R` | 新しいセッション / 閉じる / 名前を変更 |
| プレフィックス + `q` | 設定を再読み込み |

### Niri のショートカット

ターミナル（Ghostty、Foot、Kitty、Alacritty）は画面中央にフローティングで開きます。`Super+V` でタイルに移し、もう一度押すとフローティングに戻ります。ワークスペースのタイルにウィンドウが 1 つしかないときは、中央に配置されます。

| ショートカット | 動作 |
|---|---|
| `Super+Enter` | tmux 付きのターミナル（常に `main` セッションに戻る）。フローティングで中央に表示 |
| `Super+V` | ウィンドウをフローティングからタイルへ、またはその逆へ |
| `Super` + ホイール上/下 | 前または次のワークスペース |
| `Super` + ホイール左右（または `Super+Shift` + ホイール） | 同じワークスペースの左または右のウィンドウ |
| `Super+Space` | ランチャー |
| `Super+T` | Tuna にテキストで話しかける |
| `Ctrl+Space` または `Super+Shift+T` | Tuna に声で話しかける（声で答えます） |
| `Super+B` | ブラウザー |
| `Super+F` | ファイル |
| `Super+N` | 通知センター |
| `Super+S` | 設定 |
| `Super+D` | ドックの表示・非表示 |
| `Super+Esc` | 電源メニュー: ロック、サスペンド、ログアウト、再起動、シャットダウン（矢印キーと Enter、または B・S・C・R・A のキー。ログアウト、再起動、シャットダウンは確認が必要） |
| `Super+L` | 画面をロック |
| `Super+W` | 壁紙を選ぶ（設定、壁紙） |
| `Super+Shift+S` | 範囲を指定してスクリーンショット |
| `Super+Q` | ウィンドウを閉じる |
| `Super+矢印` | ウィンドウ間を移動 |
| `Super+Ctrl+矢印` または `Super+Ctrl+H/J/K/L` | ウィンドウを移動 |
| `Super+1…9` | ワークスペースに移動 |
| `Super+Ctrl+1…9` | ウィンドウをワークスペースに送る |
| `Super+O` | オーバービュー |
| `Super+M` / `Super+Shift+F` | 最大化 / フルスクリーン |
| `Super+R` | 列の幅を変更 |
| `Print` | スクリーンショット |
| `Super+Shift+/` | すべてのショートカットを表示 |
| `Super+Shift+E` | ログアウト |

cactus はあなたの設定を上書きしません。独自のファイルを書き、それをあなたの設定から読み込みます。設定を再適用するには:

```bash
cactus setup
```

## 開発

```bash
make build   # bin/cactus をビルド
make test
make lint
```

Quickshell も Wayland もない環境で cactushell の見た目を確認するには:

```bash
make preview
```

`make docs` はさらにインストーラーのスクリーンショットも撮ります（`scripts/docs-shots.sh`: 実際の TUI をその色のまま、Playwright で PNG にします）。ドキュメントサイトは `docs/index.html` です（GitHub Pages、`main` ブランチの `docs` フォルダーから公開）。

`make preview` は、Quickshell の部分をモック（`shell/preview/mocks`）にして、実際のバー、ドック、ランチャー、通知、ロック画面、コントロールパネルを Qt 6 でレンダリングし、両方のスタイルのスクリーンショットを `docs/capturas/` に保存します。QtQuick と SVG プラグインを含む Qt 6 の QML ランタイムが必要です（Arch では `qt6-declarative qt6-svg`）。

何もインストールせずにインストーラーを試すには（どのディストリビューションでも可）:

```bash
go run ./cmd/cactus install --dry-run
```

## 構成

| フォルダー | 内容 |
|---|---|
| `cmd/cactus` | Go 製の CLI |
| `internal/distro` | ディストリビューションの検出 |
| `internal/pkg` | パッケージマネージャーの抽象化 |
| `internal/privilege` | `pkexec` による実行 |
| `internal/wayland` | セッションの確認と Wayland を強制するフラグ |
| `internal/theme` | テーマのモデル: スタイルとパレット |
| `internal/pkgsearch` | パッケージの検索とインストール（公式リポジトリと AUR） |
| `internal/snapshot` | snapper によるスナップショット: 設定、pre/post、取り消し |
| `internal/voice` | Tuna の音声: 無音検出付きの録音、whisper.cpp、Piper |
| `internal/tuna` | Tuna: ツール、MCP サーバー、プロンプト、バックエンド（Claude Code と Ollama） |
| `internal/tui` | 対話型インストーラー（Bubble Tea） |
| `internal/catalog` | インストーラーの選択肢とそのパッケージ |
| `internal/plan` | パッケージ一覧の作成と実行 |
| `internal/hardware` | グラフィックカードの検出 |
| `internal/system` | ディスク、UEFI、キーボード、言語、タイムゾーン |
| `internal/archinstall` | archinstall 用の設定 |
| `internal/fresh` | ISO からのクリーンインストール |
| `internal/setup` | インストール後の設定: シェル、Wayland、テーマ |
| `shell/cactus` | cactushell（Quickshell 用の QML）。バイナリに埋め込み |
| `shell/preview` | Quickshell をモックにした cactushell のプレビュー（`make preview`） |
| `themes` | スタイル（`m3-expressive`、`pixel-art`）とパレット |
| `data/polkit` | `cactus-helper` 用の polkit ポリシー |
