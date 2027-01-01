package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
)

// diller.txt Windows sürümüyle ortaktır (derleme kopyalar), linux.txt yalnızca bu sürümün metinleridir.
//
//go:embed diller.txt
var dillerTxt string

//go:embed linux.txt
var linuxTxt string

var metin = metinOku(dillerTxt, linuxTxt)
var dilKodu = dilBul(os.Getenv("LANGUAGE"), os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG"))

func metinOku(t ...string) map[string]map[string]string {
	m := map[string]map[string]string{}
	for _, d := range t {
		dil := ""
		for _, s := range strings.Split(strings.TrimPrefix(d, "\ufeff"), "\n") {
			s = strings.TrimRight(s, "\r")
			if strings.HasPrefix(s, "[") {
				dil = s[1:strings.Index(s, "]")]
				if m[dil] == nil {
					m[dil] = map[string]string{}
				}
			} else if k, v, ok := strings.Cut(s, "="); ok && dil != "" {
				m[dil][k] = v
			}
		}
	}
	return m
}

func dilBul(aday ...string) string {
	for _, a := range aday {
		if len(a) >= 2 && metin[strings.ToLower(a[:2])] != nil {
			return strings.ToLower(a[:2])
		}
	}
	return "en"
}

func T(k string) string {
	if v, ok := metin[dilKodu][k]; ok {
		return v
	}
	return metin["en"][k]
}
func F(k string, a ...any) string {
	s := T(k)
	for i, v := range a {
		s = strings.ReplaceAll(s, fmt.Sprintf("{%d}", i), fmt.Sprint(v))
	}
	return s
}
