package main

import "fmt"

func main() {
	var nama, pilihTipe, pilihanDest, namaDestinasi, namaPilih, ulang string
	var tipe rune
	var jumlah, hargaDasar, hargaDestinasi, hargaPilih, diskon int
	var persenDiskon, totalBayar float64
	var selesaiDest, namaValid, sudah1, sudah2, sudah3, sudah4 bool

	ulang = "y"
	for ulang == "y" || ulang == "Y" {
		fmt.Printf("========================================\n")
		fmt.Printf("     LOKET TIKET MUSEUM GEOLOGI\n")
		fmt.Printf("========================================\n")

		pilihTipe = ""
		jumlah = 0
		sudah1 = false
		sudah2 = false
		sudah3 = false
		sudah4 = false

		namaValid = false
		for !namaValid {
			nama = ""
			fmt.Printf("Nama pemesan (tanpa spasi, huruf saja): ")
			fmt.Scanf(" %s", &nama)

			if nama != "" {
				hurufAwal := (nama >= "A" && nama < "[") || (nama >= "a" && nama < "{")
				if hurufAwal {
					namaValid = true
				} else {
					fmt.Printf("Input tidak valid! Nama harus diawali huruf alfabet tanpa spasi.\n")
				}
			}
		}

		for pilihTipe != "B" && pilihTipe != "b" && pilihTipe != "P" && pilihTipe != "p" {
			fmt.Printf("\nPilih Jenis Tiket:\n")
			fmt.Printf("  [B] Biasa (Tiket Museum Saja)\n")
			fmt.Printf("  [P] Paket (Tiket Museum + Keliling Destinasi Geologi)\n")
			fmt.Printf("Masukkan pilihan (B/P): ")
			fmt.Scanf(" %s", &pilihTipe)
		}

		hargaDasar = 20000
		hargaDestinasi = 0

		if pilihTipe == "P" || pilihTipe == "p" {
			tipe = 'P'
			namaDestinasi = ""
			selesaiDest = false

			fmt.Printf("\nPilih Tujuan Destinasi Paket (ketik 0 untuk selesai):\n")
			fmt.Printf("  1. Bunker        (+ Rp 20.500)\n")
			fmt.Printf("  2. Lokasi Batuan (+ Rp 25.500)\n")
			fmt.Printf("  3. Sungai        (+ Rp 30.500)\n")
			fmt.Printf("  4. Mini Zoo      (+ Rp 35.000)\n")

			for !selesaiDest {
				pilihanDest = ""
				namaPilih = ""
				hargaPilih = 0

				fmt.Printf("Masukkan nomor destinasi (1-4, atau 0 selesai): ")
				fmt.Scanf(" %s", &pilihanDest)

				if pilihanDest == "1" {
					namaPilih = "Bunker"
					if !sudah1 {
						hargaPilih = 20500
						sudah1 = true
					}
				} else if pilihanDest == "2" {
					namaPilih = "Lokasi Batuan"
					if !sudah2 {
						hargaPilih = 25500
						sudah2 = true
					}
				} else if pilihanDest == "3" {
					namaPilih = "Sungai"
					if !sudah3 {
						hargaPilih = 30500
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
						fmt.Printf("Pilih minimal 1 destinasi sebelum mengetik 0!\n")
					}
				} else {
					fmt.Printf("Pilihan tidak dikenali! Masukkan angka 1-4 atau 0.\n")
				}

				if namaPilih != "" && hargaPilih == 0 {
					fmt.Printf("Destinasi %s sudah dipilih sebelumnya!\n", namaPilih)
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
			jumlah = 0
			fmt.Printf("\nJumlah tiket: ")
			fmt.Scanf(" %d", &jumlah)
			if jumlah <= 0 {
				fmt.Printf("Jumlah tiket harus lebih dari 0.\n")
			}
		}

		persenDiskon = 0.0
		if jumlah >= 30 {
			persenDiskon = 0.20
		}

		totalBayar = float64((hargaDasar+hargaDestinasi)*jumlah) * (1.0 - persenDiskon)
		diskon = int(float64((hargaDasar+hargaDestinasi)*jumlah) * persenDiskon)

		// 6. Cetak struk satu kali untuk pemesanan ini
		fmt.Printf("\n========== STRUK MUSEUM GEOLOGI ==========\n")
		fmt.Printf("Pemesan       : %s\n", nama)
		fmt.Printf("Tipe Tiket    : %c\n", tipe)
		fmt.Printf("Destinasi     : %s\n", namaDestinasi)
		fmt.Printf("Harga Museum  : Rp %d\n", hargaDasar)
		if tipe == 'P' {
			fmt.Printf("Biaya Paket   : Rp %d / tiket\n", hargaDestinasi)
		}
		fmt.Printf("Jumlah Tiket  : %d\n", jumlah)
		fmt.Printf("Diskon        : Rp %d\n", diskon)
		fmt.Printf("Total Bayar   : Rp %d\n", int(totalBayar))
		fmt.Printf("==========================================\n")

		// 7. Tanya apakah ingin mengulang dari input nama untuk bikin struk baru
		ulang = ""
		for ulang != "y" && ulang != "Y" && ulang != "t" && ulang != "T" {
			fmt.Printf("Buat pemesanan & struk baru dari input nama? (y/t): ")
			fmt.Scanf(" %s", &ulang)
		}
	}
}
