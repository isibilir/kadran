// Kadran, Linux sürümü. Sensörleri çekirdeğin /sys ve /proc dosyalarından okur, paneli yerel ağa açar.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"fyne.io/systray"
)

const Port = 8090

var Surum = "1.0.0"

//go:embed kadran.png
var simge []byte

// Testlerde /sys, /proc ve /run yerine örnek klasör verilebilir
var kok = os.Getenv("KADRAN_KOK")

var bitir = make(chan struct{}, 1)

func main() {
	a := os.Args[1:]
	komut := ""
	if len(a) > 0 {
		komut = a[0]
	}
	switch komut {
	case "", "--sunucu":
		if err := calis(komut == "--sunucu"); err != nil {
			fmt.Fprintln(os.Stderr, "Kadran:", err)
			os.Exit(1)
		}
	case "oyun":
		if err := oyunBaslat(a[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "Kadran:", err)
			os.Exit(127)
		}
	case "yetkili":
		os.Exit(yetkili(a[1:]))
	case "guc-yardimcisi":
		if err := gucYardimcisi(); err != nil {
			fmt.Fprintln(os.Stderr, "kadran-guc:", err)
			os.Exit(1)
		}
	case "--version", "--surum":
		fmt.Println("Kadran", Surum)
	default:
		fmt.Print("Kadran " + Surum + " (isibilir.io)\n\n" +
			"  kadran                 " + T("w_calisiyor") + "\n" +
			"  kadran --sunucu        (no window, no tray icon)\n" +
			"  kadran oyun <command>  (FPS, MangoHud)\n")
		if komut != "--help" && komut != "-h" {
			os.Exit(2)
		}
	}
}

func ekranVar() bool { return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "" }

// Sayfayı açan program Kadran kapanınca kapanmasın diye ayrı oturumda başlar
func ac(yol string) {
	if !ekranVar() {
		return
	}
	c := exec.Command("xdg-open", fmt.Sprintf("http://localhost:%d%s", Port, yol))
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if c.Start() == nil {
		go c.Wait()
	}
}

// Kadran zaten açık mı: portu tutan program kendini tanıtır
func acikMi() bool {
	c := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{Proxy: nil}}
	r, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/pencere.json", Port))
	if err != nil {
		return false
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	return strings.Contains(string(b), `"kadran":true`)
}

func calis(sade bool) error {
	l, err := dinle()
	if err != nil {
		if errors.Is(err, syscall.EADDRINUSE) {
			if acikMi() {
				ac("/pencere")
				return nil
			}
			return errors.New(F("w_port", Port))
		}
		return err
	}
	fpsTemizle()
	srv := sunucu()
	go srv.Serve(l)
	fmt.Println(T("w_adres"))
	l2 := adresler()
	if len(l2) == 0 {
		l2 = []string{T("w_agyok")}
	}
	fmt.Println("  " + strings.Join(l2, "\n  "))
	if !sade && ekranVar() {
		go tepsi()
		ac("/pencere")
	}
	s := make(chan os.Signal, 1)
	signal.Notify(s, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	select {
	case <-s:
	case <-bitir:
		time.Sleep(300 * time.Millisecond) // son yanıt tarayıcıya ulaşsın
	}
	nv.durdur()
	srv.Close()
	return nil
}

func kapat() {
	select {
	case bitir <- struct{}{}:
	default:
	}
}

// Saatin yanındaki simge. Masaüstü desteklemiyorsa (ör. eklentisiz GNOME) görünmez, pencere sayfası aynı işi görür.
func tepsi() {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		if _, err := os.Stat(filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "bus")); err != nil {
			return
		}
	}
	systray.Run(func() {
		systray.SetIcon(simge)
		systray.SetTitle("Kadran")
		systray.SetTooltip(T("w_calisiyor"))
		g, p := systray.AddMenuItem(T("w_goster"), ""), systray.AddMenuItem(T("w_ac"), "")
		systray.AddSeparator()
		k := systray.AddMenuItem(T("w_kapat"), "")
		go func() {
			for {
				select {
				case <-g.ClickedCh:
					ac("/pencere")
				case <-p.ClickedCh:
					ac("/")
				case <-k.ClickedCh:
					kapat()
				}
			}
		}()
	}, func() {})
}

func evKlasor(env, son string) string {
	if d := os.Getenv(env); filepath.IsAbs(d) {
		return d
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, son)
}
func ayarDosyasi() string {
	return filepath.Join(evKlasor("XDG_CONFIG_HOME", ".config"), "kadran", "ayarlar.json")
}
func fpsKlasoru() string { return filepath.Join(evKlasor("XDG_CACHE_HOME", ".cache"), "kadran", "fps") }
