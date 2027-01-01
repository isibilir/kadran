package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Örnek /sys ve /proc: Ryzen 7 5800X3D, Radeon RX 7600, tümleşik Intel, NVMe (LUKS altında kök), SATA disk, NCT6687
func ornek(t testing.TB, k string) func(y, s string) {
	y := func(y, s string) {
		y = filepath.Join(k, y)
		if err := os.MkdirAll(filepath.Dir(y), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(y, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bag := func(y, hedef string) {
		y = filepath.Join(k, y)
		os.MkdirAll(filepath.Dir(y), 0o755)
		os.MkdirAll(filepath.Join(k, hedef), 0o755)
		r, _ := filepath.Rel(filepath.Dir(y), filepath.Join(k, hedef))
		if err := os.Symlink(r, y); err != nil {
			t.Fatal(err)
		}
	}
	y("proc/cpuinfo", "processor\t: 0\nmodel name\t: AMD Ryzen 7 5800X3D 8-Core Processor\ncpu MHz\t: 3400.0\n")
	stat := "cpu  1000 0 1000 8000 0 0 0 0 0 0\n"
	for i := 0; i < 16; i++ {
		c := fmt.Sprintf("sys/devices/system/cpu/cpu%d/", i)
		y(c+"topology/core_id", fmt.Sprint(i%8))
		y(c+"topology/physical_package_id", "0")
		y(c+"cpufreq/scaling_cur_freq", fmt.Sprint(3600000+i*1000))
		stat += fmt.Sprintf("cpu%d 100 0 100 800 0 0 0 0 0 0\n", i)
	}
	y("proc/stat", stat)
	y("proc/meminfo", "MemTotal: 32000000 kB\nMemFree: 1000 kB\nMemAvailable: 20000000 kB\nSwapTotal: 8000000 kB\nSwapFree: 8000000 kB\n")
	y("run/udev/data/+dmi:id", "E:MEMORY_DEVICE_0_PRESENT=0\nE:MEMORY_DEVICE_1_SIZE=17179869184\nE:MEMORY_DEVICE_3_SIZE=17179869184\n")
	hw := func(n int, ad, aygit string, d map[string]string) {
		p := fmt.Sprintf("sys/class/hwmon/hwmon%d/", n)
		y(p+"name", ad)
		for a, v := range d {
			y(p+a, v)
		}
		bag(p+"device", aygit)
	}
	hw(0, "k10temp", "sys/devices/pci/18.3", map[string]string{"temp1_input": "61500", "temp1_label": "Tctl", "temp3_input": "58000", "temp3_label": "Tccd1"})
	hw(1, "nvme", "sys/devices/pci/nvme/nvme0", map[string]string{"temp1_input": "44850", "temp1_label": "Composite"})
	hw(2, "drivetemp", "sys/devices/pci/ata/2:0:0:0", map[string]string{"temp1_input": "35000"})
	hw(3, "amdgpu", "sys/devices/pci/gpu", map[string]string{"temp1_input": "52000", "temp1_label": "edge", "temp2_input": "66000", "temp2_label": "junction", "fan1_input": "1240",
		"power1_average": "98000000", "power1_label": "PPT", "freq1_input": "2455000000", "freq1_label": "sclk", "in0_input": "900", "in0_label": "vddgfx"})
	hw(4, "nct6687", "sys/devices/platform/nct6687.2592", map[string]string{"fan1_input": "1180", "fan1_label": "CPU Fan", "fan2_input": "0", "fan3_input": "760", "temp1_input": "39000", "temp2_input": "-62000", "temp10_input": "41000"})
	// Ekran kartları
	bag("sys/class/drm/card1/device", "sys/devices/pci/gpu")
	g := "sys/devices/pci/gpu/"
	y(g+"vendor", "0x1002")
	y(g+"device", "0x7480")
	y(g+"gpu_busy_percent", "73")
	y(g+"mem_info_vram_used", "4294967296")
	y(g+"mem_info_vram_total", "8589934592")
	y(g+"gpu_metrics", "\x78\x00\x01\x03")
	y("sys/class/drm/card1-DP-1/status", "connected")
	bag("sys/class/drm/card0/device", "sys/devices/pci/igpu")
	y("sys/devices/pci/igpu/vendor", "0x8086")
	y("sys/devices/pci/igpu/device", "0x46a6")
	y("sys/class/drm/card0/gt/gt0/rc6_residency_ms", "1000")
	y("sys/class/drm/card0/gt/gt0/rps_act_freq_mhz", "650")
	y("usr/share/misc/pci.ids", "1002  Advanced Micro Devices, Inc. [AMD/ATI]\n\t7480  Navi 33 [Radeon RX 7600/7600 XT]\n8086  Intel Corporation\n\t46a6  Alder Lake-P GT2 [Iris Xe Graphics]\n\t7480  Wrong\n")
	// Diskler: nvme0n1p2 -> LUKS (dm-0) -> /, sda HDD, loop0 atlanır
	disk := func(n, gercek, model, don, aygit string) {
		y(gercek+"/size", "1000")
		y(gercek+"/removable", "0")
		y(gercek+"/queue/rotational", don)
		bag("sys/block/"+n, gercek)
		bag("sys/class/block/"+n, gercek)
		if aygit != "" {
			y(aygit+"/model", model+"   \n")
			bag(gercek+"/device", aygit)
		}
	}
	disk("nvme0n1", "sys/devices/pci/nvme/nvme0/nvme0n1", "Samsung SSD 980 PRO 1TB", "0", "sys/devices/pci/nvme/nvme0")
	disk("sda", "sys/devices/pci/ata/2:0:0:0/block/sda", "ST2000DM008-2FR1", "1", "sys/devices/pci/ata/2:0:0:0")
	disk("loop0", "sys/devices/virtual/block/loop0", "", "0", "")
	disk("dm-0", "sys/devices/virtual/block/dm-0", "", "0", "")
	y("sys/devices/pci/nvme/nvme0/nvme0n1/nvme0n1p2/partition", "2")
	bag("sys/class/block/nvme0n1p2", "sys/devices/pci/nvme/nvme0/nvme0n1/nvme0n1p2")
	bag("sys/devices/virtual/block/dm-0/slaves/nvme0n1p2", "sys/devices/pci/nvme/nvme0/nvme0n1/nvme0n1p2")
	y("sys/devices/pci/ata/2:0:0:0/block/sda/sda1/partition", "1")
	bag("sys/class/block/sda1", "sys/devices/pci/ata/2:0:0:0/block/sda/sda1")
	y("dev/dm-0", "")
	os.MkdirAll(filepath.Join(k, "dev/mapper"), 0o755)
	os.Symlink("../dm-0", filepath.Join(k, "dev/mapper/luks-kok"))
	y("proc/self/mountinfo", "22 1 0:30 /@ / rw,noatime shared:1 - btrfs /dev/mapper/luks-kok rw\n23 22 0:30 /@home /home rw shared:2 - btrfs /dev/mapper/luks-kok rw\n24 22 8:1 / /mnt/eski\\040disk rw - ext4 /dev/sda1 rw\n25 22 7:0 / /snap/x ro - squashfs /dev/loop0 ro\n26 22 0:5 / /proc rw - proc proc rw\n")
	y("proc/diskstats", "259 0 nvme0n1 10 0 1000 5 10 0 2000 5 0 100 10\n8 0 sda 1 0 0 0 0 0 0 0 0 0 0\n")
	// Ağ
	for _, n := range []string{"enp5s0", "wlp4s0", "docker0", "lo"} {
		y("sys/class/net/"+n+"/statistics/rx_bytes", "1000")
		y("sys/class/net/"+n+"/statistics/tx_bytes", "1000")
	}
	y("sys/class/net/enp5s0/device/x", "")
	y("sys/class/net/wlp4s0/device/x", "")
	y("sys/class/net/wlp4s0/wireless/x", "")
	y("sys/class/dmi/id/board_vendor", "Micro-Star International Co., Ltd.")
	y("sys/class/dmi/id/board_name", "MAG B550M MORTAR (MS-7C94)")
	y("sys/class/powercap/intel-rapl:0/name", "package-0")
	y("sys/class/powercap/intel-rapl:0/energy_uj", "1000000")
	y("sys/class/powercap/intel-rapl:0/max_energy_range_uj", "65532610987")
	return y
}

func TestSensorler(t *testing.T) {
	kok = t.TempDir()
	defer func() { kok = "" }()
	eski := statfs
	defer func() { statfs = eski }()
	statfs = func(y string) (float64, float64) {
		return map[string]float64{"/": 400, "/mnt/eski disk": 1500}[y], map[string]float64{"/": 1000, "/mnt/eski disk": 2000}[y]
	}
	t.Setenv("PATH", "") // nvidia-smi yok
	y := ornek(t, kok)
	topla()
	time.Sleep(500 * time.Millisecond)
	y("proc/stat", strings.Replace(oku("/proc/stat"), "cpu  1000 0 1000 8000", "cpu  1300 0 1000 8700", 1))
	y("proc/diskstats", "259 0 nvme0n1 10 0 3000 5 10 0 2000 5 0 200 10\n")
	y("sys/class/net/enp5s0/statistics/rx_bytes", "501000")
	y("sys/class/powercap/intel-rapl:0/energy_uj", "26000000")
	y("sys/class/drm/card0/gt/gt0/rc6_residency_ms", "1250")
	b, _ := json.Marshal(topla())
	var kd map[string]any
	json.Unmarshal(b, &kd)
	m := map[string]string{}
	sira := []string{}
	var gez func(x map[string]any)
	gez = func(x map[string]any) {
		if id, ok := x["SensorId"].(string); ok {
			m[id] = x["Value"].(string)
		}
		if id, ok := x["HardwareId"].(string); ok {
			m[id] = x["Text"].(string)
			sira = append(sira, id)
		}
		for _, c := range x["Children"].([]any) {
			gez(c.(map[string]any))
		}
	}
	gez(kd)
	t.Log(sira)
	for k, v := range map[string]string{
		"/cpu/0": "AMD Ryzen 7 5800X3D", "/cpu/0/load/CPU Total": "30.00 %", "/cpu/0/clock/Core #8": "3607.00 MHz", "/cpu/0/temperature/Core (Tctl/Tdie)": "61.50 °C",
		"/cpu/0/temperature/CCD1 (Tdie)": "58.00 °C", "/ram/load/Memory": "37.50 %", "/vram/load/Memory": "30.00 %", "/memory/dimm/1": "DIMM #2", "/memory/dimm/3": "DIMM #4",
		"/gpu-amd/1": "AMD Radeon RX 7600/7600 XT", "/gpu-amd/1/load/GPU Core": "73.00 %", "/gpu-amd/1/temperature/GPU Core": "52.00 °C", "/gpu-amd/1/temperature/GPU Hot Spot": "66.00 °C",
		"/gpu-amd/1/clock/GPU Core": "2455.00 MHz", "/gpu-amd/1/power/GPU Package": "98.00 W", "/gpu-amd/1/fan/GPU Fan": "1240.00 RPM", "/gpu-amd/1/data/GPU Memory Total": "8589934592.00 B",
		"/gpu-intel-integrated/0": "Intel Iris Xe Graphics", "/gpu-intel-integrated/0/clock/GPU Core": "650.00 MHz",
		"/nvme/nvme0n1": "Samsung SSD 980 PRO 1TB", "/nvme/nvme0n1/load/Used Space": "40.00 %", "/nvme/nvme0n1/temperature/Temperature": "44.85 °C", "/rotational/sda/load/Used Space": "75.00 %", "/rotational/sda/temperature/Temperature": "35.00 °C",
		"/nic/enp5s0": "Ethernet (enp5s0)", "/nic/wlp4s0": "Wi-Fi (wlp4s0)", "/motherboard": "Micro-Star International Co., Ltd. MAG B550M MORTAR (MS-7C94)",
		"/lpc/nct6687/nct6687.2592/fan/CPU Fan": "1180.00 RPM", "/lpc/nct6687/nct6687.2592/fan/Fan #2": "0.00 RPM", "/lpc/nct6687/nct6687.2592/temperature/Temperature #10": "41.00 °C",
	} {
		if m[k] != v {
			t.Errorf("%s: %q, beklenen %q", k, m[k], v)
		}
	}
	for _, k := range []string{"/nic/docker0", "/nic/lo", "/ssd/loop0", "/ssd/dm-0", "/memory/dimm/0", "/lpc/nct6687/nct6687.2592/temperature/Temperature #2", "/lpc/k10temp/18.3"} {
		if _, ok := m[k]; ok {
			t.Errorf("%s görünmemeli", k)
		}
	}
	yakin := func(k string, v float64) {
		var x float64
		fmt.Sscan(m[k], &x)
		if math.Abs(x-v) > v*.15 {
			t.Errorf("%s: %s, beklenen yaklaşık %v", k, m[k], v)
		}
	}
	yakin("/cpu/0/power/Package", 50)
	yakin("/nvme/nvme0n1/throughput/Read Rate", 2000*512*2)
	yakin("/nvme/nvme0n1/load/Total Activity", 20)
	yakin("/nic/enp5s0/throughput/Download Speed", 1e6)
	yakin("/gpu-intel-integrated/0/load/GPU Core", 50)
	if n := strings.Count(string(b), `"Type":"Load"`); n < 17 {
		t.Error("çekirdek yükleri eksik", n)
	}
}

func TestRaplTasma(t *testing.T) {
	kok = t.TempDir()
	defer func() { kok = "" }()
	y := ornek(t, kok)
	var r rapl
	r.oku()
	y("sys/class/powercap/intel-rapl:0/energy_uj", "65532610000")
	r.oku()
	a := r.oku()
	y("sys/class/powercap/intel-rapl:0/energy_uj", "13")
	if f := r.oku() - a; f != 1000 {
		t.Error(f)
	}
}

func TestEtkinlik(t *testing.T) {
	kok = t.TempDir()
	ev := t.TempDir()
	defer func() { kok = "" }()
	t.Setenv("HOME", ev)
	s := filepath.Join(ev, ".steam/steam/steamapps")
	os.MkdirAll(s, 0o755)
	os.WriteFile(s+"/libraryfolders.vdf", []byte("\"path\"\t\t\""+ev+"/b\""), 0o644)
	os.MkdirAll(ev+"/b/steamapps", 0o755)
	os.WriteFile(ev+"/b/steamapps/appmanifest_730.acf", []byte("\"appid\" \"730\"\n\"name\"\t\t\"Counter-Strike 2\"\n\"installdir\"\t\t\"Counter-Strike Global Offensive\""), 0o644)
	p := func(n int, comm string, a ...string) {
		d := fmt.Sprintf("%s/proc/%d/", kok, n)
		os.MkdirAll(d, 0o755)
		os.WriteFile(d+"cmdline", []byte(strings.Join(a, "\x00")+"\x00"), 0o644)
		os.WriteFile(d+"comm", []byte(comm+"\n"), 0o644)
	}
	p(10, "reaper", "/home/a/.steam/ubuntu12_32/reaper", "SteamLaunch", "AppId=730", "--", "/x/cs2.sh")
	p(11, "cs2", "/mnt/o/steamapps/common/Counter-Strike Global Offensive/game/bin/cs2", "-x")
	p(12, "blender", "/opt/blender/blender", "a.blend")
	p(13, "python3", "/usr/bin/python3", "/home/a/gizli.py")
	p(14, "wineserver", "/m/steamapps/common/Proton 9.0/files/bin/wineserver")
	p(15, "Hades.exe", `Z:\home\a\Games\Heroic\Hades\Hades.exe`)
	p(16, "lutris-wrapper", "lutris-wrapper: Witcher 3")
	etkinAn, surecler, steamOn = time.Time{}, map[int]*surec{}, map[string]string{}
	l, _ := json.Marshal(etkinlik(map[string]any{"state": "bekliyor"}))
	if w := `[{"c":0,"f":false,"k":"3d","n":"Blender"},{"c":0,"f":true,"k":"oyun","n":"Counter-Strike 2"},{"c":0,"f":true,"k":"oyun","n":"Hades"},{"c":0,"f":true,"k":"oyun","n":"Witcher 3"}]`; string(l) != w {
		t.Error(string(l))
	}
}

func TestFps(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.csv")
	os.WriteFile(f, []byte("os,cpu\nUbuntu,x\nfps,frametime\n"+strings.Repeat("500,2\n", 900)+strings.Repeat("100,10\n50,20\n", 5)+"12"), 0o644)
	if v := sonFps(f); math.Abs(v-66.67) > .01 {
		t.Error(v)
	}
	os.WriteFile(f, []byte("os,cpu\nUbuntu,x\nfps,frametime\n"), 0o644)
	if v := sonFps(f); v != 0 {
		t.Error(v)
	}
}

func TestSunucuGuvenlik(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for i, x := range []struct {
		m, y, host, uzak, origin, tur, govde string
		kod                                  int
	}{
		{"GET", "/", "192.168.1.5:8090", "192.168.1.9:1", "", "", "", 200},
		{"GET", "/", "192.168.1.5:8090", "8.8.8.8:1", "", "", "", 403},
		{"GET", "/data.json", "kotu.com:8090", "192.168.1.9:1", "", "", "", 403},
		{"GET", "/pencere", "192.168.1.5:8090", "192.168.1.9:1", "", "", "", 404},
		{"GET", "/pencere.json", "192.168.1.5:8090", "192.168.1.9:1", "", "", "", 404},
		{"GET", "/pencere", "localhost:8090", "127.0.0.1:1", "", "", "", 200},
		{"POST", "/pencere/kapat", "localhost:8090", "192.168.1.9:1", "http://localhost:8090", "application/json", "{}", 404},
		{"POST", "/pencere/kapat", "localhost:8090", "127.0.0.1:1", "http://kotu.com", "application/json", "{}", 403},
		{"POST", "/pencere/kur", "localhost:8090", "127.0.0.1:1", "", "application/json", "{}", 403},
		{"POST", "/ayar.json", "192.168.1.5:8090", "192.168.1.9:1", "http://kotu.com", "application/json", "{}", 403},
		{"POST", "/ayar.json", "192.168.1.5:8090", "192.168.1.9:1", "http://192.168.1.5:8090", "text/plain", "{}", 403},
		{"POST", "/ayar.json", "192.168.1.5:8090", "192.168.1.9:1", "http://192.168.1.5:8090", "application/json", "{bozuk", 400},
		{"POST", "/ayar.json", "192.168.1.5:8090", "192.168.1.9:1", "http://192.168.1.5:8090", "application/json", "{\"a\":\"" + strings.Repeat("x", ayarSinir) + "\"}", 413},
		{"POST", "/ayar.json", "192.168.1.5:8090", "192.168.1.9:1", "http://192.168.1.5:8090", "application/json", "{\"look\":1}", 200},
		{"GET", "/../ana.go", "192.168.1.5:8090", "192.168.1.9:1", "", "", "", 404},
		{"DELETE", "/ayar.json", "192.168.1.5:8090", "192.168.1.9:1", "", "", "", 405},
	} {
		r := httptest.NewRequest(x.m, "http://"+x.host+x.y, strings.NewReader(x.govde))
		r.RemoteAddr = x.uzak
		r.Header.Set("Origin", x.origin)
		r.Header.Set("Content-Type", x.tur)
		w := httptest.NewRecorder()
		http.HandlerFunc(karsila).ServeHTTP(w, r)
		if w.Code != x.kod {
			t.Errorf("%d %s %s: %d, beklenen %d", i, x.m, x.y, w.Code, x.kod)
		}
	}
	if b, _ := os.ReadFile(ayarDosyasi()); string(b) != `{"look":1}` {
		t.Error(string(b))
	}
}

func TestMetinler(t *testing.T) {
	for d, m := range metin {
		for k := range metin["tr"] {
			if m[k] == "" {
				t.Errorf("%s: %s eksik", d, k)
			}
		}
	}
	if len(metin) != 11 {
		t.Error(len(metin))
	}
}
