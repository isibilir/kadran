package main

import (
	"context"
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed paket/kadran.desktop
var masaustu string

// Windows'taki Kadran ve kurulum pencerelerinin karşılığı: yalnızca bu bilgisayarda açılan /pencere sayfası.

func benimYol() string {
	y, err := os.Executable()
	if err != nil {
		return "kadran"
	}
	return y
}
func paketli() bool { return strings.HasPrefix(benimYol(), "/usr/") }
func menuDosyasi() string {
	return filepath.Join(evKlasor("XDG_DATA_HOME", ".local/share"), "applications", "kadran.desktop")
}
func evKopya() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "bin", "kadran")
}

// Steam'e yazılacak komut: pakette yalın ad, arşivden kurulanda tam yol
func oyunKomutu() string {
	if paketli() {
		return "kadran oyun %command%"
	}
	y := benimYol()
	if _, err := os.Stat(evKopya()); err == nil {
		y = evKopya()
	}
	return `"` + y + `" oyun %command%`
}

func mangoKomutu() string {
	for _, p := range [][2]string{{"apt", "sudo apt install mangohud"}, {"rpm-ostree", "rpm-ostree install mangohud"}, {"dnf", "sudo dnf install mangohud"}, {"pacman", "sudo pacman -S mangohud"}, {"zypper", "sudo zypper install mangohud"}} {
		if _, err := exec.LookPath(p[0]); err == nil {
			return p[1]
		}
	}
	return "mangohud"
}

type adim struct {
	Id    string `json:"id"`
	Ad    string `json:"ad"`
	Acik  string `json:"acik"`
	Durum string `json:"durum"`
	Var   bool   `json:"var"`
}

func adimlar() []adim {
	d := durumOku()
	soyle := func(k, tamam string) (string, bool) {
		switch d[k] {
		case "tamam":
			return tamam, true
		case "yok":
			if k == "duvar" {
				if ufwAcik() || firewalldAcik() { // sonradan açılmış
					return "", false
				}
				return T("l_duvaryok"), true
			}
			return T("l_donanimyok"), false // yeniden denenebilir
		}
		return "", false
	}
	l := []adim{}
	ekle := func(id, ad, acik, durum string, v bool) { l = append(l, adim{id, ad, acik, durum, v}) }
	s, v := soyle("duvar", T("k_izinvar"))
	if s == "" && !ufwAcik() && !firewalldAcik() {
		s, v = T("l_duvaryok"), true
	}
	ekle("duvar", T("k_izin"), T("k_izin2"), s, v)
	s, v = soyle("guc", T("k_kurulu"))
	if s == "" && raplOkunur() {
		s, v = T("k_var"), true
	}
	ekle("guc", T("l_guc"), T("l_guc2"), s, v)
	s, v = soyle("fan", T("k_kurulu"))
	ekle("fan", T("l_fan"), T("l_fan2"), s, v)
	if !paketli() {
		s, v = "", false
		if _, err := os.Stat(menuDosyasi()); err == nil {
			s, v = T("k_var"), true
		}
		ekle("menu", T("l_menu"), T("l_menu2"), s, v)
	}
	return l
}

func raplOkunur() bool {
	for _, y := range raplPaketler() {
		if oku(y+"/energy_uj") != "" {
			return true
		}
	}
	return false
}

func pencereDurumu() map[string]any {
	return map[string]any{"kadran": true, "surum": Surum, "dil": dilKodu, "metin": sayfaMetni(), "adres": adresler(), "adim": adimlar(),
		"mango": mangoVar(), "mangoKomut": mangoKomutu(), "oyunKomut": oyunKomutu()}
}

func sayfaMetni() map[string]string {
	m := map[string]string{}
	for k := range metin["en"] {
		if strings.HasPrefix(k, "w_") || strings.HasPrefix(k, "l_") || strings.HasPrefix(k, "k_") {
			m[k] = T(k)
		}
	}
	return m
}

var kurKilit sync.Mutex

func kur(ctx context.Context, is []string) map[string]any {
	kurKilit.Lock()
	defer kurKilit.Unlock()
	kok := []string{} // root isteyenler
	hata := ""
	for _, k := range is {
		switch k {
		case "guc", "fan", "duvar":
			kok = append(kok, k)
		case "menu":
			if err := menuKur(); err != nil {
				hata = err.Error()
			}
		}
	}
	if len(kok) > 0 {
		a := append([]string{benimYol(), "yetkili", "kur"}, kok...)
		elle := F("l_elle", "sudo '"+benimYol()+"' yetkili kur "+strings.Join(kok, " "))
		ctx, bitti := context.WithTimeout(ctx, 4*time.Minute)
		defer bitti()
		if _, err := exec.LookPath("pkexec"); err != nil {
			hata = elle
		} else if o, err := exec.CommandContext(ctx, "pkexec", a...).Output(); err != nil {
			hata = elle
			if x, ok := err.(*exec.ExitError); ok && x.ExitCode() == 126 { // kullanıcı parola penceresini kapattı
				hata = T("k_izinyok")
			}
		} else if strings.Contains(string(o), "=hata") {
			hata = T("k_eksik")
		}
	}
	return map[string]any{"hata": hata}
}

// Arşivden çalıştırılan kopya ev klasörüne yerleşir ve uygulama menüsüne eklenir
func menuKur() error {
	h := evKopya()
	if h != benimYol() {
		b, err := os.ReadFile("/proc/self/exe")
		if err != nil {
			return err
		}
		if err := yazDosya(h, string(b), 0o755); err != nil {
			return err
		}
	}
	s := filepath.Join(evKlasor("XDG_DATA_HOME", ".local/share"), "icons", "hicolor", "256x256", "apps", "kadran.png")
	if err := yazDosya(s, string(simge), 0o644); err != nil {
		return err
	}
	return yazDosya(menuDosyasi(), strings.Replace(masaustu, "Exec=kadran", `Exec="`+h+`"`, 1), 0o644)
}
