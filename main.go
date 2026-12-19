package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	imenaFailov := os.Args[1:]
	if len(imenaFailov) == 0 {
		dannie, oshibka := io.ReadAll(os.Stdin)
		obrabotkaKarty(string(dannie), oshibka, false)
	} else {
		for i := 0; i < len(imenaFailov); i++ {
			tekst, oshibka := chitaemKartu(imenaFailov[i])
			obrabotkaKarty(tekst, oshibka, len(imenaFailov) > 1)
		}
	}
}
func obrabotkaKarty(tekst string, oshibka error, neskolkoFailov bool) {
	if oshibka != nil {
		vivodOshibki(neskolkoFailov)
		return
	}
	karta, pustaya, zapolnenie, pravilno := razborKarty(tekst)
	if !pravilno {
		vivodOshibki(neskolkoFailov)
		return
	}
	maxStroka, maxStolbec, maxRazmer := poiskKvadrata(karta, pustaya)
	zapolnyaemKvadrat(karta, maxStroka, maxStolbec, maxRazmer, zapolnenie)
	vivodKarty(karta)
	if neskolkoFailov {
		fmt.Println()
	}
}
func vivodKarty(karta [][]byte) {
	for stroka := 0; stroka < len(karta); stroka++ {
		fmt.Println(string(karta[stroka]))
	}
}
func vivodOshibki(neskolkoFailov bool) {
	fmt.Fprintln(os.Stderr, "map error")
	if neskolkoFailov {
		fmt.Fprintln(os.Stderr)
	}
}
