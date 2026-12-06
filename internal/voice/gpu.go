package voice

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Placa de video para entrenar. PyTorch la usa si se instaló la versión
// para esa placa (CUDA o ROCm) y Lightning la elige sola si PyTorch la ve.
// uv elige la versión con --torch-backend auto, pero en AMD solo detecta la
// placa con rocm_agent_enumerator (paquete rocminfo) o con
// UV_AMD_GPU_ARCHITECTURE, y solo reconoce las arquitecturas que tienen
// PyTorch para ROCm: sin esto, en AMD se instalaba PyTorch para el
// procesador y el entrenamiento corría ahí sin avisar.

// GPU es la placa con la que se entrena. Kind "" = el procesador.
type GPU struct {
	Kind string // "nvidia", "amd" o ""
	Name string // para mostrar
	// En AMD: la arquitectura de la placa (gfx1031), la que se le pide a uv
	// (gfx1030), el HSA_OVERRIDE_GFX_VERSION si son distintas (10.3.0) y el
	// índice para HIP_VISIBLE_DEVICES si hay más de una placa AMD.
	Arch, UVArch, Override string
	HIPIndex               int
	AMDCount               int
}

// OK dice si hay una placa con la que se puede entrenar.
func (g GPU) OK() bool { return g.Kind != "" }

// Backend es lo que se anota del entorno de Python: si cambia la placa, se
// reinstala PyTorch.
func (g GPU) Backend() string {
	switch g.Kind {
	case "nvidia":
		return "cuda"
	case "amd":
		return "rocm-" + g.UVArch
	}
	return "cpu"
}

// TorchBackend es el --torch-backend de uv.
func (g GPU) TorchBackend() string {
	if g.OK() {
		return "auto"
	}
	// Explícito: en una máquina con placa Intel, auto bajaría PyTorch para
	// Intel (XPU), que Lightning no usa.
	return "cpu"
}

// InstallEnv son las variables para `uv pip install`.
func (g GPU) InstallEnv() []string {
	if g.Kind == "amd" {
		return []string{"UV_AMD_GPU_ARCHITECTURE=" + g.UVArch}
	}
	return nil
}

// RunEnv son las variables para entrenar y exportar.
func (g GPU) RunEnv() []string {
	if g.Kind != "amd" {
		return nil
	}
	var env []string
	if g.Override != "" {
		env = append(env, "HSA_OVERRIDE_GFX_VERSION="+g.Override)
	}
	if g.AMDCount > 1 {
		env = append(env, "HIP_VISIBLE_DEVICES="+strconv.Itoa(g.HIPIndex))
	}
	return env
}

// rocmArchs son las arquitecturas AMD con PyTorch para ROCm (las que uv
// reconoce).
var rocmArchs = map[string]bool{
	"gfx900": true, "gfx906": true, "gfx908": true, "gfx90a": true, "gfx942": true, "gfx950": true,
	"gfx1030": true, "gfx1100": true, "gfx1101": true, "gfx1102": true,
	"gfx1150": true, "gfx1151": true, "gfx1200": true, "gfx1201": true,
}

// rocmArch dice qué arquitectura pedirle a uv para una placa AMD y, si no
// es la suya, qué HSA_OVERRIDE_GFX_VERSION usar: las RDNA 2 (gfx1031 a
// gfx1036: RX 6600/6700, integradas) corren el código de gfx1030 y las
// RDNA 3 (gfx1103: 780M) el de gfx1100, que es lo que se hace siempre en
// esas placas. ok es false si no hay PyTorch para ella.
func rocmArch(arch string) (uv, override string, ok bool) {
	if rocmArchs[arch] {
		return arch, "", true
	}
	switch {
	case strings.HasPrefix(arch, "gfx103"):
		return "gfx1030", "10.3.0", true
	case strings.HasPrefix(arch, "gfx110"):
		return "gfx1100", "11.0.0", true
	}
	return "", "", false
}

// DetectGPU busca una placa para entrenar en el sistema (root es "/"; otra
// carpeta en los tests). NVIDIA con el driver propietario cargado
// (/sys/module/nvidia; nouveau no tiene CUDA) o AMD con ROCm (/dev/kfd y la
// topología de KFD). Si hay las dos, NVIDIA. unsupported describe una
// placa AMD sin PyTorch para ROCm.
func DetectGPU(root string) (g GPU, unsupported string) {
	if _, err := os.Stat(filepath.Join(root, "sys/module/nvidia")); err == nil {
		return GPU{Kind: "nvidia", Name: nvidiaName(root)}, ""
	}
	if _, err := os.Stat(filepath.Join(root, "dev/kfd")); err != nil {
		return GPU{}, ""
	}
	type node struct {
		arch string
		simd int
		idx  int
	}
	var amd []node
	dirs, _ := filepath.Glob(filepath.Join(root, "sys/class/kfd/kfd/topology/nodes/*"))
	sort.Slice(dirs, func(i, j int) bool { return nodeNum(dirs[i]) < nodeNum(dirs[j]) })
	for _, d := range dirs {
		props := readProps(filepath.Join(d, "properties"))
		v := props["gfx_target_version"]
		if v <= 0 { // procesador
			continue
		}
		amd = append(amd, node{arch: gfxName(v), simd: props["simd_count"], idx: len(amd)})
	}
	if len(amd) == 0 {
		return GPU{}, ""
	}
	// La más grande (la dedicada si también hay una integrada).
	best := amd[0]
	for _, n := range amd[1:] {
		if n.simd > best.simd {
			best = n
		}
	}
	uv, override, ok := rocmArch(best.arch)
	if !ok {
		return GPU{}, "AMD " + best.arch
	}
	return GPU{
		Kind: "amd", Name: "AMD " + best.arch, Arch: best.arch, UVArch: uv, Override: override,
		HIPIndex: best.idx, AMDCount: len(amd),
	}, ""
}

// gfxName pasa gfx_target_version de KFD (110000, 100301, 90010) al
// nombre de la arquitectura (gfx1100, gfx1031, gfx90a): mayor, menor y
// paso, este último en hexadecimal.
func gfxName(v int) string {
	return fmt.Sprintf("gfx%d%d%x", v/10000, v/100%100, v%100)
}

func nodeNum(dir string) int {
	n, _ := strconv.Atoi(filepath.Base(dir))
	return n
}

// readProps lee un archivo de propiedades de KFD ("nombre valor" por línea).
func readProps(path string) map[string]int {
	out := map[string]int{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), " ")
		if !ok {
			continue
		}
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			out[k] = n
		}
	}
	return out
}

// nvidiaName lee el modelo de la placa NVIDIA, si el driver lo publica.
func nvidiaName(root string) string {
	m, _ := filepath.Glob(filepath.Join(root, "proc/driver/nvidia/gpus/*/information"))
	sort.Strings(m)
	for _, f := range m {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, l := range strings.Split(string(b), "\n") {
			if k, v, ok := strings.Cut(l, ":"); ok && strings.TrimSpace(k) == "Model" {
				return strings.TrimSpace(v)
			}
		}
	}
	return "NVIDIA"
}
