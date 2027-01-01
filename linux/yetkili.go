package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

// "kadran yetkili kur guc fan duvar" ve "kadran yetkili kaldir": kurulum sayfasındaki onaydan sonra
// pkexec (parola penceresi) ya da sudo ile root olarak çalışır. Her adım "ad=sonuç" yazar.
const (
	yardimciYol = "/usr/local/bin/kadran-guc"
	birimYol    = "/etc/systemd/system/kadran-guc"
	modulYol    = "/etc/modules-load.d/kadran.conf"
	durumYol    = "/etc/kadran/durum"
)

var yerelAglar = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16"}

func calistir(a ...string) error {
	c := exec.Command(a[0], a[1:]...)
	c.Stdout, c.Stderr = os.Stderr, os.Stderr
	c.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	return c.Run()
}

func yazDosya(y, s string, izin os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(y), 0o755); err != nil {
		return err
	}
	g := y + ".yeni"
	os.Remove(g)
	if err := os.WriteFile(g, []byte(s), izin); err != nil {
		return err
	}
	return os.Rename(g, y)
}

func durumOku() map[string]string {
	m := map[string]string{}
	for _, s := range strings.Split(oku(durumYol), "\n") {
		if k, v, ok := strings.Cut(s, "="); ok {
			m[k] = v
		}
	}
	return m
}

func yetkili(a []string) int {
	os.Setenv("PATH", "/usr/sbin:/usr/bin:/sbin:/bin")
	syscall.Umask(0o022)
	kok = ""
	if os.Geteuid() != 0 {
		fmt.Fprintln(os.Stderr, "sudo kadran yetkili ...")
		return 1
	}
	if len(a) == 1 && a[0] == "kaldir" {
		kaldir()
		return 0
	}
	if len(a) < 2 || a[0] != "kur" {
		return 2
	}
	d := durumOku()
	for _, k := range a[1:] {
		var s string
		var err error
		switch k {
		case "guc":
			s, err = gucKur()
		case "fan":
			s, err = fanKur(d)
		case "duvar":
			s, err = duvarAc()
		default:
			continue
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, k+":", err)
			s = "hata"
		}
		fmt.Println(k + "=" + s)
		if s != "hata" {
			d[k] = s
		}
	}
	t := ""
	for k, v := range d {
		t += k + "=" + v + "\n"
	}
	if err := yazDosya(durumYol, t, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	return 0
}

// Root'un çalıştıracağı dosyayı başka kullanıcı değiştirebiliyorsa kopyası alınır
func guvenliYol() (string, error) {
	ben, err := os.Executable()
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(ben, "/usr/bin/") {
		return ben, nil
	}
	k, err := os.Open("/proc/self/exe")
	if err != nil {
		return "", err
	}
	defer k.Close()
	if err := os.MkdirAll(filepath.Dir(yardimciYol), 0o755); err != nil {
		return "", err
	}
	g := yardimciYol + ".yeni"
	os.Remove(g)
	h, err := os.OpenFile(g, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		return "", err
	}
	if _, err = io.Copy(h, k); err == nil {
		err = h.Close()
	}
	if err != nil {
		os.Remove(g)
		return "", err
	}
	return yardimciYol, os.Rename(g, yardimciYol)
}

func gucKur() (string, error) {
	calistir("modprobe", "-q", "intel_rapl_msr") // AMD Ryzen'de de bu sürücü kullanılır
	if len(raplPaketler()) == 0 {
		return "yok", nil
	}
	y, err := guvenliYol()
	if err != nil {
		return "", err
	}
	if err := yazDosya(birimYol+".socket", "[Unit]\nDescription=Kadran CPU power socket\n\n[Socket]\nListenStream="+gucSoketi+"\nSocketMode=0666\n\n[Install]\nWantedBy=sockets.target\n", 0o644); err != nil {
		return "", err
	}
	if err := yazDosya(birimYol+".service", `[Unit]
Description=Kadran CPU power reader
Requires=kadran-guc.socket

[Service]
ExecStart=`+y+` guc-yardimcisi
CapabilityBoundingSet=
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
PrivateDevices=yes
PrivateNetwork=yes
RestrictAddressFamilies=AF_UNIX
ProtectKernelModules=yes
ProtectKernelTunables=yes
ProtectControlGroups=yes
RestrictNamespaces=yes
LockPersonality=yes
MemoryDenyWriteExecute=yes
SystemCallFilter=@system-service
SystemCallArchitectures=native
`, 0o644); err != nil {
		return "", err
	}
	if err := calistir("systemctl", "daemon-reload"); err != nil {
		return "", err
	}
	calistir("systemctl", "stop", "kadran-guc.service") // güncellemede eski kopya kalmasın
	if err := calistir("systemctl", "enable", "--now", "kadran-guc.socket"); err != nil {
		return "", err
	}
	return "tamam", nil
}

// Bu sürücüler çipi bulamazsa yüklenmez, bu yüzden yalnızca yüklenebilenler kalıcı yapılır
func fanKur(d map[string]string) (string, error) {
	l := []string{}
	for _, m := range []string{"nct6775", "nct6683", "it87", "drivetemp"} {
		if calistir("modprobe", "-q", m) == nil {
			l = append(l, m)
		}
	}
	if len(l) == 0 {
		return "yok", nil
	}
	return "tamam", yazDosya(modulYol, "# Kadran\n"+strings.Join(l, "\n")+"\n", 0o644)
}

func ufwAcik() bool {
	return slices.Contains(strings.Split(oku("/etc/ufw/ufw.conf"), "\n"), "ENABLED=yes")
}
func firewalldAcik() bool {
	return exec.Command("systemctl", "-q", "is-active", "firewalld").Run() == nil
}

func ufw(sil bool) error {
	for _, a := range yerelAglar {
		k := []string{"ufw"}
		if sil {
			k = append(k, "delete")
		}
		k = append(k, "allow", "from", a, "to", "any", "port", fmt.Sprint(Port), "proto", "tcp")
		if !sil {
			k = append(k, "comment", "Kadran")
		}
		if err := calistir(k...); err != nil {
			return err
		}
	}
	return nil
}
func firewalld(is string) error {
	for _, a := range yerelAglar {
		if err := calistir("firewall-cmd", "-q", "--permanent", fmt.Sprintf(`--%s-rich-rule=rule family="ipv4" source address="%s" port port="%d" protocol="tcp" accept`, is, a, Port)); err != nil {
			return err
		}
	}
	return calistir("firewall-cmd", "-q", "--reload")
}

func duvarAc() (string, error) {
	if ufwAcik() {
		return "tamam", ufw(false)
	}
	if firewalldAcik() {
		return "tamam", firewalld("add")
	}
	return "yok", nil
}

func kaldir() {
	d := durumOku()
	if d["guc"] == "tamam" {
		calistir("systemctl", "disable", "--now", "kadran-guc.socket")
		calistir("systemctl", "stop", "kadran-guc.service")
		os.Remove(birimYol + ".socket")
		os.Remove(birimYol + ".service")
		os.Remove(yardimciYol)
		calistir("systemctl", "daemon-reload")
	}
	if d["duvar"] == "tamam" {
		if _, err := exec.LookPath("ufw"); err == nil {
			ufw(true)
		}
		if firewalldAcik() {
			firewalld("remove")
		}
	}
	os.Remove(modulYol)
	os.Remove(durumYol)
	os.Remove(filepath.Dir(durumYol))
}
