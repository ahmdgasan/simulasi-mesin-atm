package main

import "fmt"

func main() {
	var input, lebih, jenis string
	var tanda rune
	var nominal int
	var rataRata float64
	var selesai bool

	saldo := 500000
	totalSetor := 0
	totalTarik := 0
	transaksi := 0
	salah := 0
	login := false
	berjalan := true

	fmt.Println("==============================")
	fmt.Println("       SELAMAT DATANG")
	fmt.Println("          MESIN ATM")
	fmt.Println("==============================")

	// Proses login, maksimal 3 kali percobaan
	for i := 1; i <= 3 && !login; i++ {
		fmt.Print("Masukkan PIN: ")
		input = ""
		lebih = ""
		fmt.Scanln(&input, &lebih, &lebih, &lebih, &lebih, &lebih)

		if input == "1234" && lebih == "" {
			login = true
			fmt.Println("Login berhasil!")
		} else {
			fmt.Println("PIN salah!")
			fmt.Println("Sisa percobaan:", 3-i)
		}
	}

	if login {
		for berjalan {
			fmt.Println("\n==============================")
			fmt.Println("          MENU ATM")
			fmt.Println("==============================")
			fmt.Println("1. Cek Saldo")
			fmt.Println("2. Setor Tunai")
			fmt.Println("3. Tarik Tunai")
			fmt.Println("4. Keluar")
			fmt.Print("Masukkan pilihan (1-4): ")
			input = ""
			lebih = ""
			fmt.Scanln(&input, &lebih, &lebih, &lebih, &lebih, &lebih)

			if lebih != "" {
				salah++
				fmt.Println("Pilihan tidak valid! Jangan pakai spasi.")

			} else if input == "1" {
				salah = 0
				fmt.Println("Saldo Anda: Rp", saldo)

			} else if input == "2" || input == "3" {
				salah = 0
				if input == "2" {
					jenis = "Setor"
					tanda = '+'
				} else {
					jenis = "Tarik"
					tanda = '-'
				}

				// Ulangi sampai nominal benar atau dibatalkan
				selesai = false
				for !selesai && salah < 5 {
					fmt.Println("\n---", jenis, "Tunai ---")
					fmt.Println("1. Rp 50000")
					fmt.Println("2. Rp 100000")
					fmt.Println("3. Rp 200000")
					fmt.Println("4. Rp 500000")
					fmt.Println("5. Rp 1000000")
					fmt.Println("0. Batal")
					fmt.Print("Pilih nominal (0-5): ")
					input = ""
					lebih = ""
					fmt.Scanln(&input, &lebih, &lebih, &lebih, &lebih, &lebih)

					nominal = 0
					if lebih == "" {
						if input == "1" {
							nominal = 50000
						} else if input == "2" {
							nominal = 100000
						} else if input == "3" {
							nominal = 200000
						} else if input == "4" {
							nominal = 500000
						} else if input == "5" {
							nominal = 1000000
						}
					}

					if nominal > 0 {
						salah = 0
						if jenis == "Tarik" && nominal > saldo {
							fmt.Println("Saldo tidak mencukupi! Saldo Anda: Rp", saldo)
						} else {
							fmt.Printf("Rp %d %c Rp %d\n", saldo, tanda, nominal)
							if jenis == "Setor" {
								saldo = saldo + nominal
								totalSetor = totalSetor + nominal
							} else {
								saldo = saldo - nominal
								totalTarik = totalTarik + nominal
							}
							transaksi++
							selesai = true
							fmt.Println(jenis, "tunai berhasil!")
							fmt.Println("Saldo sekarang: Rp", saldo)
						}
					} else if input == "0" && lebih == "" {
						selesai = true
						fmt.Println("Transaksi dibatalkan.")
					} else {
						salah++
						fmt.Println("Pilihan tidak valid! Ketik satu angka dari 0 sampai 5.")
					}
				}

			} else if input == "4" {
				berjalan = false

			} else {
				salah++
				fmt.Println("Pilihan tidak valid! Ketik satu angka dari 1 sampai 4.")
			}

			// Salah 5 kali berturut-turut: sesi diakhiri
			if salah >= 5 {
				berjalan = false
				fmt.Println("\nSalah input 5 kali berturut-turut. Sesi diakhiri.")
			}
		}

		// Struk
		fmt.Println("\n============ STRUK ===========")
		fmt.Println("Total transaksi:", transaksi)
		if transaksi > 0 {
			rataRata = float64(totalSetor+totalTarik) / float64(transaksi)
			fmt.Println("Total setor: Rp", totalSetor)
			fmt.Println("Total tarik: Rp", totalTarik)
			fmt.Printf("Rata-rata per transaksi: Rp %.2f\n", rataRata)
		}
		fmt.Println("Saldo akhir: Rp", saldo)
		fmt.Println("Terima kasih telah menggunakan ATM!")
	} else {
		fmt.Println("Akses diblokir!")
	}
}
