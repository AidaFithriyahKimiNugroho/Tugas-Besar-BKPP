package main

import "fmt"

func main() {
	var nama, pilihTipe, pilihanDest, namaDestinasi, namaPilih, ulang, cetakLagi string
	var tipe rune
	var jumlah, hargaDasar, hargaDestinasi, hargaPilih, diskon, totalBayar int
	var selesaiDest, huruf bool

	ulang = "y"
	for ulang == "y" || ulang == "Y" {
		fmt.Println("========================================")
		fmt.Println("     LOKET TIKET MUSEUM GEOLOGI")
		fmt.Println("========================================")

		pilihTipe = ""
		jumlah = 0

		huruf = false
		for !huruf {
			fmt.Print("Nama pemesan: ")
			fmt.Scan(&nama)
			huruf = (nama >= "A" && nama < "[") || (nama >= "a" && nama < "{")
		}

		for pilihTipe != "B" && pilihTipe != "b" && pilihTipe != "P" && pilihTipe != "p" {
			fmt.Println("\nPilih Jenis Tiket:")
			fmt.Println("  [B] Biasa (Tiket Museum Saja)")
			fmt.Println("  [P] Paket (Tiket Museum + Keliling Destinasi Geologi)")
			fmt.Print("Masukkan pilihan (B/P): ")
			fmt.Scan(&pilihTipe)
		}

		hargaDasar = 20000
		hargaDestinasi = 0
		if pilihTipe == "P" || pilihTipe == "p" {
			tipe = 'P'
			namaDestinasi = ""
			selesaiDest = false

			fmt.Println("\nPilih Tujuan Destinasi Paket (ketik 0 untuk selesai):")
			fmt.Println("  1. Bunker        (+ Rp 20.000)")
			fmt.Println("  2. Lokasi Batuan (+ Rp 25.000)")
			fmt.Println("  3. Sungai        (+ Rp 30.000)")
			fmt.Println("  4. Mini Zoo      (+ Rp 35.000)")

			for !selesaiDest {
				fmt.Print("Masukkan nomor destinasi (1-4, atau 0 selesai): ")
				fmt.Scan(&pilihanDest)

				hargaPilih = 0
				if pilihanDest == "1" {
					hargaPilih = 20000
					namaPilih = "Bunker"
				} else if pilihanDest == "2" {
					hargaPilih = 25000
					namaPilih = "Lokasi Batuan"
				} else if pilihanDest == "3" {
					hargaPilih = 30000
					namaPilih = "Sungai"
				} else if pilihanDest == "4" {
					hargaPilih = 35000
					namaPilih = "Mini Zoo"
				} else if pilihanDest == "0" && namaDestinasi != "" {
					selesaiDest = true
				}

				if hargaPilih > 0 {
					hargaDestinasi = hargaDestinasi + hargaPilih
					if namaDestinasi != "" {
						namaDestinasi = namaDestinasi + ", "
					}
					namaDestinasi = namaDestinasi + namaPilih
				}
			}
		} else {
			tipe = 'B'
			namaDestinasi = "Hanya Museum (Tanpa Destinasi)"
		}

		for jumlah <= 0 {
			fmt.Print("\nJumlah tiket: ")
			fmt.Scan(&jumlah)
		}

		diskon = 0
		totalBayar = (hargaDasar + hargaDestinasi) * jumlah
		if jumlah >= 30 {
			diskon = totalBayar * 20 / 100
		}
		totalBayar = totalBayar - diskon

		cetakLagi = "y"
		for cetakLagi == "y" || cetakLagi == "Y" {
			fmt.Println("\n========== STRUK MUSEUM GEOLOGI ==========")
			fmt.Println("Pemesan       :", nama)
			fmt.Println("Tipe Tiket    :", string(tipe))
			fmt.Println("Destinasi     :", namaDestinasi)
			fmt.Println("Harga Museum  : Rp", hargaDasar)
			if tipe == 'P' {
				fmt.Println("Biaya Paket   : Rp", hargaDestinasi, "/ tiket")
			}
			fmt.Println("Jumlah Tiket  :", jumlah)
			fmt.Println("Diskon        : Rp", diskon)
			fmt.Println("Total Bayar   : Rp", totalBayar)
			fmt.Println("==========================================")

			cetakLagi = ""
			for cetakLagi != "y" && cetakLagi != "Y" && cetakLagi != "t" && cetakLagi != "T" {
				fmt.Print("\nCetak struk ini lagi? (y/t): ")
				fmt.Scan(&cetakLagi)
			}
		}

		ulang = ""
		for ulang != "y" && ulang != "Y" && ulang != "t" && ulang != "T" {
			fmt.Print("\nTransaksi baru lagi? (y/t): ")
			fmt.Scan(&ulang)
		}
		fmt.Println()
	}

	fmt.Println("Terima kasih telah berkunjung ke Museum Geologi!")
}
