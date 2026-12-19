package main

func poiskKvadrata(karta [][]byte, pustaya byte) (int, int, int) {
	visota := len(karta)
	shirina := len(karta[0])
	tablica := make([][]int, visota)
	for stroka := 0; stroka < visota; stroka++ {
		tablica[stroka] = make([]int, shirina)
	}
	maxRazmer := 0
	maxStroka := 0
	maxStolbec := 0
	for stroka := 0; stroka < visota; stroka++ {
		for stolbec := 0; stolbec < shirina; stolbec++ {
			if karta[stroka][stolbec] == pustaya {
				if stroka == 0 || stolbec == 0 {
					tablica[stroka][stolbec] = 1
				} else {
					verh := tablica[stroka-1][stolbec]
					levo := tablica[stroka][stolbec-1]
					diagonal := tablica[stroka-1][stolbec-1]
					tablica[stroka][stolbec] =
						minimum(verh, levo, diagonal) + 1
				}
				if tablica[stroka][stolbec] > maxRazmer {

					maxRazmer = tablica[stroka][stolbec]

					maxStroka = stroka - maxRazmer + 1
					maxStolbec = stolbec - maxRazmer + 1
				}
			}
		}
	}

	return maxStroka, maxStolbec, maxRazmer
}

func minimum(a int, b int, c int) int {
	min := a
	if b < min {
		min = b
	}
	if c < min {
		min = c
	}
	return min
}

func zapolnyaemKvadrat(
	karta [][]byte,
	maxStroka int,
	maxStolbec int,
	maxRazmer int,
	zapolnenie byte,
) {

	for stroka := maxStroka; stroka < maxStroka+maxRazmer; stroka++ {
		for stolbec := maxStolbec; stolbec < maxStolbec+maxRazmer; stolbec++ {
			karta[stroka][stolbec] = zapolnenie
		}
	}
}
