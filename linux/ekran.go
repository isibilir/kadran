package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func ekranKartlari(ch []*hwmon) []*Donanim {
	l := []*Donanim{}
	nvVar, nvUyanik := false, false
	gor := map[string]bool{}
	for _, y := range ara("/sys/class/drm/card*") {
		if strings.Contains(filepath.Base(y), "-") {
			continue
		}
		a := y + "/device"
		g := gercek(a)
		if g == "" || gor[g] {
			continue
		}
		gor[g] = true
		// Uykudaki ikinci ekran kartı (dizüstü) okunursa uyanır, pil harcar
		uyku := oku(a+"/power/runtime_status") == "suspended"
		i := len(l)
		switch oku(a + "/vendor") {
		case "0x1002":
			l = append(l, amd(a, g, i, uyku, ch))
		case "0x8086":
			l = append(l, intel(y, a, g, i, uyku, ch))
		case "0x10de":
			nvVar = true
			nvUyanik = nvUyanik || !uyku
			if nv.yok() { // açık kaynak nouveau sürücüsü: yalnızca sıcaklık ve fan gelir
				d := &Donanim{ID: fmt.Sprintf("/gpu-nvidia/%d", i), Ad: pciAd("10de", a, "NVIDIA"), Resim: "nvidia"}
				if !uyku {
					kartHwmon(d, g, ch)
				}
				l = append(l, d)
			}
		}
	}
	if nvVar || var_("/proc/driver/nvidia/version") {
		l = append(l, nv.oku(nvUyanik || !nvVar)...)
	}
	return l
}

func kartHwmon(d *Donanim, aygit string, ch []*hwmon) *Donanim {
	h2 := &Donanim{}
	for _, h := range ch {
		if h.aygit == aygit {
			h.hepsi(h2)
		}
	}
	for _, s := range h2.S {
		switch s.Tur {
		case "Temperature":
			switch s.Ad {
			case "edge", "Temperature #1", "pkg":
				s.Ad = "GPU Core"
			case "junction":
				s.Ad = "GPU Hot Spot"
			case "mem", "vram":
				s.Ad = "GPU Memory"
			}
		case "Fan":
			s.Ad = "GPU Fan"
		case "Power":
			s.Ad = "GPU Package"
		case "Clock":
			if s.Ad == "mclk" {
				s.Ad = "GPU Memory"
			} else {
				s.Ad = "GPU Core"
			}
		case "Voltage":
			s.Ad = "GPU " + s.Ad
		}
		var v bool
		for _, e := range d.S {
			v = v || (e.Tur == s.Tur && e.Ad == s.Ad)
		} // power1_average ile power1_input bir arada olabilir
		if !v {
			d.S = append(d.S, s)
		}
	}
	return h2
}

// Çekirdeğin gpu_metrics başlığı: 1.x ayrı kart, 2.x ve 3.x işlemcinin içindeki grafik
func amdTumlesik(a string) bool {
	b, err := os.ReadFile(kok + a + "/gpu_metrics")
	return err == nil && len(b) > 3 && b[2] >= 2
}

func amd(a, g string, i int, uyku bool, ch []*hwmon) *Donanim {
	d := &Donanim{ID: fmt.Sprintf("/gpu-amd/%d", i), Resim: "ati"}
	if !uyku && amdTumlesik(a) {
		d.Ad = "AMD Radeon Graphics"
	} else {
		d.Ad = pciAd("1002", a, "AMD Radeon")
	}
	if uyku {
		return d
	}
	d.ekle("Load", "GPU Core", sayi(a+"/gpu_busy_percent"))
	kartHwmon(d, g, ch)
	d.ekle("Data", "GPU Memory Used", sayi(a+"/mem_info_vram_used"))
	d.ekle("Data", "GPU Memory Total", sayi(a+"/mem_info_vram_total"))
	return d
}

func intel(y, a, g string, i int, uyku bool, ch []*hwmon) *Donanim {
	d := &Donanim{ID: fmt.Sprintf("/gpu-intel-integrated/%d", i), Ad: pciAd("8086", a, "Intel Graphics"), Resim: "intel"}
	for _, h := range ch {
		if h.aygit == g && (h.ad == "i915" || h.ad == "xe") {
			d.ID = fmt.Sprintf("/gpu-intel-discrete/%d", i)
		}
	}
	if uyku {
		return d
	}
	kartHwmon(d, g, ch)
	// Yük: grafik biriminin uykuda geçirmediği süre. Gerçek yükten biraz yüksek çıkabilir.
	for _, f := range []string{y + "/gt/gt0/rc6_residency_ms", y + "/power/rc6_residency_ms", a + "/tile0/gt0/gtidle/idle_residency_ms"} {
		if v := sayi(f); !math.IsNaN(v) {
			d.ekle("Load", "GPU Core", math.Max(0, 100-math.Min(100, hiz(d.ID+"/rc6", v)/10)))
			break
		}
	}
	for _, f := range []string{y + "/gt/gt0/rps_act_freq_mhz", y + "/gt_act_freq_mhz", a + "/tile0/gt0/freq0/act_freq"} {
		if v := sayi(f); !math.IsNaN(v) {
			d.ekle("Clock", "GPU Core", v)
			break
		}
	}
	for _, h := range ch { // ayrı Arc kartlar watt yerine toplam enerji verir
		if h.aygit != g {
			continue
		}
		for _, n := range []string{"energy1_input", "energy2_input"} {
			if v := sayi(h.yol + "/" + n); !math.IsNaN(v) {
				d.ekle("Power", "GPU Package", hiz(d.ID+"/e", v)/1e6)
				break
			}
		}
	}
	return d
}

// ---- Kart adı: dağıtımın pci.ids dosyasından ----
var pciOn = map[string]string{}
var koseli = regexp.MustCompile(`\[(.+)\]`)

func pciAd(satici, a, yedek string) string {
	if u := oku(a + "/product_name"); u != "" {
		return u
	}
	ayg := strings.TrimPrefix(oku(a+"/device"), "0x")
	k := satici + ayg
	if v, ok := pciOn[k]; ok {
		return v
	}
	ad := yedek
	for _, f := range []string{"/usr/share/hwdata/pci.ids", "/usr/share/misc/pci.ids", "/var/lib/pciutils/pci.ids"} {
		b, err := os.Open(kok + f)
		if err != nil {
			continue
		}
		s := bufio.NewScanner(b)
		ic := false
		for s.Scan() {
			t := s.Text()
			if t == "" || t[0] == '#' {
				continue
			}
			if t[0] != '\t' {
				ic = strings.HasPrefix(t, satici+" ")
				continue
			}
			if ic && strings.HasPrefix(t, "\t"+ayg+" ") {
				ad = strings.TrimSpace(t[len(ayg)+1:])
				if m := koseli.FindStringSubmatch(ad); m != nil {
					ad = m[1]
				}
				on := map[string]string{"1002": "AMD ", "8086": "Intel ", "10de": "NVIDIA "}[satici]
				if !strings.HasPrefix(ad, strings.TrimSpace(on)) {
					ad = on + ad
				}
				break
			}
		}
		b.Close()
		break
	}
	pciOn[k] = ad
	return ad
}

// ---- NVIDIA ----
// nvidia-smi sürücüyle gelir. Her saniye yeniden başlatmak yerine tek kopya açık kalır,
// panele 15 saniye kimse bakmazsa kapanır.
type nvidia struct {
	k    sync.Mutex
	p    *exec.Cmd
	son  map[string][]string
	sira []string
	an   time.Time
	dene time.Time
}

var nv nvidia
var nvAlan = []string{"pci.bus_id", "name", "utilization.gpu", "temperature.gpu", "clocks.gr", "power.draw", "fan.speed", "memory.used", "memory.total"}

func (n *nvidia) yok() bool { _, err := exec.LookPath("nvidia-smi"); return err != nil }

func (n *nvidia) baslat() {
	c := exec.Command("nvidia-smi", "--query-gpu="+strings.Join(nvAlan, ","), "--format=csv,noheader,nounits", "-l", "1")
	c.Env = append(os.Environ(), "LC_ALL=C")
	// Setpgid verilmez: uçbirimdeki Ctrl+C ikisini de kapatsın
	c.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	o, err := c.StdoutPipe()
	if err != nil || c.Start() != nil {
		return
	}
	n.p = c
	go func() {
		s := bufio.NewScanner(o)
		for s.Scan() {
			f := strings.Split(s.Text(), ",")
			if len(f) != len(nvAlan) {
				continue
			}
			for i := range f {
				f[i] = strings.TrimSpace(f[i])
			}
			n.k.Lock()
			if n.son[f[0]] == nil {
				n.sira = append(n.sira, f[0])
			}
			n.son[f[0]], n.an = f, time.Now()
			n.k.Unlock()
		}
		c.Wait()
		n.k.Lock()
		if n.p == c {
			n.p = nil
		}
		n.k.Unlock()
	}()
	go func() {
		for {
			time.Sleep(3 * time.Second)
			veriKilit.Lock()
			bos := time.Since(veriSoran) > 15*time.Second
			veriKilit.Unlock()
			n.k.Lock()
			bitti := n.p != c
			n.k.Unlock()
			if bitti {
				return
			}
			if bos {
				n.durdur()
				return
			}
		}
	}()
}

func (n *nvidia) durdur() {
	n.k.Lock()
	defer n.k.Unlock()
	if n.p != nil {
		n.p.Process.Kill()
		n.p = nil
	}
}

func (n *nvidia) oku(uyanik bool) []*Donanim {
	if n.yok() {
		return nil
	}
	n.k.Lock()
	if n.son == nil {
		n.son = map[string][]string{}
	}
	ilk := false
	if n.p == nil && uyanik && time.Since(n.dene) > 5*time.Second {
		n.dene, ilk = time.Now(), true
		n.baslat()
	}
	bekliyor := ilk && len(n.son) == 0
	n.k.Unlock()
	for i := 0; bekliyor && i < 30; i++ { // ilk satır gelene kadar en çok 1,5 sn
		time.Sleep(50 * time.Millisecond)
		n.k.Lock()
		bekliyor = len(n.son) == 0 && n.p != nil
		n.k.Unlock()
	}
	n.k.Lock()
	defer n.k.Unlock()
	l := []*Donanim{}
	for i, k := range n.sira {
		f := n.son[k]
		d := &Donanim{ID: fmt.Sprintf("/gpu-nvidia/%d", i), Ad: f[1], Resim: "nvidia"}
		if !strings.HasPrefix(d.Ad, "NVIDIA") {
			d.Ad = "NVIDIA " + d.Ad
		}
		if time.Since(n.an) < 5*time.Second {
			s := func(i int) float64 {
				v, err := strconv.ParseFloat(f[i], 64)
				if err != nil {
					return math.NaN()
				}
				return v
			}
			d.ekle("Load", "GPU Core", s(2))
			d.ekle("Temperature", "GPU Core", s(3))
			d.ekle("Clock", "GPU Core", s(4))
			d.ekle("Power", "GPU Package", s(5))
			d.ekle("Control", "GPU Fan", s(6)) // NVIDIA Linux'ta devir değil yüzde verir
			d.ekle("Data", "GPU Memory Used", s(7)*1024*1024)
			d.ekle("Data", "GPU Memory Total", s(8)*1024*1024)
		}
		l = append(l, d)
	}
	return l
}
