package main

import "fmt"

func main() {
	var nama, pilihTipe, namaKategori, namaDestinasi string
	var tipe rune
	var kategori, pilihDestinasi, jumlah, hargaDasar, hargaDestinasi, totalHargaSatuan int
	var diskon, totalBayar float64
	var ulang string = "y"
	var cetakLagi string

	for ulang == "y" || ulang == "Y" {
		// Reset variabel setiap transaksi baru
		pilihTipe = ""
		pilihDestinasi = 0
		kategori = 0
		jumlah = 0
		hargaDasar = 0
		hargaDestinasi = 0
		namaDestinasi = "Hanya Museum (Tanpa Destinasi)"
		diskon = 0.0

		fmt.Println("========================================")
		fmt.Println("     LOKET TIKET MUSEUM GEOLOGI")
		fmt.Println("========================================")

		// 1. Input Nama Pemesan
		fmt.Print("Nama pemesan (1 kata): ")
		fmt.Scan(&nama)

		// 2. Sanitasi Tipe Tiket (B = Biasa/Museum Saja | P = Paket + Destinasi)
		for pilihTipe != "B" && pilihTipe != "b" && pilihTipe != "P" && pilihTipe != "p" {
			fmt.Println("\nPilih Jenis Tiket:")
			fmt.Println("  [B] Biasa (Tiket Museum Saja)")
			fmt.Println("  [P] Paket (Tiket Museum + Keliling Destinasi Geologi)")
			fmt.Print("Masukkan pilihan (B/P): ")
			fmt.Scan(&pilihTipe)

			if pilihTipe != "B" && pilihTipe != "b" && pilihTipe != "P" && pilihTipe != "p" {
				fmt.Println("Input salah! Silakan ketik B atau P.")
			}
		}

		// 3. Jika memilih PAKET (P), wajib pilih tujuan destinasi
		if pilihTipe == "P" || pilihTipe == "p" {
			tipe = 'P'
			for pilihDestinasi < 1 || pilihDestinasi > 4 {
				fmt.Println("\nPilih Tujuan Destinasi Paket:")
				fmt.Println("  1. Bunker        (+ Rp 20.000)")
				fmt.Println("  2. Lokasi Batuan (+ Rp 25.000)")
				fmt.Println("  3. Sungai        (+ Rp 30.000)")
				fmt.Println("  4. Mini Zoo      (+ Rp 35.000)")
				fmt.Print("Masukkan nomor destinasi (1-4): ")
				fmt.Scan(&pilihDestinasi)

				if pilihDestinasi < 1 || pilihDestinasi > 4 {
					fmt.Println("Input salah! Pilih angka 1 sampai 4.")
				}
			}

			if pilihDestinasi == 1 {
				namaDestinasi = "Bunker"
				hargaDestinasi = 20000
			} else if pilihDestinasi == 2 {
				namaDestinasi = "Lokasi Batuan"
				hargaDestinasi = 25000
			} else if pilihDestinasi == 3 {
				namaDestinasi = "Sungai"
				hargaDestinasi = 30000
			} else if pilihDestinasi == 4 {
				namaDestinasi = "Mini Zoo"
				hargaDestinasi = 35000
			}
		} else {
			tipe = 'B'
			hargaDestinasi = 0
		}

		// 4. Sanitasi Kategori Pengunjung (Mahasiswa, Anak-anak, Lansia, Umum)
		for kategori < 1 || kategori > 4 {
			fmt.Println("\nPilih Kategori Pengunjung:")
			fmt.Println("  1. Pelajar / Mahasiswa")
			fmt.Println("  2. Anak-anak")
			fmt.Println("  3. Lansia")
			fmt.Println("  4. Umum")
			fmt.Print("Masukkan nomor kategori (1-4): ")
			fmt.Scan(&kategori)

			if kategori < 1 || kategori > 4 {
				fmt.Println("Input salah! Pilih angka 1 sampai 4.")
			}
		}

		// 5. Sanitasi Jumlah Tiket (Minimal 1)
		for jumlah <= 0 {
			fmt.Print("\nJumlah tiket: ")
			fmt.Scan(&jumlah)

			if jumlah <= 0 {
				fmt.Println("Input salah! Jumlah tiket minimal 1.")
			}
		}

		// ==========================================
		// PENENTUAN HARGA TIKET MUSEUM & DISKON
		// (Silakan sesuaikan nominal harganya jika perlu)
		// ==========================================
		if kategori == 1 {
			namaKategori = "Pelajar / Mahasiswa"
			hargaDasar = 30000
			diskon = 0.10 // Diskon 10%
		} else if kategori == 2 {
			namaKategori = "Anak-anak"
			hargaDasar = 20000
			diskon = 0.15 // Diskon 15%
		} else if kategori == 3 {
			namaKategori = "Lansia"
			hargaDasar = 25000
			diskon = 0.20 // Diskon 20%
		} else {
			namaKategori = "Umum"
			hargaDasar = 50000
			if jumlah > 50 {
				diskon = 0.15 // Diskon rombongan 15%
			} else {
				diskon = 0.0
			}
		}

		// Harga total per tiket = Harga Tiket Museum + Tambahan Harga Destinasi
		totalHargaSatuan = hargaDasar + hargaDestinasi
		totalBayar = float64(totalHargaSatuan*jumlah) * (1 - diskon)

		// ==========================================
		// 6. FOR UNTUK MENCETAK STRUK LAGI
		// ==========================================
		cetakLagi = "y"
		for cetakLagi == "y" || cetakLagi == "Y" {
			fmt.Println("\n========== STRUK MUSEUM GEOLOGI ==========")
			fmt.Println("Pemesan      :", nama)
			fmt.Println("Tipe Tiket   :", string(tipe))
			fmt.Println("Kategori     :", namaKategori)
			fmt.Println("Destinasi    :", namaDestinasi)
			fmt.Println("Harga Museum : Rp", hargaDasar)
			if tipe == 'P' {
				fmt.Println("Biaya Paket  : Rp", hargaDestinasi)
			}
			fmt.Println("Jumlah Tiket :", jumlah)
			fmt.Println("Diskon       :", int(diskon*100), "%")
			fmt.Println("Total Bayar  : Rp", int(totalBayar))
			fmt.Println("==========================================")

			// Sanitasi cetak struk lagi
			cetakLagi = ""
			for cetakLagi != "y" && cetakLagi != "Y" && cetakLagi != "t" && cetakLagi != "T" {
				fmt.Print("\nCetak struk ini lagi? (y/t): ")
				fmt.Scan(&cetakLagi)

				if cetakLagi != "y" && cetakLagi != "Y" && cetakLagi != "t" && cetakLagi != "T" {
					fmt.Println("Input salah! Ketik 'y' untuk cetak lagi atau 't' untuk lanjut.")
				}
			}
		}

		// ==========================================
		// 7. SANITASI TRANSAKSI BARU
		// ==========================================
		ulang = ""
		for ulang != "y" && ulang != "Y" && ulang != "t" && ulang != "T" {
			fmt.Print("\nTransaksi baru lagi? (y/t): ")
			fmt.Scan(&ulang)

			if ulang != "y" && ulang != "Y" && ulang != "t" && ulang != "T" {
				fmt.Println("Input salah! Ketik 'y' atau 't'.")
			}
		}
		fmt.Println()
	}

	fmt.Println("Terima kasih telah berkunjung ke Museum Geologi!")
}
