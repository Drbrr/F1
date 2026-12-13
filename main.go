package main

import "fmt"

func main() {
	var namaTim string
	var keputusanStrategi string
	var kodePit byte
	var waktuPitStop float64
	var timeLossDasar float64
	var selisihWaktu float64
	var pitWindowTerbuka bool
	var statusPitWindow string

	namaTim = "Red Bull Racing"
	keputusanStrategi = ""
	kodePit = 'N'
	waktuPitStop = 2.4
	timeLossDasar = 21.0
	selisihWaktu = 10.0
	pitWindowTerbuka = true
	statusPitWindow = "y"

	fmt.Println("Tim:", namaTim, "| Keputusan:", keputusanStrategi)
	fmt.Printf("Kode Pit: %c | Pit Stop: %.1fs | Time Loss Dasar: %.1fs | Gap: %.1fs | Window: %t (%s)\n",
		kodePit, waktuPitStop, timeLossDasar, selisihWaktu, pitWindowTerbuka, statusPitWindow)
}
