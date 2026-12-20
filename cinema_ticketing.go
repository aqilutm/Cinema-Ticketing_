package main

import "fmt"

func main() {
	var nama, inKelas, judul string         // string
	var menu, film, jumlah, harga, sisa int // integer
	var bayar float64                       // float
	sisa1, sisa2, sisa3 := 10, 10, 10
	fmt.Print("Nama pemesan: ")
	fmt.Scan(&nama)
	for {
		fmt.Println("\n=== CINEMA TICKETING ===\n1. Pesan Tiket\n2. Daftar Film\n3. Keluar")
		fmt.Print("Pilih: ")
		fmt.Scan(&menu)
		if menu == 1 {
			fmt.Print("1. Project Hail Mary : 50000 | 2. The Odyssey : 45000 | 3. Backrooms : 40000\nPilih film: ")
			fmt.Scan(&film)
			if film == 1 {
				judul, harga, sisa = "Project Hail Mary", 50000, sisa1
			} else if film == 2 {
				judul, harga, sisa = "The Odyssey", 45000, sisa2
			} else if film == 3 {
				judul, harga, sisa = "Backrooms", 40000, sisa3
			} else {
				fmt.Println("Film tidak tersedia")
				continue
			}
			fmt.Print("Jumlah tiket: ")
			fmt.Scan(&jumlah)
			fmt.Print("Kelas (R=Reguler, V=VIP): ")
			fmt.Scan(&inKelas)
			inKelas += "X"            // supaya inKelas[0] selalu ada
			kelas := rune(inKelas[0]) // char (rune)
			if jumlah < 1 || jumlah > sisa || !(kelas == 'R' || kelas == 'V') {
				fmt.Println("Jumlah/kelas tidak valid")
				continue
			}
			total := float64(harga * jumlah)
			if kelas == 'V' {
				total *= 1.5 // VIP lebih mahal
			}
			if jumlah >= 5 {
				total -= total * 0.1 // diskon 10%
			}
			perTiket := total
			perTiket /= float64(jumlah)
			fmt.Printf("Total: Rp %.0f (Rp %.0f/tiket)\nBayar: Rp ", total, perTiket)
			fmt.Scan(&bayar)
			if bayar < total {
				fmt.Println("Uang tidak cukup")
				continue
			}
			for i := 0; i < jumlah; i++ {
				fmt.Printf("Tiket | %s | %s | %c | Kursi %d\n", nama, judul, kelas, 11-sisa)
				sisa--
			}
			fmt.Printf("Kembalian: Rp %.0f\n", bayar-total)
		} else if menu == 2 {
			fmt.Println("Sisa kursi -> Project Hail Mary:", sisa1, "| The Odyssey:", sisa2, "| Backrooms:", sisa3)
		} else if menu == 3 {
			fmt.Println("Terima kasih!")
			return
		}
	}
}
