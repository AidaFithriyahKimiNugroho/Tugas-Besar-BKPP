package main

import "fmt"

func main() {
	var nama, pilihTipe, pilihanDest, namaDestinasi, namaPilih, ulang, cetakLagi, buang string
	var tipe rune
	var jumlah, hargaDasar, hargaDestinasi, hargaPilih, diskon int
	var persenDiskon, totalBayar float64
	var selesaiDest, namaValid, sudah1, sudah2, sudah3, sudah4 bool

	ulang = "y"
	for ulang == "y" || ulang == "Y" {
		fmt.Println("========================================")
		fmt.Println("     LOKET TIKET MUSEUM GEOLOGI")
		fmt.Println("========================================")

		pilihTipe = ""
		jumlah = 0
		sudah1 = false
		sudah2 = false
		sudah3 = false
		sudah4 = false

		// 1. Validasi nama tanpa len dan tanpa array
		namaValid = false
		for !namaValid {
			nama = ""
			fmt.Print("Nama pemesan (tanpa spasi, huruf saja): ")
			fmt.Scan(&nama)

			if nama != "" {
				hurufAwal := (nama >= "A" && nama < "[") || (nama >= "a" && nama < "{")
				if hurufAwal {
					namaValid = true
				} else {
					fmt.Println("Input tidak valid! Nama harus diawali huruf alfabet tanpa spasi.")
				}
			}
		}

		// 2. Pemilihan jenis tiket (B atau P)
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

			// 3. Pemilihan destinasi tanpa duplikasi (1-4 maksimal sekali)
			for !selesaiDest {
				pilihanDest = ""
				namaPilih = ""
				hargaPilih = 0

				fmt.Print("Masukkan nomor destinasi (1-4, atau 0 selesai): ")
				fmt.Scan(&pilihanDest)

				if pilihanDest == "1" {
					namaPilih = "Bunker"
					if !sudah1 {
						hargaPilih = 20000
						sudah1 = true
					}
				} else if pilihanDest == "2" {
					namaPilih = "Lokasi Batuan"
					if !sudah2 {
						hargaPilih = 25000
						sudah2 = true
					}
				} else if pilihanDest == "3" {
					namaPilih = "Sungai"
					if !sudah3 {
						hargaPilih = 30000
						sudah3 = true
					}
				} else if pilihanDest == "4" {
					namaPilih = "Mini Zoo"
					if !sudah4 {
						hargaPilih = 35000
						sudah4 = true
					}
				} else if pilihanDest == "0" {
					if namaDestinasi != "" {
						selesaiDest = true
					} else {
						fmt.Println("Pilih minimal 1 destinasi sebelum mengetik 0!")
					}
				} else {
					fmt.Println("Pilihan tidak dikenali! Masukkan angka 1-4 atau 0.")
				}

				if namaPilih != "" && hargaPilih == 0 {
					fmt.Println("Destinasi", namaPilih, "sudah dipilih sebelumnya!")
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

		// 4. Input jumlah tiket positif
		jumlah = 0
		for jumlah <= 0 {
			buang = ""
			fmt.Print("\nJumlah tiket: ")
			fmt.Scanf("%d", &jumlah)
			fmt.Scanf("%s\n", &buang)

			if jumlah <= 0 {
				fmt.Println("Jumlah tiket harus berupa angka lebih dari 0.")
				jumlah = 0
			}
		}

		// 5. Perhitungan menggunakan float64 untuk persentase diskon & total bayar
		persenDiskon = 0.0
		if jumlah >= 30 {
			persenDiskon = 0.20
		}

		totalBayar = float64((hargaDasar+hargaDestinasi)*jumlah) * (1.0 - persenDiskon)
		diskon = int(float64((hargaDasar+hargaDestinasi)*jumlah) * persenDiskon)

		// 6. Cetak struk (bisa dicetak ulang)
		cetakLagi = "y"
		for cetakLagi == "y" || cetakLagi == "Y" {
			fmt.Println("\n========== STRUK MUSEUM GEOLOGI ==========")
			fmt.Println("Pemesan       :", nama)
			fmt.Printf("Tipe Tiket    : %c\n", tipe)
			fmt.Println("Destinasi     :", namaDestinasi)
			fmt.Println("Harga Museum  : Rp", hargaDasar)
			if tipe == 'P' {
				fmt.Println("Biaya Paket   : Rp", hargaDestinasi, "/ tiket")
			}
			fmt.Println("Jumlah Tiket  :", jumlah)
			fmt.Println("Diskon        : Rp", diskon)
			fmt.Printf("Total Bayar   : Rp %.0f\n", totalBayar)
			fmt.Println("==========================================")

			cetakLagi = ""
			for cetakLagi != "y" && cetakLagi != "Y" && cetakLagi != "t" && cetakLagi != "T" {
				fmt.Print("Cetak struk ini lagi? (y/t): ")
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
