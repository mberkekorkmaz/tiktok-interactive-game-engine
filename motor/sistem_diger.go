//go:build !windows

package main

import (
	"fmt"
	"os"
	"strings"
)

func hataKutusu(b, y string)  { fmt.Fprintln(os.Stderr, b+": "+y) }
func varsayilanAc(url string) { fmt.Println(url) }
func tarayicilar() []string {
	if t := os.Getenv("BEQO_TARAYICI"); t != "" {
		return strings.Split(t, ",")
	}
	return nil
}

func dinleyeniKapat(kapi int) {}
