package main

import (
	"os"
	"strconv"
	"strings"
)

func chitaemKartu(imyaFaila string) (string, error) {
	dannie, oshibka := os.ReadFile(imyaFaila)
	if oshibka != nil {
		return "", oshibka
	} else {
		return string(dannie), nil
	}
}
func razborKarty(tekst string) ([][]byte, byte, byte, bool) {
	if !strings.HasSuffix(tekst, "\n") {
		return nil, 0, 0, false
	}
	stroki := strings.Split(tekst, "\n")
	zagolovok := stroki[0]
	dlina := len(zagolovok)
	if dlina < 4 {
		return nil, 0, 0, false
	}
	pustaya := zagolovok[dlina-3]
	prepyatstvie := zagolovok[dlina-2]
	zapolnenie := zagolovok[dlina-1]
	if !proverkaSimvolov(pustaya, prepyatstvie, zapolnenie) {
		return nil, 0, 0, false
	}
	chislo := zagolovok[:dlina-3]
	for i := 0; i < len(chislo); i++ {
		if chislo[i] < '0' || chislo[i] > '9' {
			return nil, 0, 0, false
		}
	}
	visota, oshibka := strconv.Atoi(chislo)

	if oshibka != nil {
		return nil, 0, 0, false
	}
	strokiKarty := stroki[1 : len(stroki)-1]
	if len(strokiKarty) == 0 || len(strokiKarty) != visota {
		return nil, 0, 0, false
	}
	shirina := len(strokiKarty[0])
	if !proverkaRazmerov(visota, shirina) {
		return nil, 0, 0, false
	}
	karta := make([][]byte, visota)
	for stroka := 0; stroka < visota; stroka++ {
		if len(strokiKarty[stroka]) != shirina {
			return nil, 0, 0, false
		}
		karta[stroka] = []byte(strokiKarty[stroka])
		for stolbec := 0; stolbec < shirina; stolbec++ {
			simvol := karta[stroka][stolbec]
			if simvol != pustaya && simvol != prepyatstvie {
				return nil, 0, 0, false
			}
		}
	}

	return karta, pustaya, zapolnenie, true
}
