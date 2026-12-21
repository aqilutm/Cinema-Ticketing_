# Tentang Cinema Ticketing
Program pemesanan tiket bioskop sederhana berbasis CLI (Command Line Interface) yang dikembangkan menggunakan bahasa pemrograman Go (Golang). Program ini memungkinkan pengguna untuk memilih film, menentukan jumlah tiket dan kelas tempat duduk (Reguler/VIP), menghitung total pembayaran dan diskon , serta mencetak tiket dan menghitung uang kembalian.

# Anggota Kelompok
Muhammad Rafi - 110022600131

Muhammad Aqila Utama - 110022630012
# Penjelasan Singkat
Program ini merupakan aplikasi pemesanan tiket bioskop berbasis terminal. Program mula-mula meminta nama pemesan, lalu menampilkan menu utama secara berulang hingga pengguna memilih menu Keluar.

Pada menu Pesan Tiket, pengguna memilih film, jumlah tiket, dan kelas (Reguler atau VIP). Program memvalidasi masukan tersebut, kemudian menghitung total harga. Harga kelas VIP dikalikan 1,5, sedangkan pembelian minimal lima tiket memperoleh diskon 10%. Apabila pembayaran mencukupi, program mencetak tiket beserta nomor kursi dan menampilkan uang kembalian. Menu Daftar Film menampilkan sisa kursi setiap film, sedangkan menu Keluar mengakhiri program.

# Flowchart
<img width="1700" height="2775" alt="FlowchartTugasBesar" src="https://github.com/user-attachments/assets/5dd64b8c-1717-45c6-b6a7-d927f97c62ce" />

# Psuedocode
    PROGRAM CinemaTicketing
    
    KAMUS
    nama, inKelas, judul : string
    kelas                : character
    menu, film, jumlah   : integer
    harga, sisa, i       : integer
    sisa1, sisa2, sisa3  : integer
    bayar, total         : real
    perTiket             : real
   
    ALGORITMA
    sisa1 ← 10
    sisa2 ← 10
    sisa3 ← 10

    input(nama)

    repeat
        output("=== CINEMA TICKETING ===")
        output("1. Pesan Tiket")
        output("2. Daftar Film")
        output("3. Keluar")
        input(menu)

        if (menu = 1) then
            output("1. Project Hail Mary : 50000")
            output("2. The Odyssey : 45000")
            output("3. Backrooms : 40000")
            input(film)

            if (film = 1) then
                judul ← "Project Hail Mary"
                harga ← 50000
                sisa  ← sisa1
            else if (film = 2) then
                judul ← "The Odyssey"
                harga ← 45000
                sisa  ← sisa2
            else if (film = 3) then
                judul ← "Backrooms"
                harga ← 40000
                sisa  ← sisa3
            else
                output("Film tidak tersedia")
                (kembali ke menu utama)
            endif

            input(jumlah)
            input(inKelas)
            kelas ← karakter pertama dari inKelas

            if (jumlah < 1) or (jumlah > sisa) or
               not (kelas = 'R' or kelas = 'V') then
                output("Jumlah/kelas tidak valid")
                (kembali ke menu utama)
            else
                total ← harga * jumlah

                if (kelas = 'V') then
                    total ← total * 1.5
                endif

                if (jumlah >= 5) then
                    total ← total - (total * 0.1)
                endif

                perTiket ← total / jumlah
                output("Total: Rp", total, "(Rp", perTiket, "/tiket)")
                input(bayar)

                if (bayar < total) then
                    output("Uang tidak cukup")
                    (kembali ke menu utama)
                else
                    for i ← 0 to jumlah - 1 do
                        output("Tiket |", nama, "|", judul, "|", kelas, "| Kursi", 11 - sisa)
                        sisa ← sisa - 1
                    endfor
                    output("Kembalian: Rp", bayar - total)
                endif
            endif

        else if (menu = 2) then
            output("Sisa kursi -> Project Hail Mary:", sisa1,
                   "| The Odyssey:", sisa2, "| Backrooms:", sisa3)

        else if (menu = 3) then
            output("Terima kasih!")

        else
            output("Pilihan tidak valid")
        endif

    until (menu = 3)