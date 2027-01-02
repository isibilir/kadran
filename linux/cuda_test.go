package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Örnek nvidia-smi çıktısıyla: CUDA kullanan program yazılır, yalnızca çizim yapan yazılmaz
func TestCuda(t *testing.T) {
	d := t.TempDir()
	py := filepath.Join(d, "python3.11")
	b, _ := os.ReadFile("/bin/sleep")
	os.WriteFile(py, b, 0o755)
	p := exec.Command(py, "20")
	p.Dir = filepath.Join(d, "ComfyUI")
	os.Mkdir(p.Dir, 0o755)
	if p.Start() != nil {
		t.Skip()
	}
	defer p.Process.Kill()
	os.WriteFile(filepath.Join(d, "nvidia-smi"), []byte(fmt.Sprintf(`#!/bin/sh
case "$1" in
"") echo "| NVIDIA-SMI 580.95   Driver Version: 580.95   CUDA Version: 13.0 |" ;;
pmon) echo "# gpu         pid   type     sm    mem    enc    dec    jpg    ofa     fb   ccpm    command"
  while :; do echo "    0  %d     C     42     5      -      -      -      -   2048      0    python3.11"; echo "    0  1     G     3     5      -      -      -      -    100      0    Xorg"; sleep 1; done ;;
*) while :; do echo "00000000:01:00.0, NVIDIA GeForce RTX 5060, 43, 55, 2500, 90.5, 30, 2300, 8151"; sleep 1; done ;;
esac
`, p.Process.Pid)), 0o755)
	t.Setenv("PATH", d+":"+os.Getenv("PATH"))
	veriKilit.Lock()
	veriSoran = time.Now()
	veriKilit.Unlock()
	nv.oku(true)
	defer nv.durdur()
	cudaOku()
	time.Sleep(700 * time.Millisecond)
	l := cudaOku()
	cu.k.Lock()
	if cu.p != nil {
		cu.p.Process.Kill()
	}
	cu.k.Unlock()
	if s := fmt.Sprint(l); s != "[map[ad:NVIDIA GeForce RTX 5060 d:0 m:2.147483648e+09 n:0 p:[ComfyUI] u:42 v:13.0]]" {
		t.Fatal(s)
	}
}
