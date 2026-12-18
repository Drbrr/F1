package main

import "fmt"

func main() {
	var namaTim string
	var inputKode string
	var kodePit byte
	var timeLossDasar float64
	var selisihWaktu float64
	var statusPitWindow string
	var pitWindowTerbuka bool
	var keputusanStrategi string

	fmt.Println("=== PENGECEK PIT STOP & TIME LOSS F1 ===")
	fmt.Print("Masukkan nama tim: ")
	fmt.Scanln(&namaTim)

	for {
		fmt.Print("Masukkan kode pit (N = Normal, S = Safety Car, V = Virtual SC): ")
		fmt.Scanln(&inputKode)
		if len(inputKode) == 1 {
			kodePit = inputKode[0]
			if kodePit == 'N' || kodePit == 'S' || kodePit == 'V' {
				break
			}
		}
		fmt.Println("Error: Kode pit tidak valid. Gunakan 'N', 'S', atau 'V'.")
	}

	for {
		fmt.Print("Masukkan estimasi time loss dasar (detik, > 0): ")
		fmt.Scanln(&timeLossDasar)
		if timeLossDasar > 0 {
			break
		}
		fmt.Println("Error: Time loss dasar harus lebih besar dari 0.")
	}

	for {
		fmt.Print("Masukkan selisih waktu / gap saat ini (detik, >= 0): ")
		fmt.Scanln(&selisihWaktu)
		if selisihWaktu >= 0 {
			break
		}
		fmt.Println("Error: Selisih waktu tidak boleh negatif.")
	}

	for {
		fmt.Print("Apakah pit window terbuka? (y/n): ")
		fmt.Scanln(&statusPitWindow)
		if statusPitWindow == "y" || statusPitWindow == "Y" {
			pitWindowTerbuka = true
			break
		} else if statusPitWindow == "n" || statusPitWindow == "N" {
			pitWindowTerbuka = false
			break
		}
		fmt.Println("Error: Input harus 'y' atau 'n'.")
	}

	batasGapAman := 15.0
	putaranPantau := 0
	maxPantau := 5

	for pitWindowTerbuka && selisihWaktu < batasGapAman && putaranPantau < maxPantau {
		putaranPantau++
		selisihWaktu += 2.0
		fmt.Printf("[Pantau #%d] Gap terupdate menjadi %.1f detik\n", putaranPantau, selisihWaktu)
	}

	var timeLossEfektif float64
	if kodePit == 'S' {
		timeLossEfektif = timeLossDasar - 9.0
	} else if kodePit == 'V' {
		timeLossEfektif = timeLossDasar - 6.0
	} else {
		timeLossEfektif = timeLossDasar
	}

	if timeLossEfektif < 1.0 {
		timeLossEfektif = 1.0
	}

	if pitWindowTerbuka && selisihWaktu >= timeLossEfektif {
		keputusanStrategi = "MENGUNTUNGKAN - Masuk pit aman"
	} else if !pitWindowTerbuka {
		keputusanStrategi = "RUGI / TUNDA - Pit window belum terbuka"
	} else {
		keputusanStrategi = "RUGI - Gap belum cukup untuk menutup time loss"
	}

	fmt.Printf("Time Loss Efektif: %.1fs | Keputusan: %s\n", timeLossEfektif, keputusanStrategi)
}
