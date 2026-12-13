package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

func p16(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}
func hataKutusu(baslik, yazi string) {
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, p16(yazi), p16(baslik), 0x10010)
}
func varsayilanAc(url string) {
	syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, p16("open"), p16(url), 0, 0, 1)
}

// tarayicilar: kurulu olanlar, deneme sırasıyla
func tarayicilar() (l []string) {
	for _, ic := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`, `BraveSoftware\Brave-Browser\Application\brave.exe`} {
		for _, d := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
			y := filepath.Join(os.Getenv(d), ic)
			if _, err := os.Stat(y); err == nil {
				l = append(l, y)
				break
			}
		}
	}
	return
}

// dinleyeniKapat: bu kapıyı dinleyen eski motoru (ve açtığı TikTok penceresini) kapatır.
func dinleyeniKapat(kapi int) {
	b, err := exec.Command("netstat", "-ano", "-p", "TCP").Output()
	if err != nil {
		return
	}
	for _, s := range strings.Split(string(b), "\n") {
		f := strings.Fields(s)
		if len(f) >= 5 && strings.HasSuffix(f[1], ":"+strconv.Itoa(kapi)) && strings.EqualFold(f[3], "LISTENING") {
			if pid, err := strconv.Atoi(f[4]); err == nil && pid != os.Getpid() && pid > 4 {
				exec.Command("taskkill", "/PID", f[4], "/T", "/F").Run()
			}
		}
	}
}
