package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Değerler LibreHardwareMonitor'un data.json biçiminde verilir, böylece panel iki sistemde de aynıdır.
type Deger struct {
	Tur, Ad string
	V       float64
}
type Donanim struct {
	ID, Ad, Resim string
	S             []Deger
	Alt           []*Donanim
}

func (d *Donanim) ekle(tur, ad string, v float64) {
	if !math.IsNaN(v) && !math.IsInf(v, 0) {
		d.S = append(d.S, Deger{tur, ad, v})
	}
}

var grup = []struct{ tur, ad, birim string }{{"Voltage", "Voltages", "V"}, {"Current", "Currents", "A"}, {"Clock", "Clocks", "MHz"}, {"Temperature", "Temperatures", "°C"},
	{"Load", "Load", "%"}, {"Fan", "Fans", "RPM"}, {"Control", "Controls", "%"}, {"Power", "Powers", "W"}, {"Data", "Data", "B"}, {"Throughput", "Throughput", "B/s"}, {"Level", "Levels", "%"}}

var enYuksek = map[string]float64{}

type dugum map[string]any

func (d *Donanim) json() dugum {
	alt := []dugum{}
	for _, g := range grup {
		l := []dugum{}
		for _, s := range d.S {
			if s.Tur != g.tur {
				continue
			}
			id := d.ID + "/" + strings.ToLower(s.Tur) + "/" + s.Ad
			if e, ok := enYuksek[id]; !ok || s.V > e {
				enYuksek[id] = s.V
			}
			yaz := func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) + " " + g.birim }
			l = append(l, dugum{"Text": s.Ad, "Type": s.Tur, "SensorId": id, "Value": yaz(s.V), "Max": yaz(enYuksek[id]), "ImageURL": "", "Children": []dugum{}})
		}
		if len(l) > 0 {
			alt = append(alt, dugum{"Text": g.ad, "ImageURL": "", "Children": l})
		}
	}
	for _, x := range d.Alt {
		alt = append(alt, x.json())
	}
	return dugum{"Text": d.Ad, "HardwareId": d.ID, "ImageURL": "images_icon/" + d.Resim + ".png", "Children": alt}
}

// ---- Dosya okuma ----
func oku(y string) string { b, _ := os.ReadFile(kok + y); return strings.TrimSpace(string(b)) }
func sayi(y string) float64 {
	v, err := strconv.ParseFloat(oku(y), 64)
	if err != nil {
		return math.NaN()
	}
	return v
}
func ara(d string) []string {
	l, _ := filepath.Glob(kok + d)
	for i := range l {
		l[i] = strings.TrimPrefix(l[i], kok)
	}
	sort.Slice(l, func(i, j int) bool { return dogal(l[i], l[j]) })
	return l
}
func var_(y string) bool { _, err := os.Stat(kok + y); return err == nil }
func gercek(y string) string {
	r, err := filepath.EvalSymlinks(kok + y)
	if err != nil {
		return ""
	}
	k := kok
	if k != "" {
		k, _ = filepath.EvalSymlinks(k)
	}
	return strings.TrimPrefix(r, k)
}

// card2 < card10
func dogal(a, b string) bool {
	if len(a) != len(b) && strings.TrimRight(a, "0123456789") == strings.TrimRight(b, "0123456789") {
		return len(a) < len(b)
	}
	return a < b
}

// ---- Okuma döngüsü ----
// Arka planda sayaç çalışmaz: panel sormadıkça hiçbir şey okunmaz. Kaç ekran açık olursa olsun saniyede bir okunur.
var veriKilit sync.Mutex
var veriSon []byte
var veriAn, veriSoran time.Time

func veri() []byte {
	veriKilit.Lock()
	defer veriKilit.Unlock()
	veriSoran = time.Now()
	if veriSon != nil && time.Since(veriAn) < 900*time.Millisecond {
		return veriSon
	}
	if time.Since(veriAn) > 5*time.Second { // ilk okuma: hızlar iki okumanın farkından çıkar
		topla()
		time.Sleep(250 * time.Millisecond)
	}
	b, _ := json.Marshal(dugum{"id": 0, "Text": "Sensor", "Children": []dugum{topla()}})
	veriSon, veriAn = b, time.Now()
	return b
}

func topla() dugum {
	ad, _ := os.Hostname()
	if ad == "" {
		ad = "Linux"
	}
	ch := hwmonlar()
	l := []*Donanim{islemci(ch)}
	l = append(l, bellek()...)
	l = append(l, ekranKartlari(ch)...)
	l = append(l, diskler(ch)...)
	l = append(l, aglar()...)
	l = append(l, anakart(ch)...)
	k := []dugum{}
	for _, d := range l {
		if d != nil {
			k = append(k, d.json())
		}
	}
	return dugum{"Text": ad, "ImageURL": "images_icon/computer.png", "Children": k}
}

// ---- Sayaçtan hız ----
type onceki struct {
	v float64
	t time.Time
}

var sayaclar = map[string]onceki{}

func hiz(k string, v float64) float64 {
	n := time.Now()
	o, ok := sayaclar[k]
	sayaclar[k] = onceki{v, n}
	if dt := n.Sub(o.t).Seconds(); ok && dt > .05 && v >= o.v {
		return (v - o.v) / dt
	}
	return math.NaN()
}

// ---- hwmon ----
type hwmon struct {
	yol, ad, aygit string
	kullanildi     bool
}

func hwmonlar() []*hwmon {
	l := []*hwmon{}
	for _, y := range ara("/sys/class/hwmon/hwmon*") {
		if ad := oku(y + "/name"); ad != "" {
			l = append(l, &hwmon{yol: y, ad: ad, aygit: gercek(y + "/device")})
		}
	}
	return l
}
func (h *hwmon) etiket(s string) string { return oku(h.yol + "/" + s + "_label") }

var girdi = regexp.MustCompile(`^(temp|fan|in|power|curr|pwm|freq)(\d+)(?:_(input|average))?$`)

// Bölenler: çekirdek miliderece, milivolt, mikrowatt verir
var bolen = map[string]float64{"temp": 1000, "in": 1000, "power": 1e6, "curr": 1000, "fan": 1, "freq": 1e6}
var hwTur = map[string]string{"temp": "Temperature", "fan": "Fan", "in": "Voltage", "power": "Power", "curr": "Current", "freq": "Clock"}
var hwAd = map[string]string{"temp": "Temperature", "fan": "Fan", "in": "Voltage", "power": "Power", "curr": "Current", "freq": "Clock"}

func (h *hwmon) hepsi(d *Donanim) {
	h.kullanildi = true
	e, _ := os.ReadDir(kok + h.yol)
	ad := []string{}
	for _, x := range e {
		ad = append(ad, x.Name())
	}
	sort.Slice(ad, func(i, j int) bool {
		a, b := girdi.FindStringSubmatch(ad[i]), girdi.FindStringSubmatch(ad[j])
		if a == nil || b == nil {
			return ad[i] < ad[j]
		}
		if a[1] != b[1] {
			return a[1] < b[1]
		}
		x, _ := strconv.Atoi(a[2])
		y, _ := strconv.Atoi(b[2])
		return x < y
	})
	for _, n := range ad {
		m := girdi.FindStringSubmatch(n)
		if m == nil || m[1] == "pwm" || m[3] == "" {
			continue
		}
		v := sayi(h.yol+"/"+n) / bolen[m[1]]
		if m[1] == "temp" && (v <= -20 || v >= 125 || v == 0) { // bağlı olmayan uçlar
			continue
		}
		et := h.etiket(m[1] + m[2])
		if et == "" {
			et = hwAd[m[1]] + " #" + m[2]
		}
		if m[1] == "fan" && strings.EqualFold(strings.ReplaceAll(et, "_", " "), "cpu fan") {
			et = "CPU Fan"
		}
		d.ekle(hwTur[m[1]], et, v)
	}
}

// ---- İşlemci ----
type islemciBilgi struct {
	ad     string
	cek    map[int]int // iş parçacığı -> çekirdek sırası
	ilk    []int       // her çekirdeğin ilk iş parçacığı
	sira   map[int]int // iş parçacığının çekirdek içindeki sırası
	adet   int
	okundu time.Time
}

var isl islemciBilgi
var cpuOnce = map[int][2]float64{}

var adTemiz = regexp.MustCompile(`(?i)\((r|tm)\)| CPU\b|\bCPU | \d+-Core Processor| (Six|Eight|Quad|Dual|Twelve|Sixteen)-Core Processor| Processor$| @ .*| with Radeon.*| w/ Radeon.*`)

func islemciOku() {
	if time.Since(isl.okundu) < 5*time.Minute && !isl.okundu.IsZero() {
		return
	}
	isl = islemciBilgi{cek: map[int]int{}, sira: map[int]int{}, okundu: time.Now()}
	for _, s := range strings.Split(oku("/proc/cpuinfo"), "\n") {
		k, v, _ := strings.Cut(s, ":")
		if k = strings.TrimSpace(k); k == "model name" || (k == "Model" && isl.ad == "") {
			isl.ad = strings.Join(strings.Fields(adTemiz.ReplaceAllString(v, " ")), " ")
			if k == "model name" {
				break
			}
		}
	}
	if isl.ad == "" {
		isl.ad = "CPU (" + runtime.GOARCH + ")"
	}
	type p struct{ cpu, paket, cek int }
	l := []p{}
	for _, y := range ara("/sys/devices/system/cpu/cpu[0-9]*") {
		n, err := strconv.Atoi(strings.TrimPrefix(filepath.Base(y), "cpu"))
		if err != nil || !var_(y+"/topology/core_id") {
			continue
		}
		l = append(l, p{n, int(sifirla(sayi(y + "/topology/physical_package_id"))), int(sifirla(sayi(y + "/topology/core_id")))})
	}
	sort.SliceStable(l, func(i, j int) bool {
		a, b := l[i], l[j]
		if a.paket != b.paket {
			return a.paket < b.paket
		}
		if a.cek != b.cek {
			return a.cek < b.cek
		}
		return a.cpu < b.cpu
	})
	for i, x := range l {
		if i == 0 || l[i-1].paket != x.paket || l[i-1].cek != x.cek {
			isl.adet++
			isl.ilk = append(isl.ilk, x.cpu)
			isl.sira[x.cpu] = 1
		} else {
			isl.sira[x.cpu] = isl.sira[l[i-1].cpu] + 1
		}
		isl.cek[x.cpu] = isl.adet
	}
}
func sifirla(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return v
}

func islemci(ch []*hwmon) *Donanim {
	islemciOku()
	d := &Donanim{ID: "/cpu/0", Ad: isl.ad, Resim: "cpu"}
	type cy struct {
		cek, sira int
		v         float64
	}
	cl := []cy{}
	for _, s := range strings.Split(oku("/proc/stat"), "\n") {
		f := strings.Fields(s)
		if len(f) < 6 || !strings.HasPrefix(f[0], "cpu") {
			continue
		}
		no := -1
		if f[0] != "cpu" {
			no, _ = strconv.Atoi(f[0][3:])
		}
		top, bos := 0., 0.
		for i, x := range f[1:] {
			if i > 7 {
				break
			} // guest süreleri user içinde zaten sayılır
			v, _ := strconv.ParseFloat(x, 64)
			top += v
			if i == 3 || i == 4 {
				bos += v
			}
		}
		o, ok := cpuOnce[no]
		cpuOnce[no] = [2]float64{top, bos}
		if !ok {
			continue
		}
		y := 0. // sayaç ilerlemediyse çekirdek boştadır
		if top > o[0] {
			y = math.Max(0, math.Min(100, 100*(1-(bos-o[1])/(top-o[0]))))
		}
		if no < 0 {
			d.ekle("Load", "CPU Total", y)
		} else if c := isl.cek[no]; c > 0 {
			cl = append(cl, cy{c, isl.sira[no], y})
		} else {
			cl = append(cl, cy{no + 1, 1, y})
		}
	}
	sort.Slice(cl, func(i, j int) bool {
		if cl[i].cek != cl[j].cek {
			return cl[i].cek < cl[j].cek
		}
		return cl[i].sira < cl[j].sira
	})
	for _, c := range cl {
		d.ekle("Load", fmt.Sprintf("CPU Core #%d Thread #%d", c.cek, c.sira), c.v)
	}
	saat := false
	for i, c := range isl.ilk {
		if v := sayi(fmt.Sprintf("/sys/devices/system/cpu/cpu%d/cpufreq/scaling_cur_freq", c)) / 1000; !math.IsNaN(v) {
			d.ekle("Clock", fmt.Sprintf("Core #%d", i+1), v)
			saat = true
		}
	}
	if !saat {
		i := 0
		for _, s := range strings.Split(oku("/proc/cpuinfo"), "\n") {
			if strings.HasPrefix(s, "cpu MHz") {
				_, v, _ := strings.Cut(s, ":")
				if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil && (isl.sira[i] <= 1) {
					d.ekle("Clock", fmt.Sprintf("Core #%d", max(isl.cek[i], 1)), f)
				}
				i++
			}
		}
	}
	isicaklik(d, ch)
	d.ekle("Power", "Package", paketGucu())
	return d
}

func isicaklik(d *Donanim, ch []*hwmon) {
	bulundu := false
	for _, h := range ch {
		if h.ad != "k10temp" && h.ad != "zenpower" && h.ad != "coretemp" && h.ad != "cpu_thermal" && h.ad != "soc_thermal" {
			continue
		}
		h.kullanildi = true
		g := &Donanim{}
		h.hepsi(g)
		tctl := math.NaN()
		for _, s := range g.S {
			if s.Tur != "Temperature" {
				continue
			}
			bulundu = true
			switch {
			case s.Ad == "Tdie":
				tctl = s.V
			case s.Ad == "Tctl":
				if math.IsNaN(tctl) {
					tctl = s.V
				}
			case strings.HasPrefix(s.Ad, "Tccd"):
				d.ekle("Temperature", "CCD"+s.Ad[4:]+" (Tdie)", s.V)
			case strings.HasPrefix(s.Ad, "Package id"):
				d.ekle("Temperature", "CPU Package", s.V)
			case strings.HasPrefix(s.Ad, "Core "):
				d.ekle("Temperature", "CPU Core #"+s.Ad[5:], s.V)
			default:
				d.ekle("Temperature", "CPU "+s.Ad, s.V)
			}
		}
		d.ekle("Temperature", "Core (Tctl/Tdie)", tctl)
	}
	if bulundu {
		return
	}
	for _, z := range ara("/sys/class/thermal/thermal_zone*") { // ARM kartlar ve bazı dizüstüler
		t := strings.ToLower(oku(z + "/type"))
		if t == "x86_pkg_temp" || strings.Contains(t, "cpu") {
			d.ekle("Temperature", "CPU Package", sayi(z+"/temp")/1000)
			return
		}
	}
}

// ---- Bellek ----
func bellek() []*Donanim {
	m := map[string]float64{}
	for _, s := range strings.Split(oku("/proc/meminfo"), "\n") {
		if f := strings.Fields(s); len(f) > 1 {
			v, _ := strconv.ParseFloat(f[1], 64)
			m[strings.TrimSuffix(f[0], ":")] = v * 1024
		}
	}
	t := m["MemTotal"]
	if t == 0 {
		return nil
	}
	u := t - m["MemAvailable"]
	r := &Donanim{ID: "/ram", Ad: "Total Memory", Resim: "ram"}
	r.ekle("Load", "Memory", 100*u/t)
	r.ekle("Data", "Memory Used", u)
	r.ekle("Data", "Memory Available", m["MemAvailable"])
	l := []*Donanim{r}
	if sw := m["SwapTotal"]; sw > 0 {
		su := u + sw - m["SwapFree"]
		v := &Donanim{ID: "/vram", Ad: "Virtual Memory", Resim: "ram"}
		v.ekle("Load", "Memory", 100*su/(t+sw))
		v.ekle("Data", "Memory Used", su)
		l = append(l, v)
	}
	// Takılı modül sayısı, güç tahmini için (systemd'nin kaydından)
	u2 := oku("/run/udev/data/+dmi:id")
	for i := 0; i < 32 && u2 != ""; i++ {
		if regexp.MustCompile(fmt.Sprintf(`(?m)^E:MEMORY_DEVICE_%d_SIZE=[1-9]`, i)).MatchString(u2) {
			l = append(l, &Donanim{ID: fmt.Sprintf("/memory/dimm/%d", i), Ad: fmt.Sprintf("DIMM #%d", i+1), Resim: "ram"})
		}
	}
	return l
}

// ---- Diskler ----
var atla = regexp.MustCompile(`^(loop|ram|zram|dm-|md|sr|fd|nbd|zd)|^nvme\d+c\d+n`)
var statfs = func(y string) (kul, top float64) {
	var s syscall.Statfs_t
	if syscall.Statfs(y, &s) != nil {
		return 0, 0
	}
	return float64(s.Blocks-s.Bfree) * float64(s.Bsize), float64(s.Blocks) * float64(s.Bsize)
}

type bekle struct {
	v float64
	t time.Time
}

var disksic = map[string]bekle{}
var doluluk map[string][2]float64
var dolulukKok string
var dolulukAn time.Time

// Bölüm, LVM ve LUKS aygıtından fiziksel diske
func fiziksel(n string, derin int) []string {
	y := "/sys/class/block/" + n
	if derin > 6 || !var_(y) {
		return nil
	}
	o := []string{}
	for _, s := range ara(y + "/slaves/*") {
		o = append(o, fiziksel(filepath.Base(s), derin+1)...)
	}
	if len(o) > 0 {
		return o
	}
	if var_(y + "/partition") {
		return []string{filepath.Base(filepath.Dir(gercek(y)))}
	}
	return []string{n}
}

func dolulukOku() {
	if time.Since(dolulukAn) < 15*time.Second {
		return
	}
	dolulukAn, doluluk, dolulukKok = time.Now(), map[string][2]float64{}, ""
	gor := map[string]bool{}
	for _, s := range strings.Split(oku("/proc/self/mountinfo"), "\n") {
		a, b, ok := strings.Cut(s, " - ")
		f, g := strings.Fields(a), strings.Fields(b)
		if !ok || len(f) < 5 || len(g) < 2 || !strings.HasPrefix(g[1], "/dev/") {
			continue
		}
		nokta := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\134`, `\`).Replace(f[4])
		n := filepath.Base(g[1])
		if r := gercek(g[1]); r != "" {
			n = filepath.Base(r)
		} // /dev/mapper/x -> dm-0
		ds := fiziksel(n, 0)
		if nokta == "/" && len(ds) > 0 {
			dolulukKok = ds[0]
		}
		if gor[n] || len(ds) == 0 {
			continue
		}
		gor[n] = true
		k, t := statfs(nokta)
		for _, d := range ds {
			x := doluluk[d]
			doluluk[d] = [2]float64{x[0] + k, x[1] + t}
		}
	}
}

func diskler(ch []*hwmon) []*Donanim {
	dolulukOku()
	st := map[string][]string{}
	for _, s := range strings.Split(oku("/proc/diskstats"), "\n") {
		if f := strings.Fields(s); len(f) >= 13 {
			st[f[2]] = f[3:]
		}
	}
	l := []*Donanim{}
	for _, y := range ara("/sys/block/*") {
		n := filepath.Base(y)
		if atla.MatchString(n) || sayi(y+"/size") == 0 || oku(y+"/removable") == "1" {
			continue
		}
		ay := gercek(y + "/device")
		tur := "ssd"
		switch {
		case strings.HasPrefix(n, "nvme"):
			tur = "nvme"
		case strings.Contains(ay, "/usb"):
			tur = "usb"
		case oku(y+"/queue/rotational") == "1" && strings.HasPrefix(n, "sd"):
			tur = "rotational"
		}
		ad := oku(y + "/device/model")
		if ad == "" {
			ad = "Disk " + n
		}
		d := &Donanim{ID: "/" + tur + "/" + n, Ad: ad, Resim: "hdd"}
		if x := doluluk[n]; x[1] > 0 {
			d.ekle("Load", "Used Space", 100*x[0]/x[1])
		}
		if f := st[n]; f != nil {
			p := func(i int) float64 { v, _ := strconv.ParseFloat(f[i], 64); return v }
			d.ekle("Load", "Total Activity", math.Min(100, hiz(n+"/a", p(9))/10))
			d.ekle("Throughput", "Read Rate", hiz(n+"/r", p(2)*512))
			d.ekle("Throughput", "Write Rate", hiz(n+"/w", p(6)*512))
		}
		for _, h := range ch {
			if (h.ad != "nvme" && h.ad != "drivetemp") || ay == "" || (h.aygit != ay && !strings.HasPrefix(ay, h.aygit+"/")) {
				continue
			}
			h.kullanildi = true
			// Sık sormak bazı sabit disklerin uykuya geçmesini geciktirir
			sure := 5 * time.Second
			if h.ad == "drivetemp" {
				sure = time.Minute
			}
			c, ok := disksic[n]
			if !ok || time.Since(c.t) > sure {
				c = bekle{sayi(h.yol+"/temp1_input") / 1000, time.Now()}
				disksic[n] = c
			}
			d.ekle("Temperature", "Temperature", c.v)
		}
		if n == dolulukKok {
			l = append([]*Donanim{d}, l...)
		} else {
			l = append(l, d)
		}
	}
	for _, h := range ch {
		if h.ad == "nvme" || h.ad == "drivetemp" {
			h.kullanildi = true
		}
	}
	return l
}

// ---- Ağ ----
func aglar() []*Donanim {
	hep, fiz := []*Donanim{}, []*Donanim{}
	for _, y := range ara("/sys/class/net/*") {
		n := filepath.Base(y)
		if n == "lo" || !var_(y+"/statistics/rx_bytes") || regexp.MustCompile(`^(docker|veth|br-|virbr|vnet|tun|tap|wg|tailscale|bond|dummy)`).MatchString(n) {
			continue
		}
		ad := "Ethernet"
		if var_(y+"/wireless") || var_(y+"/phy80211") {
			ad = "Wi-Fi"
		}
		d := &Donanim{ID: "/nic/" + n, Ad: ad + " (" + n + ")", Resim: "nic"}
		d.ekle("Throughput", "Download Speed", hiz(n+"/rx", sayi(y+"/statistics/rx_bytes")))
		d.ekle("Throughput", "Upload Speed", hiz(n+"/tx", sayi(y+"/statistics/tx_bytes")))
		hep = append(hep, d)
		if var_(y + "/device") {
			fiz = append(fiz, d)
		}
	}
	if len(fiz) > 0 {
		return fiz
	}
	return hep
}

// ---- Anakart ve geri kalan sensörler ----
func anakart(ch []*hwmon) []*Donanim {
	ad := strings.TrimSpace(oku("/sys/class/dmi/id/board_vendor") + " " + oku("/sys/class/dmi/id/board_name"))
	if ad == "" {
		ad = oku("/proc/device-tree/model")
	}
	if ad == "" {
		ad = "Motherboard"
	}
	m := &Donanim{ID: "/motherboard", Ad: strings.Trim(ad, "\x00"), Resim: "mainboard"}
	l := []*Donanim{m}
	for _, h := range ch {
		if h.kullanildi || regexp.MustCompile(`^(BAT|hidpp_battery|AC|ucsi_)`).MatchString(h.ad) {
			continue
		}
		d := &Donanim{ID: "/lpc/" + h.ad + "/" + filepath.Base(h.aygit), Ad: h.ad, Resim: "chip"}
		h.hepsi(d)
		if len(d.S) == 0 {
			continue
		}
		if h.ad == "corsairpsu" {
			d.Resim, d.Ad = "power-supply", "Corsair PSU"
			l = append(l, d)
			continue
		}
		m.Alt = append(m.Alt, d)
	}
	for _, y := range ara("/sys/class/power_supply/BAT*") {
		d := &Donanim{ID: "/battery/" + filepath.Base(y), Ad: strings.TrimSpace("Battery " + oku(y+"/model_name")), Resim: "battery"}
		d.ekle("Level", "Charge Level", sayi(y+"/capacity"))
		g := sayi(y+"/power_now") / 1e6
		if math.IsNaN(g) {
			g = sayi(y+"/current_now") / 1e6 * sayi(y+"/voltage_now") / 1e6
		}
		d.ekle("Power", "Charge/Discharge Rate", math.Abs(g))
		l = append(l, d)
	}
	return l
}
