package voice

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type call struct {
	dir  string
	argv []string
}

func fakeTrainer(t *testing.T) (*Trainer, *[]call) {
	t.Helper()
	home := t.TempDir()
	var calls []call
	tr := &Trainer{
		Home: home, Name: "mi-voz", Base: Bases[0], Epochs: 1000, BatchSize: 16, Out: io.Discard,
		Dataset: Dataset{Dir: filepath.Join(DatasetsDir(home), "mi-voz")},
		Exec: func(_ context.Context, dir, name string, args ...string) error {
			calls = append(calls, call{dir, append([]string{name}, args...)})
			return nil
		},
		Download: func(_ context.Context, url, dst string) error {
			calls = append(calls, call{"", []string{"download", url, dst}})
			os.MkdirAll(filepath.Dir(dst), 0o755)
			return os.WriteFile(dst, []byte("x"), 0o644)
		},
	}
	return tr, &calls
}

func argValue(argv []string, flag string) string {
	if i := slices.Index(argv, flag); i >= 0 && i+1 < len(argv) {
		return argv[i+1]
	}
	return ""
}

func TestTrainerSetupOnce(t *testing.T) {
	tr, calls := fakeTrainer(t)
	// El fake de Download escribe "x": esa es la suma que se espera acá.
	old := coreSHA256
	coreSHA256 = "2d711642b726b04401627ca9fbac32f5c8530fb1903cc4db02258717921a4881"
	defer func() { coreSHA256 = old }()
	exec := tr.Exec
	tr.Exec = func(ctx context.Context, dir, name string, args ...string) error {
		if strings.HasSuffix(name, "/cythonize") {
			os.WriteFile(filepath.Join(dir, "core.cpython-312-x86_64-linux-gnu.so"), []byte("so"), 0o644)
		}
		return exec(ctx, dir, name, args...)
	}
	// Un entorno viejo (clon del repo) se borra.
	old1 := filepath.Join(TrainDir(tr.Home), "piper1-gpl", ".venv")
	os.MkdirAll(old1, 0o755)

	if err := tr.Setup(context.Background()); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range *calls {
		got = append(got, strings.Join(c.argv, " "))
	}
	all := strings.Join(got, "\n")
	for _, want := range []string{
		"uv venv --allow-existing --python 3.12 " + tr.env(),
		"--torch-backend cpu --only-binary piper-tts piper-tts[train]==" + PiperVersion,
		"download " + coreURL + " " + filepath.Join(tr.monoDir(), "core.pyx"),
		"/cythonize -i core.pyx",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("falta %q en:\n%s", want, all)
		}
	}
	if strings.Contains(all, "-e ") || strings.Contains(all, "git clone") {
		t.Errorf("no se compila piper desde el código:\n%s", all)
	}
	// La extensión queda donde la importa piper: monotonic_align/monotonic_align/core*.so.
	if _, err := os.Stat(filepath.Join(tr.monoDir(), "monotonic_align", "core.cpython-312-x86_64-linux-gnu.so")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tr.monoDir(), "/env/lib/python3.12/site-packages/piper/train/vits/monotonic_align") {
		t.Fatalf("monoDir: %s", tr.monoDir())
	}
	if _, err := os.Stat(old1); err == nil {
		t.Fatal("el entorno viejo tenía que borrarse")
	}
	if strings.Contains(all, "--reinstall-package") {
		t.Errorf("la primera vez no hay qué reinstalar:\n%s", all)
	}
	*calls = nil
	if err := tr.Setup(context.Background()); err != nil || len(*calls) != 0 {
		t.Fatalf("la segunda vez no hace nada: %v %v", err, *calls)
	}

	// Con una placa AMD que PyTorch no trae: uv recibe la arquitectura y,
	// como el entorno ya tenía PyTorch para el procesador, lo reinstala.
	tr.GPU = GPU{Kind: "amd", Name: "AMD gfx1031", Arch: "gfx1031", UVArch: "gfx1030", Override: "10.3.0", AMDCount: 1}
	*calls = nil
	if err := tr.Setup(context.Background()); err != nil {
		t.Fatal(err)
	}
	var install []string
	for _, c := range *calls {
		if slices.Contains(c.argv, "install") {
			install = c.argv
		}
	}
	got1 := strings.Join(install, " ")
	if !strings.HasPrefix(got1, "env UV_AMD_GPU_ARCHITECTURE=gfx1030 uv pip install ") ||
		!strings.Contains(got1, "--torch-backend auto") || !strings.Contains(got1, "--reinstall-package torch") {
		t.Fatalf("instalación para AMD: %s", got1)
	}
	if b, _ := os.ReadFile(tr.readyMark()); !strings.Contains(string(b), "torch=rocm-gfx1030") {
		t.Fatalf("marca: %s", b)
	}
	*calls = nil
	if err := tr.Setup(context.Background()); err != nil || len(*calls) != 0 {
		t.Fatalf("con la misma placa no hace nada: %v %v", err, *calls)
	}
}

func TestTrainGPU(t *testing.T) {
	tr, calls := fakeTrainer(t)
	if err := tr.CheckGPU(context.Background()); err != nil || len(*calls) != 0 {
		t.Fatalf("sin placa no hay qué revisar: %v %v", err, *calls)
	}
	if err := tr.Train(context.Background()); err != nil {
		t.Fatal(err)
	}
	if argv := (*calls)[0].argv; argValue(argv, "--trainer.accelerator") != "cpu" || argv[0] != tr.python() {
		t.Fatalf("en el procesador: %v", argv)
	}

	tr, calls = fakeTrainer(t)
	tr.GPU = GPU{Kind: "amd", Name: "AMD gfx1031", Arch: "gfx1031", UVArch: "gfx1030", Override: "10.3.0", HIPIndex: 1, AMDCount: 2}
	if err := tr.CheckGPU(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := tr.Train(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, c := range *calls {
		if strings.Join(c.argv[:4], " ") != "env HSA_OVERRIDE_GFX_VERSION=10.3.0 HIP_VISIBLE_DEVICES=1 "+tr.python() {
			t.Fatalf("variables de ROCm: %v", c.argv)
		}
	}
	if argValue((*calls)[1].argv, "--trainer.accelerator") != "gpu" {
		t.Fatalf("con placa: %v", (*calls)[1].argv)
	}

	// Si PyTorch no ve la placa, falla antes de entrenar en el procesador.
	tr.Exec = func(context.Context, string, string, ...string) error { return os.ErrNotExist }
	if err := tr.CheckGPU(context.Background()); err == nil || !strings.Contains(err.Error(), "--cpu") {
		t.Fatalf("sin PyTorch para la placa tiene que fallar: %v", err)
	}
}

func TestTrainerSetupBadChecksum(t *testing.T) {
	tr, _ := fakeTrainer(t)
	err := tr.Setup(context.Background())
	if err == nil || !strings.Contains(err.Error(), "suma") {
		t.Fatalf("core.pyx con otra suma tiene que fallar: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tr.monoDir(), "core.pyx")); err == nil {
		t.Fatal("el archivo con otra suma no tiene que quedar")
	}
}

func TestTrainArgs(t *testing.T) {
	tr, calls := fakeTrainer(t)
	if err := tr.FetchBase(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 || (*calls)[0].argv[1] != Bases[0].URL {
		t.Fatalf("descarga de la base: %v", *calls)
	}
	*calls = nil
	if err := tr.Train(context.Background()); err != nil {
		t.Fatal(err)
	}
	argv := (*calls)[0].argv
	if argv[0] != tr.python() || argv[1] != "-c" || argv[3] != "fit" {
		t.Fatalf("comando: %v", argv)
	}
	if !strings.Contains(argv[2], "from piper.train import __main__") || !strings.Contains(argv[2], `!= "val_mos"`) || !strings.Contains(argv[2], "m.main()") {
		t.Fatalf("el entrenamiento tiene que sacar el checkpoint por val_mos: %s", argv[2])
	}
	checks := map[string]string{
		"--data.voice_name":          "mi-voz",
		"--data.csv_path":            tr.Dataset.Metadata(),
		"--data.audio_dir":           tr.Dataset.Wavs(),
		"--model.sample_rate":        "22050",
		"--data.espeak_voice":        "es-419",
		"--data.config_path":         filepath.Join(tr.RunDir(), "mi-voz.onnx.json"),
		"--data.batch_size":          "16",
		"--trainer.max_epochs":       "1000",
		"--model.warmstart_ckpt":     tr.baseCkpt(),
		"--model.mos_metric":         "none",
		"--model.use_mrd":            "true",
		"--model.learning_rate":      "5e-05",
		"--model.learning_rate_d":    "2.5e-05",
		"--trainer.default_root_dir": tr.RunDir(),
	}
	for flag, want := range checks {
		if got := argValue(argv, flag); got != want {
			t.Errorf("%s = %q, quiero %q", flag, got, want)
		}
	}
	if slices.Contains(argv, "--ckpt_path") {
		t.Fatal("la primera vez parte de la base, no sigue")
	}

	if lr, ok := tr.RunLearningRate(); !ok || lr != DefaultLearningRate {
		t.Fatalf("la corrida tiene que anotar su ritmo: %v %v", lr, ok)
	}

	// Si se cortó, sigue desde el último checkpoint y sin warmstart.
	last := filepath.Join(tr.RunDir(), "lightning_logs", "version_0", "checkpoints", "last.ckpt")
	os.MkdirAll(filepath.Dir(last), 0o755)
	os.WriteFile(last, []byte("x"), 0o644)
	*calls = nil
	if err := tr.Train(context.Background()); err != nil {
		t.Fatal(err)
	}
	argv = (*calls)[0].argv
	if argValue(argv, "--ckpt_path") != last || slices.Contains(argv, "--model.warmstart_ckpt") {
		t.Fatalf("no sigue desde %s: %v", last, argv)
	}

	// Seguir con otro ritmo no se puede (lo pisa el estado del optimizador).
	tr.LearningRate = 1e-4
	*calls = nil
	if err := tr.Train(context.Background()); err == nil || len(*calls) != 0 {
		t.Fatalf("otro --learning-rate al seguir tiene que fallar: %v", err)
	}
}

func TestTrainCustomLearningRate(t *testing.T) {
	tr, calls := fakeTrainer(t)
	tr.LearningRate = 2e-5
	if err := tr.Train(context.Background()); err != nil {
		t.Fatal(err)
	}
	argv := (*calls)[0].argv
	if argValue(argv, "--model.learning_rate") != "2e-05" || argValue(argv, "--model.learning_rate_d") != "1e-05" {
		t.Fatalf("ritmo: %v", argv)
	}
}

// Una corrida de antes (sin cactus-run.json, entrenada a 2e-4) no se
// sigue: hay que empezarla de nuevo.
func TestTrainOldRunNeedsRestart(t *testing.T) {
	tr, calls := fakeTrainer(t)
	last := filepath.Join(tr.RunDir(), "lightning_logs", "version_0", "checkpoints", "last.ckpt")
	os.MkdirAll(filepath.Dir(last), 0o755)
	os.WriteFile(last, []byte("x"), 0o644)
	err := tr.Train(context.Background())
	if err == nil || !strings.Contains(err.Error(), "--restart") || len(*calls) != 0 {
		t.Fatalf("una corrida vieja tiene que pedir --restart: %v %v", err, *calls)
	}
	if err := tr.Restart(); err != nil {
		t.Fatal(err)
	}
	if err := tr.Train(context.Background()); err != nil {
		t.Fatal(err)
	}
	if argValue((*calls)[0].argv, "--model.warmstart_ckpt") == "" {
		t.Fatal("después de --restart parte de la base")
	}
}

// Al empezar se borra la caché de Piper: se nombra por número de línea y
// texto, y una frase que se volvió a grabar seguiría con el audio viejo.
func TestTrainFreshClearsCache(t *testing.T) {
	tr, _ := fakeTrainer(t)
	stale := filepath.Join(tr.RunDir(), "cache", "abc.audio.pt")
	os.MkdirAll(filepath.Dir(stale), 0o755)
	os.WriteFile(stale, []byte("x"), 0o644)
	if err := tr.Train(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); err == nil {
		t.Fatal("la caché vieja tenía que borrarse")
	}
}

func TestCheckpoints(t *testing.T) {
	tr, _ := fakeTrainer(t)
	if _, ok := tr.BestCheckpoint(); ok {
		t.Fatal("sin corrida no hay checkpoints")
	}
	dir := filepath.Join(tr.RunDir(), "lightning_logs", "version_0", "checkpoints")
	dir1 := filepath.Join(tr.RunDir(), "lightning_logs", "version_1", "checkpoints")
	os.MkdirAll(dir, 0o755)
	os.MkdirAll(dir1, 0o755)
	// Solo last.ckpt: es el mejor que hay.
	os.WriteFile(filepath.Join(dir, "last.ckpt"), []byte("x"), 0o644)
	if b, ok := tr.BestCheckpoint(); !ok || !b.Last() {
		t.Fatalf("solo last: %+v %v", b, ok)
	}
	for _, f := range []string{"epoch=99-val_mel=0.5200.ckpt", "epoch=199-val_mel=0.4100.ckpt", "epoch=9-val_mel=0.9000.ckpt", "otro.ckpt"} {
		os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644)
	}
	os.WriteFile(filepath.Join(dir1, "epoch=299-val_mel=0.4300-v1.ckpt"), []byte("x"), 0o644)
	cks := tr.Checkpoints()
	var epochs []int
	for _, c := range cks {
		epochs = append(epochs, c.Epoch)
	}
	if !slices.Equal(epochs, []int{9, 99, 199, 299, -1}) {
		t.Fatalf("checkpoints: %v", epochs)
	}
	b, ok := tr.BestCheckpoint()
	if !ok || b.Epoch != 199 || b.ValMel != 0.41 || b.Path != filepath.Join(dir, "epoch=199-val_mel=0.4100.ckpt") {
		t.Fatalf("mejor: %+v", b)
	}
	if c, ok := tr.CheckpointAt(299); !ok || c.ValMel != 0.43 {
		t.Fatalf("vuelta 299: %+v %v", c, ok)
	}
	if _, ok := tr.CheckpointAt(50); ok {
		t.Fatal("no hay vuelta 50")
	}
}

func TestTrainerExport(t *testing.T) {
	tr, calls := fakeTrainer(t)
	if _, err := tr.Export(context.Background(), ""); err == nil {
		t.Fatal("sin checkpoint no hay qué exportar")
	}
	last := filepath.Join(tr.RunDir(), "lightning_logs", "version_3", "checkpoints", "last.ckpt")
	os.MkdirAll(filepath.Dir(last), 0o755)
	os.WriteFile(last, []byte("x"), 0o644)
	os.WriteFile(filepath.Join(tr.RunDir(), "mi-voz.onnx.json"), []byte(`{"audio":{"sample_rate":22050}}`), 0o644)
	tr.Exec = func(_ context.Context, dir, name string, args ...string) error {
		*calls = append(*calls, call{dir, append([]string{name}, args...)})
		return os.WriteFile(argValue(args, "--output-file"), []byte("onnx"), 0o644)
	}
	onnx, err := tr.Export(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if onnx != VoicePath(tr.Home, "mi-voz") || argValue((*calls)[0].argv, "--checkpoint") != last {
		t.Fatalf("export: %s %v", onnx, *calls)
	}
	// Sin decir cuál, exporta el de menor val_mel, no el último.
	best := filepath.Join(filepath.Dir(last), "epoch=49-val_mel=0.3000.ckpt")
	os.WriteFile(best, []byte("x"), 0o644)
	*calls = nil
	if _, err := tr.Export(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if got := argValue((*calls)[0].argv, "--checkpoint"); got != best {
		t.Fatalf("exporta %s, quiero el mejor %s", got, best)
	}
	*calls = nil
	tr.Export(context.Background(), last)
	if got := argValue((*calls)[0].argv, "--checkpoint"); got != last {
		t.Fatalf("exporta %s, pedí %s", got, last)
	}
	// Con el exportador de TorchScript (el nuevo pide onnxscript).
	if script := argValue((*calls)[0].argv, "-c"); !strings.Contains(script, "dynamo=False") || !strings.Contains(script, `"piper.train.export_onnx"`) {
		t.Fatalf("script de exportación: %q", script)
	}
	if !slices.Contains(Installed(tr.Home), "mi-voz") {
		t.Fatal("la voz exportada tiene que quedar instalada")
	}
	if !slices.Equal(Runs(tr.Home), []string{"mi-voz"}) {
		t.Fatalf("corridas: %v", Runs(tr.Home))
	}
}
