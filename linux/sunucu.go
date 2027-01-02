package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed panel.html
var panelHTML []byte

//go:embed pencere.html
var pencereHTML []byte

const ayarSinir = 4000000

func dinle() (net.Listener, error) {
	var l net.Listener
	var err error
	for i := 0; i < 2; i++ {
		if l, err = net.Listen("tcp4", fmt.Sprintf(":%d", Port)); err == nil {
			return l, nil
		}
		time.Sleep(300 * time.Millisecond)
	}
	return nil, err
}

// Yalnızca ev ağı ve bu bilgisayar
func yerelMi(a string) bool {
	h, _, err := net.SplitHostPort(a)
	if err != nil {
		return false
	}
	ip := net.ParseIP(h).To4()
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast())
}

// Başka bir sitenin alan adıyla gelen istekleri reddet (DNS rebinding)
func hostUygun(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	me, _ := os.Hostname()
	return net.ParseIP(host) != nil || strings.EqualFold(host, "localhost") || (me != "" && (strings.EqualFold(host, me) || strings.EqualFold(host, me+".local")))
}

func buBilgisayar(r *http.Request) bool {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(h)
	k, _, err := net.SplitHostPort(r.Host)
	return ip != nil && ip.IsLoopback() && err == nil && (k == "localhost" || k == "127.0.0.1")
}

// Yazma istekleri yalnızca Kadran'ın kendi sayfasından kabul edilir
func kendiSayfasi(r *http.Request) bool {
	return r.Method == "POST" && strings.EqualFold(r.Header.Get("Origin"), "http://"+r.Host) &&
		strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json")
}

func sunucu() *http.Server {
	return &http.Server{Handler: http.HandlerFunc(karsila), ReadTimeout: 15 * time.Second, WriteTimeout: 5 * time.Minute, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 16384}
}

func karsila(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	if !yerelMi(r.RemoteAddr) || !hostUygun(r.Host) {
		w.WriteHeader(403)
		return
	}
	pencere := strings.HasPrefix(r.URL.Path, "/pencere")
	if pencere && !buBilgisayar(r) {
		w.WriteHeader(404)
		return
	}
	if r.Method == "POST" {
		if !kendiSayfasi(r) {
			w.WriteHeader(403)
			return
		}
		switch r.URL.Path {
		case "/ayar.json":
			ayarKaydet(w, r)
		case "/pencere/kur":
			var q struct{ Is []string }
			if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&q) != nil {
				w.WriteHeader(400)
				return
			}
			// Sekme kapansa da süren kurulum yarıda kesilmez
			yaz(w, kur(context.Background(), q.Is))
		case "/pencere/kapat":
			yaz(w, map[string]bool{"tamam": true})
			kapat()
		default:
			w.WriteHeader(404)
		}
		return
	}
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	switch r.URL.Path {
	case "/", "/panel.html":
		h.Set("Content-Type", "text/html; charset=utf-8")
		w.Write(panelHTML)
	case "/data.json":
		h.Set("Content-Type", "application/json; charset=utf-8")
		w.Write(veri())
	case "/fps.json":
		f := fpsOku()
		f["act"], f["av"], f["os"] = etkinlik(f), ayarSurum(), "linux"
		if c := cudaOku(); len(c) > 0 {
			f["cuda"] = c
		}
		yaz(w, f)
	case "/ayar.json":
		ayarKilit.Lock()
		b, err := os.ReadFile(ayarDosyasi())
		ayarKilit.Unlock()
		if err != nil {
			b = []byte("{}")
		}
		h.Set("Content-Type", "application/json; charset=utf-8")
		w.Write(b)
	case "/pencere":
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("X-Frame-Options", "DENY")
		w.Write(pencereHTML)
	case "/pencere.json":
		yaz(w, pencereDurumu())
	case "/simge.png":
		h.Set("Content-Type", "image/png")
		w.Write(simge)
	default:
		w.WriteHeader(404)
	}
}

func yaz(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

// ---- Panelin ortak ayarları. Ağdan yazılabilen tek şey budur; içeriği panel denetler. ----
var ayarKilit sync.Mutex
var ayarSon int64

func ayarSurum() int64 {
	ayarKilit.Lock()
	defer ayarKilit.Unlock()
	return ayarSurumIc()
}
func ayarSurumIc() int64 {
	if s, err := os.Stat(ayarDosyasi()); err == nil {
		ayarSon = max(ayarSon, s.ModTime().UnixMilli())
	}
	return ayarSon
}

func ayarKaydet(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, ayarSinir))
	if err != nil {
		w.WriteHeader(413)
		return
	}
	if len(b) < 2 || b[0] != '{' || !json.Valid(b) {
		w.WriteHeader(400)
		return
	}
	ayarKilit.Lock()
	defer ayarKilit.Unlock()
	d := ayarDosyasi()
	eski := ayarSurumIc()
	if os.MkdirAll(filepath.Dir(d), 0o700) != nil || os.WriteFile(d+".yeni", b, 0o600) != nil || os.Rename(d+".yeni", d) != nil {
		w.WriteHeader(500)
		return
	}
	ayarSon = max(ayarSurumIc(), eski+1)
	yaz(w, map[string]int64{"av": ayarSon})
}

// Varsayılan ağ geçidine çıkan bağdaştırıcının adresi
func adresler() []string {
	gecit := map[string]bool{}
	for i, s := range strings.Split(oku("/proc/net/route"), "\n") {
		f := strings.Fields(s)
		if i > 0 && len(f) > 2 && f[1] == "00000000" {
			gecit[f[0]] = true
		}
	}
	o := []string{}
	ag, _ := net.Interfaces()
	for _, n := range ag {
		if n.Flags&net.FlagUp == 0 || n.Flags&net.FlagLoopback != 0 || !gecit[n.Name] {
			continue
		}
		ad, _ := n.Addrs()
		for _, a := range ad {
			if x, ok := a.(*net.IPNet); ok && x.IP.To4() != nil && x.IP.IsPrivate() {
				o = append(o, fmt.Sprintf("http://%s:%d", x.IP, Port))
			}
		}
	}
	return o
}
