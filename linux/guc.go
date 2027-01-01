package main

import (
	"fmt"
	"math"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// ---- İşlemci gücü (RAPL) ----
// Linux bu sayacı yalnızca yöneticiye açar, çünkü çok sık okunursa başka programların işi hakkında bilgi sızdırabilir.
// Bu yüzden dosya izni gevşetilmez: kurulumda eklenen küçük yardımcı, yarım saniyede bir okunan toplamı verir.
// Yardımcı soketle uyanır, panele kimse bakmazsa bir dakika sonra kapanır.
const gucSoketi = "/run/kadran-guc.sock"

type rapl struct {
	once, top map[string]float64
}

func raplPaketler() []string {
	l := []string{}
	for _, y := range ara("/sys/class/powercap/intel-rapl:*") {
		if strings.HasPrefix(oku(y+"/name"), "package") {
			l = append(l, y)
		}
	}
	return l
}

// Paketlerin taşması giderilmiş toplam enerjisi (mikrojoule)
func (r *rapl) oku() float64 {
	if r.once == nil {
		r.once, r.top = map[string]float64{}, map[string]float64{}
	}
	t, n := 0., 0
	for _, y := range raplPaketler() {
		v := sayi(y + "/energy_uj")
		if math.IsNaN(v) {
			continue
		}
		if o, ok := r.once[y]; ok {
			f := v - o
			if f < 0 {
				f += sayi(y + "/max_energy_range_uj")
			}
			if f > 0 {
				r.top[y] += f
			}
		}
		r.once[y] = v
		t += r.top[y]
		n++
	}
	if n == 0 {
		return math.NaN()
	}
	return t
}

var dogrudan rapl
var gucOnce [2]float64
var gucSon = math.NaN()

func paketGucu() float64 {
	n, v := float64(time.Now().UnixNano()), dogrudan.oku()
	if math.IsNaN(v) {
		n, v = yardimcidan()
	}
	if math.IsNaN(v) {
		gucOnce = [2]float64{}
		return v
	}
	if dt := (n - gucOnce[0]) / 1e9; gucOnce[0] > 0 && v >= gucOnce[1] && dt < 30 {
		if dt < .2 { // yardımcı henüz yeni değer okumadı
			return gucSon
		}
		gucSon = (v - gucOnce[1]) / 1e6 / dt
	} else {
		gucSon = math.NaN()
	}
	gucOnce = [2]float64{n, v}
	return gucSon
}

func yardimcidan() (float64, float64) {
	c, err := net.DialTimeout("unix", kok+gucSoketi, 300*time.Millisecond)
	if err != nil {
		return 0, math.NaN()
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(time.Second))
	var n, v float64
	if _, err := fmt.Fscan(c, &n, &v); err != nil {
		return 0, math.NaN()
	}
	return n, v
}

// root olarak çalışan kısım. Dışarıdan hiçbir girdi okumaz.
func gucYardimcisi() error {
	if os.Getenv("LISTEN_FDS") != "1" {
		return fmt.Errorf("started by kadran-guc.socket")
	}
	l, err := net.FileListener(os.NewFile(3, "soket"))
	if err != nil {
		return err
	}
	var k sync.Mutex
	var r rapl
	var an, son time.Time
	var v float64
	son = time.Now()
	go func() {
		for {
			time.Sleep(10 * time.Second)
			k.Lock()
			if time.Since(son) > time.Minute {
				os.Exit(0) // soketi systemd tutar, sonraki istekte yeniden başlatır
			}
			k.Unlock()
		}
	}()
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		k.Lock()
		son = time.Now()
		if time.Since(an) >= 500*time.Millisecond {
			an, v = time.Now(), r.oku()
		}
		if !math.IsNaN(v) {
			c.SetDeadline(time.Now().Add(200 * time.Millisecond))
			fmt.Fprintf(c, "%d %.0f\n", an.UnixNano(), v)
		}
		k.Unlock()
		c.Close()
	}
}
