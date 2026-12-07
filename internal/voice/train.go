package voice

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Entrenar una voz propia: afina (fine-tuning) una voz "medium" de Piper con
// grabaciones de una persona, con el código de entrenamiento de piper1-gpl.
// Todo queda en TrainDir y corre como usuario: un entorno de Python con
// PyTorch armado con uv, que elige solo CUDA, ROCm o CPU.

// PiperVersion fija la versión del entrenamiento: la misma que el Piper que
// habla (paquete piper-tts-whl), para que las voces suenen igual que al
// entrenarlas.
const (
	PiperVersion = "1.8.0"
	// trainPython es la versión de Python del entorno: la que soportan
	// piper1-gpl y todas sus dependencias, aunque Arch tenga una más nueva.
	trainPython = "3.12"
	// espeakVoice es la fonetización: castellano de América Latina.
	espeakVoice = "es-419"
)

// El wheel de PyPI trae el código de entrenamiento y espeak-ng ya
// compilado, pero no la extensión monotonic_align (Cython, chiquita): se
// baja su fuente de la misma versión, se verifica y se compila aparte.
// Instalar desde el código (pip install -e) compila espeak-ng con cmake y
// lo clona de GitHub en pleno build: falla fácil y no hace falta.
const coreURL = "https://raw.githubusercontent.com/OHF-Voice/piper1-gpl/v" + PiperVersion + "/src/piper/train/vits/monotonic_align/core.pyx"

var coreSHA256 = "8640b303683823a4a1259179547ef476999b1cbb2e46ff656b970763cfbc1157"

// Base es un checkpoint de Piper desde el que se afina. Tiene que ser
// "medium" (22050 Hz) y conviene que sea del mismo idioma.
type Base struct {
	ID    string
	Label string
	URL   string
}

const checkpointsBase = "https://huggingface.co/datasets/rhasspy/piper-checkpoints/resolve/main/"

// Bases son los checkpoints en castellano (unos 850 MB cada uno). Los dos
// se entrenaron con MRD, así que se afina con MRD también.
var Bases = []Base{
	{ID: "ald", Label: i18n.M("Ald (hombre, mexicano)"), URL: checkpointsBase + "es/es_MX/ald/medium/epoch=3799-step=114000.ckpt"},
	{ID: "davefx", Label: i18n.M("Dave (hombre, España)"), URL: checkpointsBase + "es/es_ES/davefx/medium/epoch=1999-step=92000.ckpt"},
}

// FindBase busca un checkpoint por ID.
func FindBase(id string) (Base, bool) {
	for _, b := range Bases {
		if b.ID == id {
			return b, true
		}
	}
	return Base{}, false
}

// TrainDir es donde vive el entorno de entrenamiento y cada corrida.
func TrainDir(home string) string { return filepath.Join(Dir(home), "train") }

// TrainTools son los programas que hacen falta, con su paquete de Arch.
var TrainTools = [][2]string{{"uv", "uv"}, {"gcc", "base-devel"}}

// DefaultLearningRate es el ritmo de aprendizaje del generador al afinar
// (el del discriminador es la mitad, la misma proporción que usa Piper).
// Piper arranca en 2e-4, que sirve para entrenar desde cero, pero al afinar
// es demasiado: las bases terminaron su entrenamiento en 1e-5, el
// warmstart arranca el optimizador sin historia y Piper 1.8 nunca baja el
// ritmo (entrena con optimización manual y no llama a los schedulers). Con
// 2e-4 durante todas las vueltas la voz salía distorsionada.
const DefaultLearningRate = 5e-5

// Trainer prepara el entorno, entrena y exporta una voz.
type Trainer struct {
	Home      string
	Name      string  // nombre de la voz (CheckName)
	Dataset   Dataset // grabaciones
	Base      Base
	Epochs    int // vueltas sobre el dataset
	BatchSize int
	// LearningRate es el del generador; 0 = DefaultLearningRate al
	// empezar, o el de la corrida al seguir.
	LearningRate float64
	// GPU es la placa con la que se entrena (DetectGPU); sin Kind, el
	// procesador.
	GPU GPU
	Out io.Writer
	// Exec corre un programa en dir mostrando su salida. Download baja un
	// archivo. Se reemplazan en los tests.
	Exec     func(ctx context.Context, dir string, name string, args ...string) error
	Download func(ctx context.Context, url, dst string) error
}

func (t *Trainer) env() string    { return filepath.Join(TrainDir(t.Home), "env") }
func (t *Trainer) python() string { return filepath.Join(t.env(), "bin", "python") }

// monoDir es donde Python busca monotonic_align dentro del paquete piper.
func (t *Trainer) monoDir() string {
	return filepath.Join(t.env(), "lib", "python"+trainPython, "site-packages", "piper", "train", "vits", "monotonic_align")
}

// RunDir es la carpeta de la corrida: caché, config y checkpoints.
func (t *Trainer) RunDir() string { return filepath.Join(TrainDir(t.Home), "runs", t.Name) }

func (t *Trainer) baseCkpt() string {
	return filepath.Join(TrainDir(t.Home), "base", t.Base.ID+".ckpt")
}

func (t *Trainer) step(msg string) { fmt.Fprintln(t.Out, "\x1b[1m› "+msg+"\x1b[0m") }

// run corre un programa con variables de entorno de más (con env, para que
// Exec no tenga que saber de variables).
func (t *Trainer) run(ctx context.Context, dir string, env []string, name string, args ...string) error {
	if len(env) == 0 {
		return t.Exec(ctx, dir, name, args...)
	}
	return t.Exec(ctx, dir, "env", append(append(env, name), args...)...)
}

// readyMark dice que el entorno quedó armado para esa versión.
func (t *Trainer) readyMark() string { return filepath.Join(t.env(), ".cactus-ready") }

// Setup arma el entorno de Python con piper-tts[train] desde el wheel
// oficial, con PyTorch para la placa de video (GPU), y compila
// monotonic_align. Si ya estaba listo para PiperVersion y esa placa, no
// hace nada; si cambió la placa (o el entorno es de antes de que cactus la
// anotara), reinstala PyTorch.
func (t *Trainer) Setup(ctx context.Context) error {
	ready := "piper-tts " + PiperVersion + " torch=" + t.GPU.Backend()
	prev, err := os.ReadFile(t.readyMark())
	if err == nil && strings.TrimSpace(string(prev)) == ready {
		return nil
	}
	dir := TrainDir(t.Home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	device := i18n.T("el procesador")
	if t.GPU.OK() {
		device = t.GPU.Name
	}
	t.step(i18n.Tf("Armando el entorno de Python %s con PyTorch para %s (varios GB; tarda la primera vez)", trainPython, device))
	if err := t.Exec(ctx, dir, "uv", "venv", "--allow-existing", "--python", trainPython, t.env()); err != nil {
		return fmt.Errorf("uv venv: %w", err)
	}
	// --torch-backend: CUDA con NVIDIA y ROCm con AMD (uv elige la versión
	// según el driver o la arquitectura), si no CPU.
	// --only-binary: piper-tts siempre del wheel, nunca compilado.
	install := []string{"pip", "install", "--python", t.python(), "--torch-backend", t.GPU.TorchBackend(), "--only-binary", "piper-tts"}
	if len(prev) > 0 {
		// El entorno ya tenía un PyTorch para otra placa (o para el
		// procesador): uv no lo cambia si la versión ya cumple.
		install = append(install, "--reinstall-package", "torch")
	}
	install = append(install, "piper-tts[train]=="+PiperVersion, "setuptools")
	if err := t.run(ctx, dir, t.GPU.InstallEnv(), "uv", install...); err != nil {
		return fmt.Errorf("uv %s: %w", strings.Join(install, " "), err)
	}

	t.step(i18n.T("Compilando monotonic_align"))
	pyx := filepath.Join(t.monoDir(), "core.pyx")
	if err := t.Download(ctx, coreURL, pyx); err != nil {
		return i18n.Errorf("no se pudo bajar core.pyx: %w", err)
	}
	if err := checkSHA256(pyx, coreSHA256); err != nil {
		return err
	}
	if err := t.Exec(ctx, t.monoDir(), filepath.Join(t.env(), "bin", "cythonize"), "-i", "core.pyx"); err != nil {
		return fmt.Errorf("cythonize: %w", err)
	}
	// Se importa como monotonic_align.monotonic_align.core (lo mismo que
	// hace build_monotonic_align.sh del repo).
	built, _ := filepath.Glob(filepath.Join(t.monoDir(), "core*.so"))
	if len(built) == 0 {
		return i18n.New("cythonize no dejó core*.so")
	}
	inner := filepath.Join(t.monoDir(), "monotonic_align")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		return err
	}
	for _, f := range built {
		if err := os.Rename(f, filepath.Join(inner, filepath.Base(f))); err != nil {
			return err
		}
	}
	// El entorno viejo (clon del repo, armado con pip install -e) ya no se usa.
	_ = os.RemoveAll(filepath.Join(dir, "piper1-gpl"))
	return os.WriteFile(t.readyMark(), []byte(ready+"\n"), 0o644)
}

// checkSHA256 lee de a partes: el modelo de Kokoro pesa 325 MB.
func checkSHA256(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	f.Close()
	if err != nil {
		return err
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != want {
		os.Remove(path)
		return i18n.Errorf("%s no coincide con la suma esperada (%s)", path, got)
	}
	return nil
}

// gpuCheck sale con 3 si PyTorch no ve la placa (ROCm se ve como cuda).
const gpuCheck = `import sys, torch
if not torch.cuda.is_available():
    sys.exit(3)
print("PyTorch", torch.__version__, "·", torch.cuda.get_device_name(0))
`

// CheckGPU revisa que PyTorch pueda usar la placa: si no, el entrenamiento
// correría en el procesador sin avisar.
func (t *Trainer) CheckGPU(ctx context.Context) error {
	if !t.GPU.OK() {
		return nil
	}
	if err := t.run(ctx, TrainDir(t.Home), t.GPU.RunEnv(), t.python(), "-c", gpuCheck); err != nil {
		return i18n.Errorf("PyTorch no puede usar la placa de video (%s): revisá el driver, o entrená en el procesador con --cpu (mucho más lento)", t.GPU.Name)
	}
	return nil
}

// FetchBase baja el checkpoint de partida si falta.
func (t *Trainer) FetchBase(ctx context.Context) error {
	if _, err := os.Stat(t.baseCkpt()); err == nil {
		return nil
	}
	t.step(i18n.Tf("Bajando la voz de partida: %s", i18n.T(t.Base.Label)))
	return t.Download(ctx, t.Base.URL, t.baseCkpt())
}

// LastCheckpoint es el último checkpoint de la corrida, para seguir si se
// cortó. "" si todavía no hay.
func (t *Trainer) LastCheckpoint() string {
	m, _ := filepath.Glob(filepath.Join(t.RunDir(), "lightning_logs", "version_*", "checkpoints", "last.ckpt"))
	newest, when := "", int64(0)
	for _, f := range m {
		if st, err := os.Stat(f); err == nil && st.ModTime().UnixNano() > when {
			newest, when = f, st.ModTime().UnixNano()
		}
	}
	return newest
}

// runInfo es lo que cactus anota de una corrida al empezarla.
type runInfo struct {
	LearningRate float64 `json:"learning_rate"`
}

func (t *Trainer) runInfoPath() string { return filepath.Join(t.RunDir(), "cactus-run.json") }

// RunLearningRate es el ritmo de aprendizaje con el que se empezó la
// corrida. ok es false si la corrida es de antes de que cactus lo anotara
// (entrenaba con 2e-4, que distorsiona la voz).
func (t *Trainer) RunLearningRate() (lr float64, ok bool) {
	b, err := os.ReadFile(t.runInfoPath())
	if err != nil {
		return 0, false
	}
	var info runInfo
	if json.Unmarshal(b, &info) != nil || info.LearningRate <= 0 {
		return 0, false
	}
	return info.LearningRate, true
}

func (t *Trainer) learningRate() float64 {
	if t.LearningRate > 0 {
		return t.LearningRate
	}
	return DefaultLearningRate
}

func accelerator(g GPU) string {
	if g.OK() {
		return "gpu"
	}
	return "cpu"
}

func formatRate(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }

// Restart borra la corrida (checkpoints y caché) para empezar de cero. Las
// grabaciones no se tocan.
func (t *Trainer) Restart() error { return os.RemoveAll(t.RunDir()) }

// trainArgs arma `python -m piper.train fit`, a través de trainScript. La
// primera vez parte de la base con warmstart (copia los pesos que coinciden y arranca el
// optimizador de cero, que es lo que piden los checkpoints con MRD); si se
// cortó, sigue desde resume con todo su estado.
func (t *Trainer) trainArgs(resume string) []string {
	run := t.RunDir()
	args := []string{
		"-c", trainScript, "fit",
		"--data.voice_name", t.Name,
		"--data.csv_path", t.Dataset.Metadata(),
		"--data.audio_dir", t.Dataset.Wavs(),
		"--model.sample_rate", strconv.Itoa(TrainRate),
		"--data.espeak_voice", espeakVoice,
		"--data.cache_dir", filepath.Join(run, "cache"),
		"--data.config_path", filepath.Join(run, t.Name+".onnx.json"),
		"--data.batch_size", strconv.Itoa(t.BatchSize),
		"--model.use_mrd", "true",
		"--model.learning_rate", formatRate(t.learningRate()),
		"--model.learning_rate_d", formatRate(t.learningRate() / 2),
		// La métrica de calidad (UTMOS) baja y ejecuta código de otro repo
		// con torch.hub: no se usa. Los checkpoints se eligen por val_mel.
		"--model.mos_metric", "none",
		"--trainer.max_epochs", strconv.Itoa(t.Epochs),
		// Explícito: con gpu, si PyTorch no ve la placa falla en vez de
		// entrenar en el procesador.
		"--trainer.accelerator", accelerator(t.GPU),
		"--trainer.devices", "1",
		// Validar (y guardar) cada 10 vueltas: con pocos datos, guardar en
		// cada una llena el disco y no aporta.
		"--trainer.check_val_every_n_epoch", "10",
		"--trainer.default_root_dir", run,
	}
	if resume != "" {
		return append(args, "--ckpt_path", resume)
	}
	return append(args, "--model.warmstart_ckpt", t.baseCkpt())
}

// Train entrena (o sigue entrenando) hasta Epochs.
//
// Al seguir, el ritmo de aprendizaje es el que guardó el checkpoint (lo
// trae el estado del optimizador): una corrida de antes de que cactus lo
// anotara, o pedir otro, no se puede seguir y hay que empezarla de nuevo.
func (t *Trainer) Train(ctx context.Context) error {
	resume := t.LastCheckpoint()
	if resume != "" {
		saved, ok := t.RunLearningRate()
		if !ok {
			return i18n.Errorf("la corrida de %s se empezó con un ritmo de aprendizaje demasiado alto, que distorsiona la voz: empezala de nuevo con cactus tuna voice train %s --restart", t.Name, t.Name)
		}
		if t.LearningRate > 0 && t.LearningRate != saved {
			return i18n.Errorf("la corrida de %s se empezó con --learning-rate %s; para cambiarlo, empezala de nuevo con --restart", t.Name, formatRate(saved))
		}
		t.LearningRate = saved
		t.step(i18n.Tf("Sigo el entrenamiento desde %s", resume))
	} else {
		// La caché de Piper se nombra por número de línea y texto: una frase
		// que se volvió a grabar seguiría con el audio viejo.
		if err := t.Restart(); err != nil {
			return err
		}
		if err := os.MkdirAll(t.RunDir(), 0o755); err != nil {
			return err
		}
		b, _ := json.Marshal(runInfo{LearningRate: t.learningRate()})
		if err := os.WriteFile(t.runInfoPath(), append(b, '\n'), 0o644); err != nil {
			return err
		}
		t.step(i18n.Tf("Entrenando %q: %d vueltas sobre tus grabaciones", t.Name, t.Epochs))
	}
	return t.run(ctx, t.RunDir(), t.GPU.RunEnv(), t.python(), t.trainArgs(resume)...)
}

// Checkpoint es uno de los guardados de la corrida. Piper guarda los cinco
// con menor val_mel (error del espectrograma en las frases de validación)
// y last.ckpt.
type Checkpoint struct {
	Path   string
	Epoch  int     // -1 en last.ckpt
	ValMel float64 // -1 si no se sabe (last.ckpt)
}

func (c Checkpoint) Last() bool { return c.Epoch < 0 }

var ckptName = regexp.MustCompile(`^epoch=(\d+)-val_mel=([0-9.]+)(-v\d+)?\.ckpt$`)

// Checkpoints lista los checkpoints de la corrida, de la vuelta más vieja a
// la más nueva, con last.ckpt (el más nuevo) al final.
func (t *Trainer) Checkpoints() []Checkpoint {
	var out []Checkpoint
	m, _ := filepath.Glob(filepath.Join(t.RunDir(), "lightning_logs", "version_*", "checkpoints", "*.ckpt"))
	for _, f := range m {
		g := ckptName.FindStringSubmatch(filepath.Base(f))
		if g == nil {
			continue
		}
		epoch, _ := strconv.Atoi(g[1])
		mel, err := strconv.ParseFloat(g[2], 64)
		if err != nil {
			continue
		}
		out = append(out, Checkpoint{Path: f, Epoch: epoch, ValMel: mel})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Epoch < out[j].Epoch })
	if last := t.LastCheckpoint(); last != "" {
		out = append(out, Checkpoint{Path: last, Epoch: -1, ValMel: -1})
	}
	return out
}

// BestCheckpoint es el de menor val_mel; si no hay ninguno con val_mel,
// last.ckpt. ok es false si la corrida no dejó nada.
func (t *Trainer) BestCheckpoint() (Checkpoint, bool) {
	var best Checkpoint
	found := false
	for _, c := range t.Checkpoints() {
		if c.Last() {
			if !found {
				best, found = c, true
			}
			continue
		}
		if !found || best.Last() || c.ValMel < best.ValMel {
			best, found = c, true
		}
	}
	return best, found
}

// CheckpointAt es el checkpoint guardado en la vuelta epoch.
func (t *Trainer) CheckpointAt(epoch int) (Checkpoint, bool) {
	for _, c := range t.Checkpoints() {
		if c.Epoch == epoch {
			return c, true
		}
	}
	return Checkpoint{}, false
}

// Export pasa un checkpoint a ONNX (el path; "" = BestCheckpoint) y deja
// la voz en Dir, lista para cactus tuna voice set. Devuelve la ruta del
// .onnx.
func (t *Trainer) Export(ctx context.Context, ckpt string) (string, error) {
	if ckpt == "" {
		best, ok := t.BestCheckpoint()
		if !ok {
			return "", i18n.New("la corrida no dejó ningún checkpoint")
		}
		ckpt = best.Path
	}
	conf := filepath.Join(t.RunDir(), t.Name+".onnx.json")
	if _, err := os.Stat(conf); err != nil {
		return "", i18n.Errorf("falta %s, que escribe el entrenamiento", conf)
	}
	t.step(i18n.T("Exportando la voz"))
	onnx := VoicePath(t.Home, t.Name)
	if err := os.MkdirAll(filepath.Dir(onnx), 0o755); err != nil {
		return "", err
	}
	tmp := onnx + ".part"
	if err := t.run(ctx, t.RunDir(), t.GPU.RunEnv(), t.python(), "-c", exportScript, "--checkpoint", ckpt, "--output-file", tmp); err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("export_onnx: %w", err)
	}
	b, err := os.ReadFile(conf)
	if err != nil {
		return "", err
	}
	if !json.Valid(b) {
		return "", i18n.Errorf("%s no es JSON válido", conf)
	}
	if err := os.WriteFile(onnx+".json", b, 0o644); err != nil {
		return "", err
	}
	return onnx, os.Rename(tmp, onnx)
}

// trainScript corre piper.train sin el checkpoint que Piper elige por
// val_mos. Ese valor solo existe con la métrica de calidad, que cactus
// apaga (--model.mos_metric none), y entonces Lightning corta el
// entrenamiento en la primera validación en vez de saltear el checkpoint.
// Los checkpoints por val_mel y last.ckpt quedan igual.
const trainScript = `from piper.train import __main__ as m
m._DEFAULT_CALLBACKS[:] = [c for c in m._DEFAULT_CALLBACKS if getattr(c, "monitor", None) != "val_mos"]
m.main()
`

// exportScript corre piper.train.export_onnx con el exportador de ONNX de
// TorchScript. Piper llama a torch.onnx.export sin decir cuál: desde
// PyTorch 2.9 el de por defecto es el nuevo (dynamo), que pide onnxscript
// y no es con el que Piper exporta sus voces (opset 15 y dynamic_axes).
const exportScript = `import functools, inspect, runpy, torch
if "dynamo" in inspect.signature(torch.onnx.export).parameters:
    torch.onnx.export = functools.partial(torch.onnx.export, dynamo=False)
runpy.run_module("piper.train.export_onnx", run_name="__main__", alter_sys=True)
`

// Runs lista las voces con una corrida de entrenamiento empezada.
func Runs(home string) []string {
	m, _ := filepath.Glob(filepath.Join(TrainDir(home), "runs", "*"))
	var out []string
	for _, d := range m {
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			out = append(out, filepath.Base(d))
		}
	}
	sort.Strings(out)
	return out
}

// ExecTo devuelve un Exec que muestra la salida en out.
func ExecTo(out io.Writer) func(ctx context.Context, dir, name string, args ...string) error {
	return func(ctx context.Context, dir, name string, args ...string) error {
		c := exec.CommandContext(ctx, name, args...)
		c.Dir, c.Stdout, c.Stderr = dir, out, out
		// Sin esto, Ctrl+C mata a Python sin que Lightning guarde nada;
		// con Interrupt, Lightning corta prolijo.
		c.Cancel = func() error { return c.Process.Signal(os.Interrupt) }
		return c.Run()
	}
}
