package main

import "fmt"

func main() {
	var namaPetugas, namaTamu, tipeKamar, namaKamar, inputMember, keteranganDiskon string
	var tglIn, blnIn, thnIn, tglOut, blnOut, thnOut int
	var maxHari, jumlahMalam, minggu, sisaHari int
	var totalHariIn, totalHariOut int
	var jumlahTamu, i, tarifPerMalam int
	var statusMember, tanggalValid bool
	var diskon, nominalDiskon, totalSebelumDiskon, totalBiaya, totalPendapatan, rataRata float64

	totalPendapatan = 0
	jumlahTamu = 0

	fmt.Println("=======================================================")
	fmt.Println("          SISTEM RESERVASI & KASIR HOTEL               ")
	fmt.Println("=======================================================")
	fmt.Println(" Daftar Tarif Kamar:")
	fmt.Println("  [S] Standard  : Rp150000 / malam")
	fmt.Println("  [D] Deluxe    : Rp300000 / malam")
	fmt.Println("  [V] VIP Suite : Rp500000 / malam")
	fmt.Println("-------------------------------------------------------")
	fmt.Print(" Nama petugas jaga (1 kata) : ")
	fmt.Scan(&namaPetugas)
	fmt.Println("=======================================================")

	fmt.Print("\nNama tamu (1 kata, atau 'selesai' untuk tutup kasir): ")
	fmt.Scan(&namaTamu)

	// Perulangan input data tamu selama belum mengetik selesai
	for namaTamu != "selesai" && namaTamu != "SELESAI" {
		// Validasi pilihan tipe kamar
		for {
			fmt.Print("Tipe kamar (S/D/V)             : ")
			fmt.Scan(&tipeKamar)
			if tipeKamar != "S" && tipeKamar != "s" && tipeKamar != "D" &&
				tipeKamar != "d" && tipeKamar != "V" && tipeKamar != "v" {
				fmt.Println(" [!] Tipe kamar tidak valid! Pilih S, D, atau V.")
			} else {
				break
			}
		}

		// Validasi tanggal check-in di kalender
		for {
			fmt.Print("Tanggal check-in (D M YYYY, cth 8 1 2026)  : ")
			fmt.Scan(&tglIn, &blnIn, &thnIn)

			if thnIn < 1 || blnIn < 1 || blnIn > 12 || tglIn < 1 {
				tanggalValid = false
			} else {
				if blnIn == 2 {
					if (thnIn%4 == 0 && thnIn%100 != 0) || (thnIn%400 == 0) {
						maxHari = 29
					} else {
						maxHari = 28
					}
				} else if blnIn == 4 || blnIn == 6 || blnIn == 9 || blnIn == 11 {
					maxHari = 30
				} else {
					maxHari = 31
				}
				tanggalValid = (tglIn <= maxHari)
			}

			if !tanggalValid {
				fmt.Println(" [!] Tanggal check-in tidak valid di kalender!")
			} else {
				break
			}
		}

		// Validasi tanggal check-out dan pastikan setelah tanggal check-in
		for {
			fmt.Print("Tanggal check-out (D M YYYY, cth 15 1 2026): ")
			fmt.Scan(&tglOut, &blnOut, &thnOut)

			if thnOut < 1 || blnOut < 1 || blnOut > 12 || tglOut < 1 {
				tanggalValid = false
			} else {
				if blnOut == 2 {
					if (thnOut%4 == 0 && thnOut%100 != 0) || (thnOut%400 == 0) {
						maxHari = 29
					} else {
						maxHari = 28
					}
				} else if blnOut == 4 || blnOut == 6 || blnOut == 9 || blnOut == 11 {
					maxHari = 30
				} else {
					maxHari = 31
				}
				tanggalValid = (tglOut <= maxHari)
			}

			if !tanggalValid {
				fmt.Println(" [!] Tanggal check-out tidak valid di kalender!")
			} else {
				// Hitung total hari check-in
				totalHariIn = thnIn*365 + (thnIn-1)/4 - (thnIn-1)/100 + (thnIn-1)/400
				for i = 1; i < blnIn; i++ {
					if i == 2 {
						if (thnIn%4 == 0 && thnIn%100 != 0) || (thnIn%400 == 0) {
							totalHariIn = totalHariIn + 29
						} else {
							totalHariIn = totalHariIn + 28
						}
					} else if i == 4 || i == 6 || i == 9 || i == 11 {
						totalHariIn = totalHariIn + 30
					} else {
						totalHariIn = totalHariIn + 31
					}
				}
				totalHariIn = totalHariIn + tglIn

				// Hitung total hari check-out
				totalHariOut = thnOut*365 + (thnOut-1)/4 - (thnOut-1)/100 + (thnOut-1)/400
				for i = 1; i < blnOut; i++ {
					if i == 2 {
						if (thnOut%4 == 0 && thnOut%100 != 0) || (thnOut%400 == 0) {
							totalHariOut = totalHariOut + 29
						} else {
							totalHariOut = totalHariOut + 28
						}
					} else if i == 4 || i == 6 || i == 9 || i == 11 {
						totalHariOut = totalHariOut + 30
					} else {
						totalHariOut = totalHariOut + 31
					}
				}
				totalHariOut = totalHariOut + tglOut

				jumlahMalam = totalHariOut - totalHariIn
				if jumlahMalam <= 0 {
					fmt.Println(" [!] Tanggal check-out harus setelah check-in!")
				} else {
					break
				}
			}
		}

		// Validasi status member
		for {
			fmt.Print("Status member? (y/n)           : ")
			fmt.Scan(&inputMember)
			if inputMember != "y" && inputMember != "Y" &&
				inputMember != "n" && inputMember != "N" {
				fmt.Println(" [!] Input tidak valid! Masukkan 'y' atau 'n'.")
			} else {
				break
			}
		}

		statusMember = (inputMember == "y" || inputMember == "Y")

		// Penentuan tarif dan nama kamar
		if tipeKamar == "S" || tipeKamar == "s" {
			tarifPerMalam = 150000
			namaKamar = "Standard"
		} else if tipeKamar == "D" || tipeKamar == "d" {
			tarifPerMalam = 300000
			namaKamar = "Deluxe"
		} else {
			tarifPerMalam = 500000
			namaKamar = "VIP Suite"
		}

		// Penentuan diskon bertingkat
		if statusMember && jumlahMalam >= 3 {
			diskon = 0.15
			keteranganDiskon = "Member & menginap >= 3 malam"
		} else if statusMember {
			diskon = 0.10
			keteranganDiskon = "Khusus Member"
		} else if jumlahMalam >= 5 {
			diskon = 0.05
			keteranganDiskon = "Non-member menginap >= 5 malam"
		} else {
			diskon = 0
			keteranganDiskon = "Tidak memenuhi syarat diskon"
		}

		totalSebelumDiskon = float64(tarifPerMalam * jumlahMalam)
		nominalDiskon = totalSebelumDiskon * diskon
		totalBiaya = totalSebelumDiskon - nominalDiskon
		minggu = jumlahMalam / 7
		sisaHari = jumlahMalam % 7

		// Cetak Struk / Invoice Tamu
		fmt.Println("\n+-----------------------------------------------------+")
		fmt.Println("|                INVOICE RESERVASI HOTEL              |")
		fmt.Println("+-----------------------------------------------------+")
		fmt.Printf("  Nama Tamu     : %s\n", namaTamu)
		fmt.Printf("  Tipe Kamar    : %s (Rp%d/malam)\n", namaKamar, tarifPerMalam)
		fmt.Printf("  Check-In      : %02d-%02d-%d\n", tglIn, blnIn, thnIn)
		fmt.Printf("  Check-Out     : %02d-%02d-%d\n", tglOut, blnOut, thnOut)
		fmt.Printf("  Durasi Inap   : %d malam (%d minggu %d hari)\n", jumlahMalam, minggu, sisaHari)
		fmt.Println("-------------------------------------------------------")
		fmt.Println("  Rincian Biaya Per Malam:")
		for i = 1; i <= jumlahMalam; i++ {
			fmt.Printf("   - Malam ke-%-2d : Rp%d\n", i, tarifPerMalam)
		}
		fmt.Println("-------------------------------------------------------")
		fmt.Printf("  Subtotal      : Rp%.2f\n", totalSebelumDiskon)
		fmt.Printf("  Diskon (%.0f%%)  : -Rp%.2f\n", diskon*100, nominalDiskon)
		fmt.Printf("  Ket. Diskon   : %s\n", keteranganDiskon)
		fmt.Println("-------------------------------------------------------")
		fmt.Printf("  TOTAL BAYAR   : Rp%.2f\n", totalBiaya)
		fmt.Println("+-----------------------------------------------------+")

		totalPendapatan = totalPendapatan + totalBiaya
		jumlahTamu = jumlahTamu + 1

		fmt.Print("\nNama tamu (1 kata, atau 'selesai' untuk tutup kasir): ")
		fmt.Scan(&namaTamu)
	}

	// Rekap Akhir Kasir
	fmt.Println("\n=======================================================")
	fmt.Println("               LAPORAN REKAPITULASI KASIR              ")
	fmt.Println("=======================================================")
	fmt.Printf("  Petugas Jaga       : %s\n", namaPetugas)
	fmt.Printf("  Total Tamu         : %d orang\n", jumlahTamu)
	fmt.Printf("  Total Pendapatan   : Rp%.2f\n", totalPendapatan)

	if jumlahTamu > 0 {
		rataRata = totalPendapatan / float64(jumlahTamu)
		fmt.Printf("  Rata-rata Transaksi: Rp%.2f\n", rataRata)
	} else {
		fmt.Println("  Catatan            : Belum ada tamu yang reservasi")
	}
	fmt.Println("=======================================================")
}
