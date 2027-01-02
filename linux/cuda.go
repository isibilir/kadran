package main

import (
	"bufio"
	"math"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// NVIDIA kartlarda CUDA bilgileri. "nvidia-smi pmon" programları kart kullanımıyla birlikte yazar, C türü CUDA demektir.
// Tek kopya açık kalır, panele 15 saniye kimse bakmazsa kapanır.
type cudaIs struct {
	kart, pid int
	sm, fb    float64
	an        time.Time
}

var cu struct {
	k      sync.Mutex
	p      *exec.Cmd
	dene   time.Time
	baktim bool
	surum  string
	cek    map[int]int
	isler  map[[2]int]cudaIs
}

// Yerel yapay zekâ ve hesap programları. Yazı, programın yolunda, komut satırında ya da çalıştığı klasörde aranır, ilk eşleşen kullanılır.
var cudaAd = [][2]string{
	{"comfyui", "ComfyUI"}, {"webui-forge", "SD WebUI Forge"}, {"webui_forge", "SD WebUI Forge"}, {"stable-diffusion-webui", "SD WebUI"}, {"fooocus", "Fooocus"},
	{"invokeai", "InvokeAI"}, {"text-generation-webui", "Text Generation WebUI"}, {"kohya", "Kohya"}, {"chatrtx", "ChatRTX"}, {"gpt4all", "GPT4All"},
	{"koboldcpp", "KoboldCpp"}, {"lm studio", "LM Studio"}, {"lm-studio", "LM Studio"}, {"lmstudio", "LM Studio"}, {"ollama", "Ollama"},
	{"/jan/data/", "Jan"}, {"/bin/jan", "Jan"}, {"anythingllm", "AnythingLLM"}, {"whisper", "Whisper"}, {"vllm", "vLLM"}, {"ipykernel", "Jupyter"},
	{"topaz", "Topaz"}, {"llama-server", "llama.cpp"}, {"llama-cli", "llama.cpp"}, {"fahcore", "Folding@home"}, {"matlab", "MATLAB"},
}

var cudaSurumRe = regexp.MustCompile(`CUDA (?:UMD )?Version\s*:\s*(\d+\.\d+)`)

// Sürüm ve çekirdek sayısı değişmez, bir kez okunur. Çekirdek sayısını yalnızca nvidia-settings verir, yoksa gösterilmez.
func cudaSabit() {
	o, _ := exec.Command("nvidia-smi").Output()
	surum := ""
	if m := cudaSurumRe.FindStringSubmatch(string(o)); m != nil {
		surum = m[1]
	}
	cek := map[int]int{}
	if o, err := exec.Command("nvidia-settings", "-t", "-q", "CUDACores").Output(); err == nil {
		for i, s := range strings.Fields(string(o)) {
			if n, err := strconv.Atoi(s); err == nil {
				cek[i] = n
			}
		}
	}
	cu.k.Lock()
	cu.surum, cu.cek = surum, cek
	cu.k.Unlock()
}

func cudaBaslat() { // cu.k kilitliyken çağrılır
	c := exec.Command("nvidia-smi", "pmon", "-s", "um", "-d", "2")
	c.Env = append(os.Environ(), "LC_ALL=C")
	c.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	o, err := c.StdoutPipe()
	if err != nil || c.Start() != nil {
		return
	}
	cu.p = c
	if cu.isler == nil {
		cu.isler = map[[2]int]cudaIs{}
	}
	go func() {
		s, sut := bufio.NewScanner(o), map[string]int{}
		for s.Scan() {
			cudaSatir(s.Text(), sut)
		}
		c.Wait()
		cu.k.Lock()
		if cu.p == c {
			cu.p = nil
		}
		cu.k.Unlock()
	}()
	go func() {
		for {
			time.Sleep(3 * time.Second)
			veriKilit.Lock()
			bos := time.Since(veriSoran) > 15*time.Second
			veriKilit.Unlock()
			cu.k.Lock()
			bitti := cu.p != c
			if !bitti && bos {
				cu.p.Process.Kill()
				cu.p, bitti = nil, true
			}
			cu.k.Unlock()
			if bitti {
				return
			}
		}
	}()
}

// Sütunlar sürücüye göre değişir, yerleri "# gpu pid type sm ..." satırından bulunur
func cudaSatir(t string, sut map[string]int) {
	if strings.HasPrefix(t, "#") {
		if f := strings.Fields(t[1:]); len(f) > 1 && f[0] == "gpu" {
			clear(sut)
			for i, a := range f {
				sut[a] = i
			}
		}
		return
	}
	f := strings.Fields(t)
	al := func(a string) string {
		if i, v := sut[a]; v && i < len(f) {
			return f[i]
		}
		return "-"
	}
	sayi := func(a string) float64 {
		v, err := strconv.ParseFloat(al(a), 64)
		if err != nil {
			return math.NaN()
		}
		return v
	}
	kart, e1 := strconv.Atoi(al("gpu"))
	pid, e2 := strconv.Atoi(al("pid"))
	if e1 != nil || e2 != nil || !strings.Contains(al("type"), "C") {
		return
	}
	cu.k.Lock()
	cu.isler[[2]int{kart, pid}] = cudaIs{kart, pid, sayi("sm"), sayi("fb"), time.Now()}
	cu.k.Unlock()
}

func cudaAdi(pid int) (ad string, oyun bool) {
	tur, a := tani(pid)
	if tur != "" {
		return a, tur == "oyun"
	}
	esle := func(pid int) string {
		d := "/proc/" + strconv.Itoa(pid)
		kls, _ := os.Readlink(d + "/cwd")
		n := strings.ToLower(strings.ReplaceAll(oku(d+"/cmdline"), "\x00", " ") + " " + kls + "/")
		for _, x := range cudaAd {
			if strings.Contains(n, x[0]) {
				return x[1]
			}
		}
		return ""
	}
	// ComfyUI gibi programlar "python" olarak çalışır
	if a := esle(pid); a != "" {
		return a, false
	}
	if strings.HasPrefix(strings.ToLower(oku("/proc/"+strconv.Itoa(pid)+"/comm")), "python") {
		return "Python", false
	}
	return "", false
}

// Panelin beklediği biçim: panel.html içindeki cudaView
func cudaOku() []map[string]any {
	if nv.yok() {
		return nil
	}
	cu.k.Lock()
	if !cu.baktim {
		cu.baktim = true
		go cudaSabit()
	}
	if cu.p == nil && time.Since(cu.dene) > 5*time.Second {
		cu.dene = time.Now()
		cudaBaslat()
	}
	surum, cek := cu.surum, cu.cek
	is := []cudaIs{}
	for k, x := range cu.isler {
		if time.Since(x.an) > 4500*time.Millisecond {
			delete(cu.isler, k)
		} else {
			is = append(is, x)
		}
	}
	cu.k.Unlock()
	if surum == "" {
		return nil
	}
	sort.Slice(is, func(i, j int) bool { return is[i].pid < is[j].pid })
	nv.k.Lock()
	adlar := []string{}
	for _, k := range nv.sira {
		adlar = append(adlar, nv.son[k][1])
	}
	nv.k.Unlock()
	l := []map[string]any{}
	for i, ad := range adlar {
		p, baska, u, m := []string{}, 0, math.NaN(), math.NaN()
		ekle := func(t *float64, v float64) {
			if math.IsNaN(v) {
				return
			}
			if math.IsNaN(*t) {
				*t = 0
			}
			*t += v
		}
	isler:
		for _, x := range is {
			if x.kart != i {
				continue
			}
			a, oyun := cudaAdi(x.pid)
			if oyun {
				continue
			}
			ekle(&u, x.sm)
			ekle(&m, x.fb*1024*1024)
			if a == "" {
				baska++
				continue
			}
			for _, b := range p {
				if a == b {
					continue isler
				}
			}
			p = append(p, a)
		}
		k := map[string]any{"ad": ad, "v": surum, "n": cek[i], "p": p, "d": baska}
		if len(p)+baska > 0 {
			if math.IsNaN(u) {
				u = 0 // pmon boştaki programa "-" yazar
			}
			k["u"] = math.Round(math.Min(100, u))
			if !math.IsNaN(m) {
				k["m"] = m
			}
		}
		l = append(l, k)
	}
	return l
}
