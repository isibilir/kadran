package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// ---- FPS: MangoHud'un günlük dosyasından ----
// "kadran oyun <komut>" oyunu MangoHud ile başlatır, MangoHud kareleri kendi günlüğüne yazar, Kadran yalnızca o dosyayı okur.

func mangoVar() bool {
	if _, err := exec.LookPath("mangohud"); err == nil {
		return true
	}
	for _, d := range []string{"/usr/share/vulkan/implicit_layer.d", "/usr/local/share/vulkan/implicit_layer.d"} {
		if l, _ := filepath.Glob(d + "/MangoHud*.json"); len(l) > 0 {
			return true
		}
	}
	return false
}

func oyunBaslat(a []string) error {
	if len(a) == 0 {
		return fmt.Errorf("kadran oyun <command>")
	}
	yol, err := exec.LookPath(a[0])
	if err != nil {
		return err
	}
	env := os.Environ()
	// Hata olursa oyun yine de açılır, yalnızca FPS gelmez
	if d := fpsKlasoru(); mangoVar() && os.MkdirAll(d, 0o700) == nil {
		fpsTemizle()
		ayar := "autostart_log=1,log_interval=100,log_duration=0,output_folder=" + d
		if eski := os.Getenv("MANGOHUD_CONFIG"); eski != "" {
			ayar = eski + "," + ayar
		} else if kendiMango() {
			ayar = "read_cfg," + ayar // kullanıcının kendi MangoHud görünümü kalsın
		} else {
			ayar = "no_display," + ayar
		}
		env = append(env, "MANGOHUD=1", "MANGOHUD_CONFIG="+ayar)
		// Steam'in kendisi açılıyorsa OpenGL eklentisi yüklenmez, içinden açılan Vulkan oyunları ölçülür
		if m, err := exec.LookPath("mangohud"); err == nil && filepath.Base(a[0]) != "steam" {
			yol, a = m, append([]string{"mangohud"}, a...)
		}
	}
	return syscall.Exec(yol, a, env)
}

func kendiMango() bool {
	_, err := os.Stat(filepath.Join(evKlasor("XDG_CONFIG_HOME", ".config"), "MangoHud", "MangoHud.conf"))
	return err == nil || os.Getenv("MANGOHUD_CONFIGFILE") != ""
}

// Bir günden eski günlükleri siler
func fpsTemizle() {
	l, _ := filepath.Glob(fpsKlasoru() + "/*.csv")
	for _, f := range l {
		if s, err := os.Stat(f); err == nil && time.Since(s.ModTime()) > 24*time.Hour {
			os.Remove(f)
		}
	}
}

var gunlukAd = regexp.MustCompile(`^(.+)_\d{4}-\d\d-\d\d_\d\d-\d\d-\d\d\.csv$`)

func fpsOku() map[string]any {
	l, _ := filepath.Glob(fpsKlasoru() + "/*.csv")
	son, ad := "", ""
	var an time.Time
	for _, f := range l {
		m := gunlukAd.FindStringSubmatch(filepath.Base(f))
		s, err := os.Stat(f)
		if m != nil && err == nil && s.ModTime().After(an) {
			son, ad, an = f, m[1], s.ModTime()
		}
	}
	if son != "" && time.Since(an) < 3*time.Second {
		if v := sonFps(son); v > 0 {
			return map[string]any{"state": "ok", "app": ad, "fps": math.Round(v*10) / 10, "ms": math.Round(1e5/v) / 100}
		}
	}
	if mangoVar() {
		return map[string]any{"state": "bekliyor"}
	}
	return map[string]any{"state": "yok"}
}

// Son 1 saniyedeki örneklerin ortalaması (süre üzerinden, harmonik)
func sonFps(f string) float64 {
	d, err := os.Open(f)
	if err != nil {
		return 0
	}
	defer d.Close()
	s, _ := d.Stat()
	bas := max(0, s.Size()-4096)
	b := make([]byte, 4096)
	n, err := d.ReadAt(b, bas)
	if err != nil && err != io.EOF {
		return 0
	}
	t := string(b[:n])
	sat := strings.Split(t[:strings.LastIndex(t, "\n")+1], "\n")
	if bas > 0 && len(sat) > 0 {
		sat = sat[1:] // yarım satır
	}
	top, adet := 0., 0.
	for i := len(sat) - 1; i >= 0 && adet < 10; i-- {
		a, _, ok := strings.Cut(sat[i], ",")
		if !ok {
			continue
		}
		v, err := strconv.ParseFloat(a, 64)
		if err != nil {
			break // başlık satırı
		}
		if v > 0 {
			top += 1 / v
			adet++
		}
	}
	if adet == 0 {
		return 0
	}
	return adet / top
}

// ---- O an ne yapılıyor: oyun, video düzenleme, 3D ----
// Yalnızca işlem adına ve komut satırına bakılır. Listede olmayan programların adı tablete gönderilmez.
var araclar = map[string][2]string{
	"resolve": {"video", "DaVinci Resolve"}, "kdenlive": {"video", "Kdenlive"}, "shotcut": {"video", "Shotcut"}, "openshot-qt": {"video", "OpenShot"},
	"flowblade": {"video", "Flowblade"}, "pitivi": {"video", "Pitivi"}, "olive-editor": {"video", "Olive"}, "lightworks": {"video", "Lightworks"}, "natron": {"video", "Natron"},
	"ghb": {"kodla", "HandBrake"}, "handbrakecli": {"kodla", "HandBrake"}, "ffmpeg": {"kodla", "FFmpeg"}, "melt": {"kodla", "MLT"},
	"blender": {"3d", "Blender"}, "maya.bin": {"3d", "Maya"}, "houdini": {"3d", "Houdini"}, "houdinifx": {"3d", "Houdini"}, "hindie": {"3d", "Houdini"},
	"unrealeditor": {"3d", "Unreal Editor"}, "unity": {"3d", "Unity"}, "godot": {"3d", "Godot"}, "freecad": {"3d", "FreeCAD"}, "keyshot": {"3d", "KeyShot"},
}
var oyunDegil = regexp.MustCompile(`(?i)^(proton|steamlinuxruntime|steam linux runtime|steamworks|steamvr|wallpaper_engine|ue_|lossless scaling)`)

type surec struct {
	gor      time.Time
	tur, ad  string
	cpu, pct float64
	an       time.Time
}

var etkinKilit sync.Mutex
var surecler = map[int]*surec{}
var etkinAn time.Time
var etkinSon = []map[string]any{}

func tani(pid int) (string, string) {
	d := fmt.Sprintf("/proc/%d", pid)
	ham := oku(d + "/cmdline")
	if ham == "" {
		return "", ""
	}
	arg := strings.Split(strings.TrimRight(ham, "\x00"), "\x00")
	// Steam her oyunu "reaper SteamLaunch AppId=N -- ..." ile başlatır
	for i := 1; i+1 < len(arg) && i < 4; i++ {
		if arg[i] == "SteamLaunch" && strings.HasPrefix(arg[i+1], "AppId=") {
			if ad := steamAd(arg[i+1][6:]); ad != "" {
				if oyunDegil.MatchString(ad) {
					return "", ""
				}
				return "oyun", ad
			}
			s := arg[len(arg)-1]
			return "oyun", strings.TrimSuffix(s[strings.LastIndexAny(s, `/\`)+1:], filepath.Ext(s))
		}
	}
	if ad, ok := strings.CutPrefix(arg[0], "lutris-wrapper: "); ok {
		return "oyun", ad
	}
	p := strings.ReplaceAll(arg[0], `\`, "/")
	k := strings.ToLower(p)
	for _, g := range []string{"/steamapps/common/", "/games/heroic/"} {
		i := strings.Index(k, g)
		if i < 0 || len(k) != len(p) {
			continue
		}
		ad, _, alt := strings.Cut(p[i+len(g):], "/")
		if !alt || oyunDegil.MatchString(ad) {
			return "", ""
		}
		if g == "/steamapps/common/" {
			if s := steamKlasorAd(ad); s != "" {
				ad = s
			}
		}
		return "oyun", ad
	}
	for _, n := range []string{strings.ToLower(oku(d + "/comm")), k[strings.LastIndex(k, "/")+1:]} {
		if t, ok := araclar[n]; ok {
			return t[0], t[1]
		}
	}
	return "", ""
}

func etkinlik(f map[string]any) []map[string]any {
	etkinKilit.Lock()
	defer etkinKilit.Unlock()
	if time.Since(etkinAn) < 2*time.Second {
		return etkinSon
	}
	etkinAn = time.Now()
	e, _ := os.ReadDir(kok + "/proc")
	var simdi = map[int]*surec{}
	type top struct{ tur, ad string }
	pay := map[top]float64{}
	for _, x := range e {
		pid, err := strconv.Atoi(x.Name())
		if err != nil {
			continue
		}
		s := surecler[pid]
		// İşlem ilk saniyelerde kimlik değiştirebilir (exec), sonra yeniden bakılmaz
		if s == nil {
			s = &surec{gor: time.Now()}
		}
		if time.Since(s.gor) < 15*time.Second || s.tur != "" {
			s.tur, s.ad = tani(pid)
		}
		simdi[pid] = s
		if s.tur == "" {
			continue
		}
		t := oku(fmt.Sprintf("/proc/%d/stat", pid))
		if i := strings.LastIndex(t, ")"); i > 0 {
			if a := strings.Fields(t[i+1:]); len(a) > 13 {
				u, _ := strconv.ParseFloat(a[11], 64)
				c, _ := strconv.ParseFloat(a[12], 64)
				if dt := time.Since(s.an).Seconds(); !s.an.IsZero() && dt > 0 {
					s.pct = math.Max(0, math.Min(100, (u+c-s.cpu)/dt/float64(max(1, len(isl.cek))))) // 100 tik = 1 sn
				}
				s.cpu, s.an = u+c, time.Now()
			}
		}
		pay[top{s.tur, s.ad}] += s.pct
	}
	surecler = simdi
	l := []map[string]any{}
	oyun := false
	for k, p := range pay {
		// Öndeki pencere Wayland'de bilinemez: oyun açıksa önde sayılır
		l = append(l, map[string]any{"k": k.tur, "n": k.ad, "f": k.tur == "oyun", "c": math.Round(p)})
		oyun = oyun || k.tur == "oyun"
	}
	if !oyun && f["state"] == "ok" {
		ad := strings.TrimSuffix(fmt.Sprint(f["app"]), ".exe")
		if _, arac := araclar[strings.ToLower(ad)]; !arac {
			l = append(l, map[string]any{"k": "oyun", "n": ad, "f": true, "c": 0})
		}
	}
	sort.Slice(l, func(i, j int) bool { return fmt.Sprint(l[i]["k"], l[i]["n"]) < fmt.Sprint(l[j]["k"], l[j]["n"]) })
	etkinSon = l
	return l
}

// ---- Steam'in kendi kaydından oyunun adı ----
var acf = regexp.MustCompile(`"(name|installdir|path)"\s+"([^"]*)"`)
var steamOn = map[string]string{}

func steamKlasorleri() []string {
	h, _ := os.UserHomeDir()
	o := []string{}
	for _, k := range []string{".steam/steam", ".local/share/Steam", ".var/app/com.valvesoftware.Steam/.local/share/Steam", "snap/steam/common/.local/share/Steam"} {
		d := filepath.Join(h, k, "steamapps")
		b, err := os.ReadFile(d + "/libraryfolders.vdf")
		if err != nil {
			continue
		}
		o = append(o, d)
		for _, m := range acf.FindAllStringSubmatch(string(b), -1) {
			if m[1] == "path" {
				o = append(o, filepath.Join(m[2], "steamapps"))
			}
		}
	}
	return o
}

func acfOku(f string) (ad, klasor string) {
	b, _ := os.ReadFile(f)
	for _, m := range acf.FindAllStringSubmatch(string(b), -1) {
		if m[1] == "name" && ad == "" {
			ad = m[2]
		} else if m[1] == "installdir" && klasor == "" {
			klasor = m[2]
		}
	}
	return
}

func steamAd(id string) string {
	if v, ok := steamOn[id]; ok {
		return v
	}
	ad := ""
	if _, err := strconv.ParseUint(id, 10, 64); err == nil {
		for _, k := range steamKlasorleri() {
			if ad, _ = acfOku(k + "/appmanifest_" + id + ".acf"); ad != "" {
				break
			}
		}
	}
	steamOn[id] = ad
	return ad
}

func steamKlasorAd(d string) string {
	if v, ok := steamOn["/"+d]; ok {
		return v
	}
	ad := ""
	for _, k := range steamKlasorleri() {
		l, _ := filepath.Glob(k + "/appmanifest_*.acf")
		for _, f := range l {
			if a, i := acfOku(f); strings.EqualFold(i, d) {
				ad = a
			}
		}
	}
	steamOn["/"+d] = ad
	return ad
}
