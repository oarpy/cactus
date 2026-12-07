package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/privilege"
	"github.com/oarpy/cactus/internal/setup"
	"github.com/oarpy/cactus/internal/tuna"
	"github.com/oarpy/cactus/internal/voice"
	"github.com/oarpy/cactus/packaging"
)

// voiceUsage es la ayuda de cactus tuna voice, en el idioma elegido.
func voiceUsage() string {
	return i18n.T(`Uso:
  cactus tuna voice list [--json]       Voces disponibles (* la que usa Tuna)
  cactus tuna voice set <voz>           Cambia la voz (la descarga si es del catálogo)
  cactus tuna voice style [opciones]    Velocidad, entonación, ritmo y locutor
      --speed 1.15  --noise-scale 0.7  --noise-w 0.9  --speaker 0  (0 o "" = lo de la voz)
  cactus tuna voice record <nombre>     Graba frases para entrenar una voz propia
  cactus tuna voice import <nombre> <audio>  Arma las grabaciones a partir de un audio largo
      (wav, mp3, ogg, m4a…): lo corta en frases y las transcribe con whisper
  cactus tuna voice train <nombre>      Entrena la voz con esas grabaciones y la usa
      --base ald|davefx  --epochs 1000  --batch-size 16  --dataset <carpeta>
      --learning-rate 5e-05  --restart (empieza de cero)  --cpu (sin placa de video)  --yes (sin preguntar)
  cactus tuna voice export <nombre>     Exporta el mejor checkpoint (o el que elijas) y lo usa
      --list  --epoch N  --last
  cactus tuna voice install-piper       Cambia Piper 1.2 (piper-tts-bin) por el 1.8 que lee las voces nuevas

Para escucharla: cactus tuna say "hola"`)
}

func tunaConfigPath() string { return filepath.Join(configDir(), "cactus", "tuna.toml") }

// runTunaVoice atiende `cactus tuna voice <subcomando>`.
func runTunaVoice(ctx context.Context, home string, args []string) error {
	switch args[0] {
	case "list":
		return voiceList(home, len(args) > 1 && args[1] == "--json")
	case "set":
		if len(args) != 2 {
			return i18n.New("uso: cactus tuna voice set <voz>")
		}
		return voiceSet(ctx, home, args[1])
	case "style":
		return voiceStyle(args[1:])
	case "record":
		if len(args) != 2 {
			return i18n.New("uso: cactus tuna voice record <nombre>")
		}
		return voiceRecord(ctx, home, args[1])
	case "import":
		return voiceImport(ctx, home, args[1:])
	case "train":
		return voiceTrain(ctx, home, args[1:])
	case "export":
		return voiceExport(ctx, home, args[1:])
	case "install-piper":
		return installPiper(ctx)
	case "help", "-h", "--help":
		fmt.Println(voiceUsage())
		return nil
	}
	return i18n.Errorf("no conozco %q\n%s", args[0], voiceUsage())
}

type voiceEntry struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Desc      string `json:"desc"`
	Installed bool   `json:"installed"`
	Current   bool   `json:"current"`
	Trained   bool   `json:"trained"`
}

func voiceEntries(home string) []voiceEntry {
	cfg := tuna.LoadConfig(tunaConfigPath())
	current := cfg.VoiceConfig(home).PiperVoice
	installed := map[string]bool{}
	for _, n := range voice.Installed(home) {
		installed[n] = true
	}
	var out []voiceEntry
	for _, v := range voice.Voices {
		p := voice.VoicePath(home, v.ID)
		ok := installed[v.ID] || v.Kokoro() && voice.KokoroReady(home)
		out = append(out, voiceEntry{ID: v.ID, Label: v.Label, Desc: v.Desc, Installed: ok, Current: p == current})
		delete(installed, v.ID)
	}
	for _, n := range voice.Installed(home) {
		if installed[n] {
			out = append(out, voiceEntry{ID: n, Label: n, Desc: i18n.M("Voz propia"), Installed: true, Trained: true, Current: voice.VoicePath(home, n) == current})
		}
	}
	if cfg.Voice != "" && strings.ContainsRune(cfg.Voice, '/') {
		_, err := os.Stat(current)
		out = append(out, voiceEntry{ID: cfg.Voice, Label: filepath.Base(cfg.Voice), Desc: i18n.M("Archivo propio"), Installed: err == nil, Current: true})
	}
	return out
}

func voiceList(home string, asJSON bool) error {
	list := voiceEntries(home)
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(list)
	}
	for _, v := range list {
		mark := " "
		if v.Current {
			mark = "*"
		}
		state := i18n.T("se descarga al elegirla")
		if v.Installed {
			state = i18n.T("descargada")
		}
		if v.Trained {
			state = i18n.T("entrenada")
		}
		fmt.Printf("%s %-24s %s · %s\n", mark, v.ID, i18n.T(v.Desc), state)
	}
	if runs := voice.Runs(home); len(runs) > 0 {
		fmt.Println("\n" + i18n.Tf("Entrenamientos empezados: %s", strings.Join(runs, ", ")))
	}
	return nil
}

// voiceSet cambia la voz en tuna.toml. Una del catálogo se descarga si
// falta (las de Kokoro instalan Kokoro); una entrenada o una ruta tienen
// que existir.
func voiceSet(ctx context.Context, home, name string) error {
	if v, ok := voice.FindVoice(name); ok && v.Kokoro() {
		if err := installMissing(ctx, os.Stdout, [][2]string{{"uv", "uv"}}); err != nil {
			return err
		}
		k := voice.KokoroSetup{Home: home, Out: os.Stdout, Exec: voice.ExecTo(os.Stdout), Download: setup.Download}
		if err := k.Install(ctx); err != nil {
			return i18n.Errorf("no se pudo instalar Kokoro: %w", err)
		}
		return useVoice(ctx, name)
	}
	if strings.HasPrefix(name, "~/") || strings.ContainsRune(name, '/') {
		abs, err := filepath.Abs(voice.VoicePath(home, name))
		if err != nil {
			return err
		}
		name = abs
	}
	got, err := setup.DownloadVoice(ctx, home, name)
	if err != nil {
		return err
	}
	for _, f := range got {
		fmt.Println(i18n.Tf("Descargado %s", f))
	}
	p := voice.VoicePath(home, name)
	for _, f := range []string{p, p + ".json"} {
		if _, err := os.Stat(f); err != nil {
			return i18n.Errorf("no está %s: mirá las voces con cactus tuna voice list", f)
		}
	}
	if err := ensurePiper(ctx); err != nil {
		return err
	}
	return useVoice(ctx, name)
}

// useVoice deja la voz elegida en tuna.toml y reinicia la escucha.
func useVoice(ctx context.Context, name string) error {
	if err := tuna.SetConfigValue(tunaConfigPath(), "voice", name); err != nil {
		return err
	}
	fmt.Println(i18n.Tf("Tuna ahora habla con la voz %s", name))
	restartListener(ctx)
	return nil
}

// restartListener reinicia la escucha de "Tuna" (si está corriendo) para
// que tome la voz nueva.
func restartListener(ctx context.Context) {
	_ = exec.CommandContext(ctx, "systemctl", "--user", "try-restart", setup.WakeUnitName).Run()
}

func voiceStyle(args []string) error {
	fs := flag.NewFlagSet("style", flag.ContinueOnError)
	speed := fs.String("speed", "", i18n.T("velocidad (1 normal)"))
	noise := fs.String("noise-scale", "", i18n.T("entonación"))
	noiseW := fs.String("noise-w", "", i18n.T("ritmo"))
	speaker := fs.String("speaker", "", i18n.T("locutor"))
	if err := fs.Parse(args); err != nil {
		return err
	}
	changed := false
	setNum := func(key, v string, max float64) error {
		if v == "" {
			return nil
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 || f > max {
			return i18n.Errorf("%s tiene que ser un número entre 0 y %g", key, max)
		}
		changed = true
		return tuna.SetConfigValue(tunaConfigPath(), key, strconv.FormatFloat(f, 'f', -1, 64))
	}
	for _, kv := range []struct {
		key, v string
		max    float64
	}{{"voice_speed", *speed, 3}, {"voice_noise_scale", *noise, 2}, {"voice_noise_w", *noiseW, 2}} {
		if err := setNum(kv.key, kv.v, kv.max); err != nil {
			return err
		}
	}
	if isSet(fs, "speaker") {
		if _, err := strconv.Atoi(*speaker); *speaker != "" && err != nil {
			return i18n.New("--speaker es el número del locutor (vacío: el de la voz)")
		}
		changed = true
		if err := tuna.SetConfigValue(tunaConfigPath(), "voice_speaker", *speaker); err != nil {
			return err
		}
	}
	if !changed {
		return i18n.New("decime qué cambiar, por ejemplo: cactus tuna voice style --speed 1.15")
	}
	c := tuna.LoadConfig(tunaConfigPath())
	fmt.Println(i18n.Tf("Velocidad %g · entonación %s · ritmo %s · locutor %s", c.VoiceSpeed, orModel(c.VoiceNoiseScale), orModel(c.VoiceNoiseW), orDefault(c.VoiceSpeaker)))
	fmt.Println(i18n.T(`Probala con: cactus tuna say "hola, ¿cómo va?"`))
	restartListener(context.Background())
	return nil
}

func isSet(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	return set
}

func orModel(f float64) string {
	if f == 0 {
		return i18n.T("la de la voz")
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func orDefault(s string) string {
	if s == "" {
		return i18n.T("el de la voz")
	}
	return s
}

func voiceRecord(ctx context.Context, home, name string) error {
	if err := voice.CheckName(name); err != nil {
		return err
	}
	ds := voice.Dataset{Dir: filepath.Join(voice.DatasetsDir(home), name)}
	fmt.Print(i18n.Tf(`Vas a grabar frases para la voz %q (%d en total; con %d alcanza para empezar).
Grabá tu propia voz o la de alguien que esté de acuerdo: el modelo va a
poder decir cualquier cosa con esa voz.
Consejos: un lugar sin eco ni ruido, siempre a la misma distancia del
micrófono y con tu tono natural. Si te equivocás, repetila.
`, name, len(voice.Phrases()), voice.MinClips))
	return voice.NewRecorder(ds, os.Stdin, os.Stdout).Run(ctx)
}

// installMissing instala con pkexec los paquetes de los programas que
// falten (programa → paquete).
func installMissing(ctx context.Context, out io.Writer, tools [][2]string) error {
	var missing []string
	for _, t := range tools {
		if _, err := exec.LookPath(t[0]); err != nil {
			missing = append(missing, t[1])
		}
	}
	if len(missing) == 0 {
		return nil
	}
	fmt.Fprintln(out, i18n.Tf("Instalando lo que hace falta: %s", strings.Join(missing, " ")))
	if err := privilege.Run(ctx, "pacman", append([]string{"-S", "--needed", "--noconfirm"}, missing...)...); err != nil {
		return i18n.Errorf("no se pudo instalar %s: %w", strings.Join(missing, " "), err)
	}
	return nil
}

// voiceImport arma (o suma a) el dataset de una voz desde un audio largo.
func voiceImport(ctx context.Context, home string, args []string) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	yes := fs.Bool("yes", false, i18n.T("no preguntar por el permiso de la persona"))
	var pos []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return err
		}
		if fs.NArg() == 0 {
			break
		}
		pos = append(pos, fs.Arg(0))
		args = fs.Args()[1:]
	}
	if len(pos) != 2 {
		return i18n.New("uso: cactus tuna voice import <nombre> <audio> [--yes]")
	}
	name, audio := pos[0], pos[1]
	if err := voice.CheckName(name); err != nil {
		return err
	}
	if _, err := os.Stat(audio); err != nil {
		return i18n.Errorf("no encuentro el audio: %w", err)
	}
	if !*yes && !askYes(i18n.T("La voz entrenada va a poder decir cualquier cosa con la voz de esa persona.\n¿La persona que habla en el audio está de acuerdo? [s/N] ")) {
		return i18n.New("solo se importan grabaciones propias o de alguien que esté de acuerdo")
	}
	if err := installMissing(ctx, os.Stdout, [][2]string{{"ffmpeg", "ffmpeg"}, {"whisper-cli", "whisper-cpp"}}); err != nil {
		return err
	}
	cfg := voice.DefaultConfig(home)
	if _, err := os.Stat(cfg.WhisperModel); err != nil {
		if err := setup.Download(ctx, voice.WhisperModelURL, cfg.WhisperModel); err != nil {
			return i18n.Errorf("no se pudo bajar el modelo de whisper: %w", err)
		}
	}
	ds := voice.Dataset{Dir: filepath.Join(voice.DatasetsDir(home), name)}
	res, err := voice.NewImporter(ds, cfg, os.Stdout).Import(ctx, audio)
	if err != nil {
		return err
	}
	n, dur, err := ds.Check()
	if err != nil {
		return err
	}
	fmt.Println("\n" + i18n.Tf("Sumé %d frases (%s); descarté %d. El dataset tiene %d frases (%s) en %s.",
		res.Clips, res.Dur.Round(time.Second), res.Skipped, n, dur.Round(time.Second), ds.Dir))
	fmt.Println(i18n.T("Revisá metadata.csv: si whisper escribió mal alguna palabra, corregila ahí (o borrá la línea)."))
	switch {
	case n < voice.MinClips:
		fmt.Println(i18n.Tf("Hacen falta al menos %d frases para entrenar: sumá otro audio o grabá con cactus tuna voice record %s", voice.MinClips, name))
	case dur < 10*time.Minute:
		fmt.Println(i18n.Tf("Con menos de 10 minutos la voz puede sonar rara; con más audio sale mejor. Para entrenar igual: cactus tuna voice train %s", name))
	default:
		fmt.Println(i18n.Tf("Listo para entrenar: cactus tuna voice train %s", name))
	}
	return nil
}

func newTrainer(home, name string, out io.Writer) *voice.Trainer {
	return &voice.Trainer{
		Home: home, Name: name, Out: out,
		Base: voice.Bases[0], Epochs: 1000, BatchSize: 16,
		Dataset:  voice.Dataset{Dir: filepath.Join(voice.DatasetsDir(home), name)},
		Exec:     voice.ExecTo(out),
		Download: setup.Download,
	}
}

func trainLog(home string) (io.Writer, func(), error) {
	path := filepath.Join(home, ".local", "state", "cactus", "voice-train.log")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, err
	}
	fmt.Println("\x1b[2m" + i18n.Tf("Registro en %s", path) + "\x1b[0m")
	return io.MultiWriter(os.Stdout, f), func() { f.Close() }, nil
}

// askYes hace una pregunta y dice si la respuesta fue que sí.
func askYes(q string) bool {
	fmt.Print(q)
	var a string
	fmt.Scanln(&a)
	// Sí en los idiomas de cactus (la pregunta puede decir [y/N]).
	switch strings.ToLower(strings.TrimSpace(a)) {
	case "s", "si", "sí", "sim", "y", "yes", "はい":
		return true
	}
	return false
}

func voiceTrain(ctx context.Context, home string, args []string) error {
	fs := flag.NewFlagSet("train", flag.ContinueOnError)
	base := fs.String("base", voice.Bases[0].ID, i18n.T("voz de partida (ald o davefx)"))
	epochs := fs.Int("epochs", 1000, i18n.T("vueltas sobre las grabaciones"))
	batch := fs.Int("batch-size", 16, i18n.T("frases por paso (bajalo si falta memoria de video)"))
	dataset := fs.String("dataset", "", i18n.T("carpeta con wavs/ y metadata.csv (por defecto, la de cactus tuna voice record)"))
	lr := fs.Float64("learning-rate", 0, i18n.Tf("ritmo de aprendizaje (por defecto %g; más alto aprende más rápido pero puede distorsionar la voz)", voice.DefaultLearningRate))
	restart := fs.Bool("restart", false, i18n.T("empieza el entrenamiento de cero (las grabaciones quedan)"))
	cpu := fs.Bool("cpu", false, i18n.T("entrena en el procesador aunque haya placa de video"))
	yes := fs.Bool("yes", false, i18n.T("entrena aunque la revisión de las grabaciones encuentre problemas"))
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return i18n.New("uso: cactus tuna voice train <nombre> [--base ald|davefx] [--epochs N] [--batch-size N] [--dataset carpeta] [--learning-rate X] [--restart] [--cpu] [--yes]")
	}
	name := args[0]
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if err := voice.CheckName(name); err != nil {
		return err
	}
	out, done, err := trainLog(home)
	if err != nil {
		return err
	}
	defer done()
	t := newTrainer(home, name, out)
	b, ok := voice.FindBase(*base)
	if !ok {
		return i18n.Errorf("no conozco la base %q: usá ald o davefx", *base)
	}
	t.Base = b
	if *epochs < 10 || *batch < 1 {
		return i18n.New("--epochs tiene que ser 10 o más y --batch-size 1 o más")
	}
	if *lr < 0 || *lr > 1e-3 {
		return i18n.New("--learning-rate tiene que ser mayor que 0 y no más de 0.001")
	}
	t.LearningRate = *lr
	// Se valida y guarda cada 10 vueltas: así la última siempre queda guardada.
	t.Epochs, t.BatchSize = (*epochs+9)/10*10, *batch
	if *dataset != "" {
		abs, err := filepath.Abs(*dataset)
		if err != nil {
			return err
		}
		t.Dataset = voice.Dataset{Dir: abs}
	}
	n, dur, err := t.Dataset.Check()
	if err != nil {
		return err
	}
	if n < voice.MinClips {
		return i18n.Errorf("hay %d frases en %s y hacen falta al menos %d: grabá más con cactus tuna voice record %s", n, t.Dataset.Dir, voice.MinClips, name)
	}
	if *restart && t.LastCheckpoint() != "" {
		fmt.Fprintln(out, i18n.Tf("Empiezo de cero: borro el entrenamiento anterior de %s.", name))
		if err := t.Restart(); err != nil {
			return err
		}
	}
	// Las grabaciones se revisan al empezar; al seguir ya se decidió.
	if t.LastCheckpoint() == "" {
		audit, err := t.Dataset.Audit()
		if err != nil {
			return err
		}
		if warns := audit.Warnings(); len(warns) > 0 {
			fmt.Fprintln(out, i18n.T("Revisé las grabaciones:"))
			for _, w := range warns {
				fmt.Fprintln(out, "  ⚠ "+w)
			}
			if !*yes && !askYes(i18n.T("Entrenar lleva horas y con estos problemas la voz puede salir distorsionada. ¿Entrenar igual? [s/N] ")) {
				return i18n.New("entrenamiento cancelado: arreglá las grabaciones y volvé a correrlo")
			}
		}
	}
	fmt.Fprintln(out, i18n.Tf("%d frases (%s) · base %s · %d vueltas · lotes de %d", n, dur.Round(1e9), i18n.T(b.Label), t.Epochs, t.BatchSize))
	gpu, unsupported := voice.DetectGPU("/")
	switch {
	case *cpu:
		fmt.Fprintln(out, i18n.T("Entreno en el procesador (--cpu): puede tardar días; podés cortar con Ctrl+C y seguir después."))
	case gpu.OK():
		t.GPU = gpu
		fmt.Fprintln(out, i18n.Tf("Entreno con la placa de video: %s", gpu.Name))
		if gpu.Override != "" {
			fmt.Fprintln(out, i18n.Tf("PyTorch no trae %s: uso el código de %s (HSA_OVERRIDE_GFX_VERSION=%s), como se hace con estas placas.", gpu.Arch, gpu.UVArch, gpu.Override))
		}
	case unsupported != "":
		fmt.Fprintln(out, i18n.Tf("Aviso: PyTorch no tiene versión para tu placa (%s), así que entreno en el procesador. Puede tardar días; podés cortar con Ctrl+C y seguir después.", unsupported))
	default:
		fmt.Fprintln(out, i18n.T("Aviso: no encontré una placa NVIDIA (con el driver nvidia) ni AMD con ROCm. En el procesador puede tardar días; podés cortar con Ctrl+C y seguir después."))
	}

	if err := installMissing(ctx, out, voice.TrainTools); err != nil {
		return err
	}
	if err := t.Setup(ctx); err != nil {
		return err
	}
	if err := t.CheckGPU(ctx); err != nil {
		return err
	}
	if err := t.FetchBase(ctx); err != nil {
		return err
	}
	if err := t.Train(ctx); err != nil {
		if ctx.Err() != nil || t.LastCheckpoint() != "" {
			fmt.Fprint(out, "\n"+i18n.Tf("El entrenamiento se cortó. Para seguir: cactus tuna voice train %s\nPara usar lo que hay: cactus tuna voice export %s", name, name)+"\n")
		}
		return err
	}
	return finishVoice(ctx, home, t)
}

func voiceExport(ctx context.Context, home string, args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	list := fs.Bool("list", false, i18n.T("muestra los checkpoints guardados"))
	epoch := fs.Int("epoch", -1, i18n.T("exporta el checkpoint de esa vuelta"))
	last := fs.Bool("last", false, i18n.T("exporta el último checkpoint"))
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return i18n.New("uso: cactus tuna voice export <nombre> [--list | --epoch N | --last]")
	}
	name := args[0]
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if err := voice.CheckName(name); err != nil {
		return err
	}
	t := newTrainer(home, name, os.Stdout)
	if *list {
		return listCheckpoints(t)
	}
	var ckpt voice.Checkpoint
	var ok bool
	switch {
	case *last && *epoch >= 0:
		return i18n.New("elegí --epoch o --last, no los dos")
	case *last:
		ckpt.Path, ckpt.Epoch, ckpt.ValMel = t.LastCheckpoint(), -1, -1
		ok = ckpt.Path != ""
	case *epoch >= 0:
		if ckpt, ok = t.CheckpointAt(*epoch); !ok {
			listCheckpoints(t)
			return i18n.Errorf("no hay un checkpoint de la vuelta %d", *epoch)
		}
	default:
		ckpt, ok = t.BestCheckpoint()
	}
	if !ok {
		return i18n.New("la corrida no dejó ningún checkpoint")
	}
	return exportVoice(ctx, t, ckpt)
}

// listCheckpoints muestra los checkpoints de la corrida.
func listCheckpoints(t *voice.Trainer) error {
	cks := t.Checkpoints()
	if len(cks) == 0 {
		return i18n.New("la corrida no dejó ningún checkpoint")
	}
	best, _ := t.BestCheckpoint()
	for _, c := range cks {
		mark := "  "
		if c.Path == best.Path {
			mark = "* "
		}
		if c.Last() {
			fmt.Println(mark + i18n.T("último (--last)"))
		} else {
			fmt.Println(mark + i18n.Tf("vuelta %d · val_mel %.4f (--epoch %d)", c.Epoch, c.ValMel, c.Epoch))
		}
	}
	fmt.Println(i18n.T("* el que se exporta por defecto: menor val_mel (lo que menos se aleja de tus grabaciones). Si suena raro, probá otro."))
	return nil
}

// finishVoice exporta el mejor checkpoint al terminar de entrenar.
func finishVoice(ctx context.Context, home string, t *voice.Trainer) error {
	ckpt, ok := t.BestCheckpoint()
	if !ok {
		return i18n.New("la corrida no dejó ningún checkpoint")
	}
	if err := exportVoice(ctx, t, ckpt); err != nil {
		return err
	}
	fmt.Fprintln(t.Out, i18n.Tf("Si suena raro, probá otro checkpoint: cactus tuna voice export %s --list", t.Name))
	return nil
}

// exportVoice exporta un checkpoint y deja la voz elegida.
func exportVoice(ctx context.Context, t *voice.Trainer, ckpt voice.Checkpoint) error {
	if ckpt.Last() {
		fmt.Fprintln(t.Out, i18n.T("Exporto el último checkpoint."))
	} else {
		fmt.Fprintln(t.Out, i18n.Tf("Exporto el checkpoint de la vuelta %d (val_mel %.4f).", ckpt.Epoch, ckpt.ValMel))
	}
	onnx, err := t.Export(ctx, ckpt.Path)
	if err != nil {
		return err
	}
	fmt.Fprintln(t.Out, i18n.Tf("Voz lista en %s", onnx))
	if err := ensurePiper(ctx); err != nil {
		return err
	}
	if err := tuna.SetConfigValue(tunaConfigPath(), "voice", t.Name); err != nil {
		return err
	}
	restartListener(ctx)
	fmt.Fprintln(t.Out, i18n.Tf("Tuna ahora habla con la voz %s. Probala con: cactus tuna say \"hola, ¿cómo va?\"", t.Name))
	return nil
}

// oldPiper dice si está Piper 1.2 (piper-tts-bin): no lee las voces
// nuevas del catálogo ni las entrenadas con Piper 1.8, que usan fonemas de
// más de un carácter.
func oldPiper() bool { return exec.Command("pacman", "-Q", "piper-tts-bin").Run() == nil }

// ensurePiper cambia Piper 1.2 por el 1.8 si hace falta.
func ensurePiper(ctx context.Context) error {
	if !oldPiper() {
		return nil
	}
	fmt.Println(i18n.T("Tenés Piper 1.2 (piper-tts-bin), que no lee esta voz: lo cambio por Piper 1.8."))
	return installPiper(ctx)
}

// installPiper compila el paquete propio piper-tts-whl e instala, con un
// solo pkexec, sacando piper-tts-bin si está (lo mismo que cactus install).
func installPiper(ctx context.Context) error {
	pkgbuild, err := packaging.PKGBUILD("piper-tts-whl")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "cactus-piper-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	fmt.Println(i18n.T("Armando el paquete de Piper 1.8…"))
	files, err := plan.BuildPackage(ctx, os.Stdout, filepath.Join(dir, "piper-tts-whl"), "piper-tts-whl", pkgbuild)
	if err != nil {
		return i18n.Errorf("no se pudo armar piper-tts-whl: %w", err)
	}
	script := plan.Plan{Replace: []string{"piper-tts-bin"}}.RootScript("", files)
	if err := privilege.RunScript(ctx, script); err != nil {
		return i18n.Errorf("no se pudo instalar Piper 1.8: %w", err)
	}
	fmt.Println(i18n.T("Piper 1.8 instalado."))
	return nil
}
