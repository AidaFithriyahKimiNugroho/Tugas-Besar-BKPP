package main

import "fmt"

func main() {
	var nama, pilih string
	var tipe rune
	var jumlah, harga int
	var diskon, totalBayar float64
	var pelajar bool
	var ulang string = "y"

	for ulang == "y" {
		fmt.Print("Nama pemesan: ")
		fmt.Scan(&nama)

		fmt.Print("Pilih tiket (B = Biasa | P = Paket): ")
		fmt.Scan(&pilih)

		if pilih == "P" || pilih == "p" {
			tipe = 'P'
		} else {
			tipe = 'B'
		}

		fmt.Print("Jumlah tiket: ")
		fmt.Scan(&jumlah)

		fmt.Print("Apakah pelajar/mahasiswa? (true/false): ")
		fmt.Scan(&pelajar)

		if tipe == 'P' {
			if pelajar {
				harga = 50000
				diskon = 0.10
			} else {
				harga = 75000
				if jumlah > 50 {
					diskon = 0.15
				} else {
					diskon = 0.0
				}
			}
		} else {
			if pelajar {
				harga = 30000
				diskon = 0.10
			} else {
				harga = 50000
				if jumlah > 50 {
					diskon = 0.15
				} else {
					diskon = 0.0
				}
			}
		}

		totalBayar = float64(harga*jumlah) * (1 - diskon)

		fmt.Println("\n--- Struk ---")
		fmt.Println("Pemesan :", nama)
		fmt.Println("Tipe    :", string(tipe))
		fmt.Println("Pelajar :", pelajar)
		fmt.Println("Total   : Rp", int(totalBayar))

		fmt.Print("\nTransaksi lagi? (y/t): ")
		fmt.Scan(&ulang)
	}
}
