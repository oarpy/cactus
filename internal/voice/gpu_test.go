package voice

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

func TestGfxName(t *testing.T) {
	for v, want := range map[int]string{110000: "gfx1100", 100300: "gfx1030", 100301: "gfx1031", 90010: "gfx90a", 110501: "gfx1151", 120001: "gfx1201", 110003: "gfx1103"} {
		if got := gfxName(v); got != want {
			t.Errorf("gfxName(%d) = %s, quiero %s", v, got, want)
		}
	}
}

func TestRocmArch(t *testing.T) {
	for arch, want := range map[string][2]string{
		"gfx1100": {"gfx1100", ""},
		"gfx1201": {"gfx1201", ""},
		"gfx1031": {"gfx1030", "10.3.0"},
		"gfx1036": {"gfx1030", "10.3.0"},
		"gfx1103": {"gfx1100", "11.0.0"},
	} {
		uv, ov, ok := rocmArch(arch)
		if !ok || uv != want[0] || ov != want[1] {
			t.Errorf("%s: %s %s %v", arch, uv, ov, ok)
		}
	}
	if _, _, ok := rocmArch("gfx803"); ok {
		t.Error("gfx803 no tiene PyTorch para ROCm")
	}
}

// fakeSys arma un /sys con nodos de KFD (gfx_target_version y simd_count;
// 0 = procesador).
func fakeSys(t *testing.T, nodes ...[2]int) string {
	t.Helper()
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "dev"), 0o755)
	os.WriteFile(filepath.Join(root, "dev/kfd"), nil, 0o644)
	for i, n := range nodes {
		d := filepath.Join(root, "sys/class/kfd/kfd/topology/nodes", string(rune('0'+i)))
		os.MkdirAll(d, 0o755)
		props := "cpu_cores_count 16\nsimd_count " + itoa(n[1]) + "\ngfx_target_version " + itoa(n[0]) + "\n"
		os.WriteFile(filepath.Join(d, "properties"), []byte(props), 0o644)
	}
	return root
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestDetectGPU(t *testing.T) {
	if g, u := DetectGPU(t.TempDir()); g.OK() || u != "" {
		t.Fatalf("sin placa: %+v %q", g, u)
	}

	// Una sola AMD que PyTorch trae.
	g, _ := DetectGPU(fakeSys(t, [2]int{0, 0}, [2]int{110000, 96}))
	if g.Kind != "amd" || g.Arch != "gfx1100" || g.Override != "" || g.AMDCount != 1 || len(g.RunEnv()) != 0 {
		t.Fatalf("gfx1100: %+v", g)
	}
	if !slices.Equal(g.InstallEnv(), []string{"UV_AMD_GPU_ARCHITECTURE=gfx1100"}) || g.TorchBackend() != "auto" {
		t.Fatalf("instalación: %v %s", g.InstallEnv(), g.TorchBackend())
	}

	// Integrada (gfx1036) + dedicada RX 6700 (gfx1031): la dedicada, con
	// override e índice de HIP.
	g, _ = DetectGPU(fakeSys(t, [2]int{0, 0}, [2]int{100306, 4}, [2]int{100301, 80}))
	if g.Arch != "gfx1031" || g.UVArch != "gfx1030" || g.HIPIndex != 1 {
		t.Fatalf("dedicada: %+v", g)
	}
	if !slices.Equal(g.RunEnv(), []string{"HSA_OVERRIDE_GFX_VERSION=10.3.0", "HIP_VISIBLE_DEVICES=1"}) {
		t.Fatalf("variables: %v", g.RunEnv())
	}

	// Una que PyTorch no trae: procesador, con aviso.
	g, u := DetectGPU(fakeSys(t, [2]int{80003, 32}))
	if g.OK() || u != "AMD gfx803" || g.TorchBackend() != "cpu" {
		t.Fatalf("gfx803: %+v %q", g, u)
	}

	// NVIDIA con el driver cargado gana.
	root := fakeSys(t, [2]int{110000, 96})
	os.MkdirAll(filepath.Join(root, "sys/module/nvidia"), 0o755)
	info := filepath.Join(root, "proc/driver/nvidia/gpus/0000:01:00.0/information")
	os.MkdirAll(filepath.Dir(info), 0o755)
	os.WriteFile(info, []byte("Model: \t\t NVIDIA GeForce RTX 4070\nIRQ: 1\n"), 0o644)
	g, _ = DetectGPU(root)
	if g.Kind != "nvidia" || g.Name != "NVIDIA GeForce RTX 4070" || g.Backend() != "cuda" || g.InstallEnv() != nil {
		t.Fatalf("nvidia: %+v", g)
	}
}
