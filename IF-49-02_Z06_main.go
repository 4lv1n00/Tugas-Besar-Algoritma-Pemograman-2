package main

import "fmt"

const NMAX int = 100

type Jadwal struct {
	mk, dosen, ruangan            string
	tanggal, bulan, tahun, minggu int
	jamMulai, jamSelesai          float64
}

type daftarJadwal [NMAX]Jadwal

func MenentukanHari(bulan, tahun int) int {
	// Mengembalikan jumlah hari dalam bulan tertentu pada tahun tertentu, dengan memperhitungkan tahun kabisat untuk bulan Februari //.

	var hari int
	if bulan == 1 || bulan == 3 || bulan == 5 || bulan == 7 || bulan == 8 || bulan == 10 || bulan == 12 {
		hari = 31
	} else if bulan == 4 || bulan == 6 || bulan == 9 || bulan == 11 {
		hari = 30
	} else if bulan == 2 {
		if (tahun%4 == 0 && tahun%100 != 0) || (tahun%400 == 0) {
			hari = 29
		} else {
			hari = 28
		}
	}
	return hari
}

func Bentrok(T daftarJadwal, n int, U Jadwal) bool {
	// Mengembalikan true jika jadwal yang diinput oleh user bentrok dengan data yang sudah ada, berdasarkan ruangan, tanggal, bulan, tahun dan jam //.

	var i int
	for i = 0; i < n; i++ {
		if T[i].ruangan == U.ruangan && T[i].tanggal == U.tanggal && T[i].bulan == U.bulan && T[i].tahun == U.tahun && U.jamMulai < T[i].jamSelesai && U.jamSelesai > T[i].jamMulai {
			return true
		}
	}
	return false
}

func tambahData(T *daftarJadwal, n *int) {
	//I.S. T dan n terdefinisi, dengan n menyatakan jumlah data yang sudah ada dalam daftar jadwal T.
	//F.S. Menambahkan data jadwal baru ke dalam daftar jadwal T, dengan validasi inputan jam, tanggal, bulan dan pengecekan bentrok jadwal. Jika data valid dan tidak bentrok, maka data akan ditambahkan ke dalam daftar jadwal T dan n akan bertambah 1. Jika data tidak valid atau bentrok, maka data tidak akan ditambahkan dan n tetap sama.//

	var menitMulai, menitSelesai int
	if *n >= NMAX {
		fmt.Println("Kapasitas penuh!")
	}
	fmt.Print("Nama Mata Kuliah : ")
	fmt.Scan(&T[*n].mk)
	fmt.Print("Nama Dosen : ")
	fmt.Scan(&T[*n].dosen)
	fmt.Print("Lokasi Ruangan : ")
	fmt.Scan(&T[*n].ruangan)
	fmt.Print("Tanggal : ")
	fmt.Scan(&T[*n].tanggal)
	fmt.Print("Bulan : ")
	fmt.Scan(&T[*n].bulan)
	fmt.Print("Tahun : ")
	fmt.Scan(&T[*n].tahun)
	fmt.Print("Minggu ke- : ")
	fmt.Scan(&T[*n].minggu)
	fmt.Print("Jam Mulai (contoh: 00.00) : ")
	fmt.Scan(&T[*n].jamMulai)
	fmt.Print("Jam Selesai (contoh: 23.59) : ")
	fmt.Scan(&T[*n].jamSelesai)

	menitMulai = int(T[*n].jamMulai*100) % 100
	menitSelesai = int(T[*n].jamSelesai*100) % 100

	if (T[*n].jamSelesai <= T[*n].jamMulai) || (T[*n].jamMulai < 0.00 || T[*n].jamMulai > 23.59) || (T[*n].jamSelesai < 0.00 || T[*n].jamSelesai > 23.59) || (menitMulai >= 60) || (menitSelesai >= 60) {
		fmt.Println("Tolong masukan jam dengan benar, perhatikan juga inputan jam selesai tidak boleh kurang dari dan sama dengan jam mulai!!!")
	} else if T[*n].bulan < 1 || T[*n].bulan > 12 {
		fmt.Println("Tolong masukan data dengan benar, bulan tidak valid!!!")
	} else if T[*n].tanggal < 1 || T[*n].tanggal > MenentukanHari(T[*n].bulan, T[*n].tahun) {
		fmt.Println("Tolong masukan data dengan benar, tanggal tidak valid!!!")
	} else if Bentrok(*T, *n, T[*n]) {
		fmt.Println("ADUHHHH!, SAYANG SEKALI KELAS KAMU BENTROK NIHH DENGAN KELAS YANG SUDAH ADA, YOKK JANGAN BERKECIL HATI, COBA ATUR ULANG JADWAL KAMU YA!!!")
	} else {
		fmt.Println("HORE (: KELAS KAMU BERHASIL KITA DAFTARKAN")
		*n++
	}
}

func menghapus(T *daftarJadwal, n *int) {
	//I.S. T dan n terdefinisi sebagai daftar jadwal dan jumlah data yang ada.
	//F.S. Menghapus data jadwal dari daftar jadwal T berdasarkan indeks yang ditentukan.
	var indeks, acuan, i int
	var jadwalKosong Jadwal

	if *n == 0 {
		fmt.Println("\nYAHHH Data masih kosong ): tidak ada yang bisa dihapus!")
	} else {
		TampilkanData(*T, *n)

		fmt.Print("\nMasukkan No jadwal yang ingin dihapus: ")
		fmt.Scan(&indeks)

		acuan = indeks - 1

		if acuan >= 0 && acuan < *n {
			for i = acuan; i < *n-1; i++ {
				T[i] = T[i+1]
			}

			*n--

			T[*n] = jadwalKosong

			fmt.Printf("\nSIPP! Data pada No-%d berhasil dihapus dari daftar jadwal!\n", indeks)
		} else {
			fmt.Println("\nGagal menghapus nih, nomor tidak ditemukan/tidak valid ):")
		}
	}
}

func ubahData(T *daftarJadwal, n int) {
	var indeks, acuan, i, menitMulai, menitSelesai int
	var dataBaru Jadwal
	var isBentrok bool

	TampilkanData(*T, n)

	fmt.Print("\nMasukkan nomor jadwal yang ingin diubah: ")
	fmt.Scan(&indeks)

	acuan = indeks - 1
	if acuan >= 0 && acuan < n {
		fmt.Println("\n=== MASUKKAN DATA BARU ===")
		fmt.Print("Nama Mata Kuliah Baru : ")
		fmt.Scan(&dataBaru.mk)
		fmt.Print("Nama Dosen Baru : ")
		fmt.Scan(&dataBaru.dosen)
		fmt.Print("Lokasi Ruangan Baru : ")
		fmt.Scan(&dataBaru.ruangan)
		fmt.Print("Tanggal Baru : ")
		fmt.Scan(&dataBaru.tanggal)
		fmt.Print("Bulan Baru : ")
		fmt.Scan(&dataBaru.bulan)
		fmt.Print("Tahun Baru : ")
		fmt.Scan(&dataBaru.tahun)
		fmt.Print("Minggu ke- Baru : ")
		fmt.Scan(&dataBaru.minggu)
		fmt.Print("Jam Mulai Baru (contoh: 00.00) : ")
		fmt.Scan(&dataBaru.jamMulai)
		fmt.Print("Jam Selesai Baru (contoh: 23.59) : ")
		fmt.Scan(&dataBaru.jamSelesai)

		menitMulai = int(dataBaru.jamMulai*100) % 100
		menitSelesai = int(dataBaru.jamSelesai*100) % 100

		isBentrok = false
		for i = 0; i < n; i++ {
			if i != acuan {
				if T[i].ruangan == dataBaru.ruangan && T[i].tanggal == dataBaru.tanggal && T[i].bulan == dataBaru.bulan && T[i].tahun == dataBaru.tahun && dataBaru.jamMulai < T[i].jamSelesai && dataBaru.jamSelesai > T[i].jamMulai {
					isBentrok = true
				}
			}
		}

		if (dataBaru.jamSelesai <= dataBaru.jamMulai) || (dataBaru.jamMulai < 0.00 || dataBaru.jamMulai > 23.59) || (dataBaru.jamSelesai < 0.00 || dataBaru.jamSelesai > 23.59) || (menitMulai >= 60) || (menitSelesai >= 60) {
			fmt.Println("\nTolong masukan jam dengan benar, perhatikan juga inputan jam selesai tidak boleh kurang dari dan sama dengan jam mulai!!!")
		} else if dataBaru.bulan < 1 || dataBaru.bulan > 12 {
			fmt.Println("\nTolong masukan data dengan benar, bulan tidak valid!!!")
		} else if dataBaru.tanggal < 1 || dataBaru.tanggal > MenentukanHari(dataBaru.bulan, dataBaru.tahun) {
			fmt.Println("\nTolong masukan data dengan benar, tanggal tidak valid!!!")
		} else if isBentrok {
			fmt.Println("\nADUHHHH!, SAYANG SEKALI KELAS KAMU BENTROK NICHH DENGAN KELAS YANG SUDAH ADA, YOKK JANGAN BERKECIL HATI, COBA ATUR ULANG JADWAL KAMU YA!!!")
		} else {
			T[acuan] = dataBaru
			fmt.Println("\nMANTAP! Data sukses diperbarui.")
		}
	} else {
		fmt.Println("\nGagal mengubah: Nomor jadwal tidak ditemukan/tidak valid!")
	}
}

func TampilkanData(T daftarJadwal, n int) {
	//I.S. T dan n terdefinisi, dengan n menyatakan jumlah data yang sudah ada dalam daftar jadwal T.
	//F.S. Menampilkan seluruh data jadwal yang ada dalam daftar jadwal T, dengan format tabel yang rapi dan mudah dibaca.
	// 		Jika n = 0, maka akan menampilkan pesan bahwa data masih kosong.//

	var i int
	fmt.Println("=========================================================================================")
	fmt.Println("|                                 [ DAFTAR JADWAL KELAS ]                               |")
	fmt.Println("=========================================================================================")
	fmt.Printf("%-2s | %-15s | %-15s | %-10s | %-18s | %-13s\n", "NO", "MATA KULIAH", "DOSEN", "RUANGAN", "TANGGAL (MINGGU)", "WAKTU (JAM)")
	fmt.Println("-----------------------------------------------------------------------------------------")

	for i = 0; i < n; i++ {
		fmt.Printf("%-2d | %-15s | %-15s | %-10s | %02d-%02d-%04d (Mg-%-2d) | %05.2f - %05.2f\n",
			i+1, T[i].mk, T[i].dosen, T[i].ruangan, T[i].tanggal, T[i].bulan, T[i].tahun, T[i].minggu, T[i].jamMulai, T[i].jamSelesai)
	}
	fmt.Println("-----------------------------------------------------------------------------------------")
}

func TampilkanDataSpesifik(T daftarJadwal, n int, x string) {
	//I.S. T dan n terdefinisi, dengan n menyatakan jumlah data yang sudah ada dalam daftar jadwal T.
	//F.S. Menampilkan data jadwal yang ditemukan berdasarkan nama mata kuliah x, dengan format tabel yang rapi dan mudah dibaca.
	// 		Jika tidak ada data yang ditemukan, maka akan menampilkan pesan bahwa data tidak ditemukan.//

	var i int
	var nomor int
	nomor = 1
	fmt.Println("=========================================================================================")
	fmt.Println("|                            HASIL PENCARIAN JADWAL KELAS                               |")
	fmt.Println("=========================================================================================")
	fmt.Printf("%-2s | %-15s | %-15s | %-10s | %-19s | %-13s\n", "NO", "MATA KULIAH", "DOSEN", "RUANGAN", "TANGGAL (MINGGU)", "WAKTU (JAM)")
	fmt.Println("-----------------------------------------------------------------------------------------")

	for i = 0; i < n; i++ {
		if T[i].mk == x {
			fmt.Printf("%-2d | %-15s | %-15s | %-10s | %02d-%02d-%04d (Mg-%-2d)  | %05.2f - %05.2f\n",
				nomor, T[i].mk, T[i].dosen, T[i].ruangan, T[i].tanggal, T[i].bulan, T[i].tahun, T[i].minggu, T[i].jamMulai, T[i].jamSelesai)
			nomor++
		}
	}
	fmt.Println("-----------------------------------------------------------------------------------------")
}

func TampilkanDataSpesifikDosen(T daftarJadwal, n int, x string) {
	//I.S. T dan n terdefinisi, dengan n menyatakan jumlah data yang sudah ada dalam daftar jadwal T.
	//F.S. Menampilkan data jadwal yang ditemukan berdasarkan nama dosen x, dengan format tabel yang rapi dan mudah dibaca.
	// 		Jika tidak ada data yang ditemukan, maka akan menampilkan pesan bahwa data tidak ditemukan.//

	var i int
	var nomor int
	nomor = 1
	fmt.Println("=========================================================================================")
	fmt.Println("|                               HASIL PENCARIAN DOSEN                                   |")
	fmt.Println("=========================================================================================")
	fmt.Printf("%-2s | %-15s | %-15s | %-10s | %-19s | %-13s\n", "NO", "MATA KULIAH", "DOSEN", "RUANGAN", "TANGGAL (MINGGU)", "WAKTU (JAM)")
	fmt.Println("-----------------------------------------------------------------------------------------")

	for i = 0; i < n; i++ {
		if T[i].dosen == x {
			fmt.Printf("%-2d | %-15s | %-15s | %-10s | %02d-%02d-%04d (Mg-%-2d)  | %05.2f - %05.2f\n",
				nomor, T[i].mk, T[i].dosen, T[i].ruangan, T[i].tanggal, T[i].bulan, T[i].tahun, T[i].minggu, T[i].jamMulai, T[i].jamSelesai)
			nomor++
		}
	}
	fmt.Println("-----------------------------------------------------------------------------------------")
}

func sortingKhususDosen(T *daftarJadwal, n int) {
	//I.S. T dan n terdefinisi, dengan n menyatakan jumlah data yang sudah ada dalam daftar jadwal T.
	//F.S. Mengurutkan data jadwal dalam daftar jadwal T berdasarkan nama dosen secara ascending menggunakan algoritma selection sort.
	// 		Setelah fungsi ini dijalankan, data dalam daftar jadwal T akan terurut berdasarkan nama dosen dari A ke Z.//

	var i, j, idxMin int
	var temp Jadwal

	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if T[j].dosen < T[idxMin].dosen {
				idxMin = j
			}
		}
		if idxMin != i {
			temp = T[i]
			T[i] = T[idxMin]
			T[idxMin] = temp
		}
	}
}

func binarySearchBerdasarkanDosen(T daftarJadwal, n int, x string) int {
	// mengembalikan indeks dari data jadwal yang ditemukan berdasarkan nama dosen x menggunakan algoritma binary search.
	var low, high, mid, found int

	sortingKhususDosen(&T, n)

	low = 0
	high = n - 1
	found = -1
	for low <= high && found == -1 {
		mid = (low + high) / 2
		if T[mid].dosen == x {
			found = mid
		} else if T[mid].dosen < x {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return found
}

func sequentialSearchBerdasarkanDosen(T daftarJadwal, n int, x string) int {
	// mengembalikan indeks dari data jadwal yang ditemukan berdasarkan nama dosen x menggunakan algoritma sequential search.
	var i, found int
	found = -1
	for i = 0; i < n; i++ {
		if T[i].dosen == x {
			found = 1
		}
	}
	return found
}

func sortingKhususMatkul(T *daftarJadwal, n int) {
	//I.S. 	T dan n terdefinisi, dengan n menyatakan jumlah data yang sudah ada dalam daftar jadwal T.
	//F.S. 	Mengurutkan data jadwal dalam daftar jadwal T berdasarkan nama mata kuliah secara ascending menggunakan algoritma selection sort.
	// 		Setelah fungsi ini dijalankan, data dalam daftar jadwal T akan terurut berdasarkan nama mata kuliah dari A ke Z.//

	var i, j, idxMin int
	var temp Jadwal

	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if T[j].mk < T[idxMin].mk {
				idxMin = j
			}
		}

		if idxMin != i {
			temp = T[i]
			T[i] = T[idxMin]
			T[idxMin] = temp
		}
	}
}

func binarySearchBerdasarkanMatkul(T daftarJadwal, n int, x string) int {
	// mengembalikan indeks dari data jadwal yang ditemukan berdasarkan nama mata kuliah x menggunakan algoritma binary search.//
	var low, high, mid, found int

	sortingKhususMatkul(&T, n)

	low = 0
	high = n - 1
	found = -1
	for low <= high && found == -1 {
		mid = (low + high) / 2
		if T[mid].mk == x {
			found = mid
		} else if T[mid].mk < x {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return found
}

func sequentialSearchBerdasarkanMatkul(T daftarJadwal, n int, x string) int {
	// mengembalikan indeks dari data jadwal yang ditemukan berdasarkan nama mata kuliah x menggunakan algoritma sequential search.//
	var i, found int
	found = -1
	for i = 0; i < n; i++ {
		if T[i].mk == x {
			found = 1
		}
	}
	return found
}

func selectionSortBerdasarkanJamMulai(T *daftarJadwal, n int) {
	//I.S. 	T dan n terdefinisi, dengan n menyatakan jumlah data yang sudah ada dalam daftar jadwal T.
	//F.S. 	Mengurutkan data jadwal dalam daftar jadwal T berdasarkan jam mulai secara ascending
	// 		menggunakan algoritma selection sort. Setelah fungsi ini dijalankan, data dalam daftar
	// 		jadwal T akan terurut berdasarkan jam mulai dari yang paling awal ke yang paling akhir.//

	var pass, k, acuan int
	var temp Jadwal

	for pass = 0; pass < n-1; pass++ {
		acuan = pass

		for k = pass + 1; k < n; k++ {
			if T[k].jamMulai < T[acuan].jamMulai {
				acuan = k
			}
		}

		if acuan != pass {
			temp = T[pass]
			T[pass] = T[acuan]
			T[acuan] = temp
		}
	}
}

func insertionSortBerdasarkanJamMulai(T *daftarJadwal, n int) {
	//I.S. T dan n terdefinisi, dengan n menyatakan jumlah data yang sudah ada dalam daftar jadwal T.
	//F.S. 	Mengurutkan data jadwal dalam daftar jadwal T berdasarkan jam mulai secara ascending menggunakan
	// 		algoritma insertion sort. Setelah fungsi ini dijalankan, data dalam daftar jadwal T akan terurut
	// 		berdasarkan jam mulai dari yang paling awal ke yang paling akhir.//

	var pass, k int
	var temp Jadwal
	for pass = 1; pass < n; pass++ {
		k = pass
		temp = T[k]
		for k > 0 && T[k-1].jamMulai > temp.jamMulai {
			T[k] = T[k-1]
			k--
		}
		T[k] = temp
	}
}

func HitungTotalJamPerMinggu(T daftarJadwal, n int) {
	//I.S. 	T dan n terdefinisi, dengan n menyatakan jumlah data yang sudah ada dalam daftar jadwal T.
	//F.S. 	Menghitung total jam kuliah per minggu berdasarkan data jadwal yang ada dalam daftar jadwal T.
	// 		Pengguna akan diminta untuk memasukkan minggu keberapa yang ingin dihitung, kemudian program akan menampilkan
	// 		total jam kuliah pada minggu tersebut, rata-rata jam per kelas, dan kategori kepadatan jadwal berdasarkan total jam.
	// 		Jika tidak ada kelas pada minggu tersebut, maka akan menampilkan pesan bahwa tidak ada jadwal kelas pada minggu tersebut.//

	var i, targetMinggu, jumlahKelas int
	var totalMenitMingguan, jamM, menitM, jamS, menitS, totalMenitMulai, totalMenitSelesai, selisihMenit int
	var rataRataMenit, totalJamFix, totalMenitFix int
	var kategori string

	if n == 0 {
		fmt.Println("Data masih kosong, belum ada statistik yang bisa ditampilkan!")
	}

	fmt.Print("\nMasukkan Minggu ke-berapa yang ingin dihitung: ")
	fmt.Scan(&targetMinggu)

	fmt.Println("===================================================================================================")
	fmt.Printf("                              STATISTIK JADWAL (MINGGU KE-%-2d)                          ", targetMinggu)
	fmt.Println("\n===================================================================================================")
	for i = 0; i < n; i++ {
		if T[i].minggu == targetMinggu {
			jamM = int(T[i].jamMulai)
			menitM = int((T[i].jamMulai*100)+0.5) % 100
			totalMenitMulai = (jamM * 60) + menitM

			jamS = int(T[i].jamSelesai)
			menitS = int((T[i].jamSelesai*100)+0.5) % 100
			totalMenitSelesai = (jamS * 60) + menitS

			selisihMenit = totalMenitSelesai - totalMenitMulai
			totalMenitMingguan = totalMenitMingguan + selisihMenit
			jumlahKelas++

			if jumlahKelas == 1 {
				fmt.Printf("%-2s | %-15s | %-15s | %-10s | %-10s | %-14s | %-15s\n", "No", "Mata Kuliah", "Dosen", "Ruangan", "Tanggal", "Jam", "Durasi")
				fmt.Println("---------------------------------------------------------------------------------------------------")
			}

			fmt.Printf("%2d | %-15s | %-15s | %-10s | %02d-%02d-%04d | %05.2f - %05.2f  | %2d Jam %02d Menit\n",
				jumlahKelas, T[i].mk, T[i].dosen, T[i].ruangan, T[i].tanggal, T[i].bulan, T[i].tahun, T[i].jamMulai, T[i].jamSelesai, selisihMenit/60, selisihMenit%60)
		}
	}

	if jumlahKelas > 0 {
		fmt.Println("---------------------------------------------------------------------------------------------------")

		totalJamFix = totalMenitMingguan / 60
		totalMenitFix = totalMenitMingguan % 60
		rataRataMenit = totalMenitMingguan / jumlahKelas

		if totalJamFix >= 8 {
			kategori = "Waspada Padat!!! harus tetap semangat yaa (:"
		} else if totalJamFix >= 6 {
			kategori = "Normal, aman"
		} else {
			kategori = "Relatif Santai"
		}
		fmt.Println("-----------------------------------------------------------------------------------------")
		fmt.Printf(" >> Total Kelas     : %-3d Kelas %54s \n", jumlahKelas, "")
		fmt.Printf(" >> Durasi Belajar  : %-3d Jam %-2d Menit %45s  \n", totalJamFix, totalMenitFix, "")
		fmt.Printf(" >> Rata-rata/Kelas : %-3d Jam %-2d Menit %45s  \n", rataRataMenit/60, rataRataMenit%60, "")
		fmt.Printf(" >> Status          : %-65s \n", kategori)
		fmt.Println("-----------------------------------------------------------------------------------------")
	} else {
		fmt.Println("-----------------------------------------------------------------------------------------")
		fmt.Printf("| > Tidak ada jadwal kelas pada minggu ke-%-2d. Waktunya istirahat!                      |", targetMinggu)
		fmt.Println("-----------------------------------------------------------------------------------------")
	}
}

func HitungSisaMataKuliahHariIni(T daftarJadwal, n int) {
	// I.S. T terdefinisi, n menyatakan jumlah data yang ada di dalam T.
	// F.S. Menampilkan daftar mata kuliah yang jadwalnya masih berlangsung atau belum dimulai
	//      pada hari yang diinputkan pengguna. Jika tidak ada jadwal, menampilkan pesan
	//	  	bahwa semua kelas hari ini sudah selesai atau kosong.//

	var i int
	if n == 0 {
		fmt.Println("Data masih kosong, belum ada jadwal yang bisa dicek!")
	}

	var tgl, bln, thn int
	var jamSekarang float64
	var sisaHariIni int

	fmt.Println(".======================================================.")
	fmt.Println("|              CEK JADWAL KELAS HARI INI               |")
	fmt.Println("'======================================================'")

	fmt.Print("\n  > Tanggal (Hari ini)         : ")
	fmt.Scan(&tgl)
	fmt.Print("  > Bulan (Hari ini)             : ")
	fmt.Scan(&bln)
	fmt.Print("  > Tahun (Hari ini)             : ")
	fmt.Scan(&thn)
	fmt.Print("  > Jam Sekarang (contoh: 12.00) : ")
	fmt.Scan(&jamSekarang)

	for i = 0; i < n; i++ {
		if T[i].tanggal == tgl && T[i].bulan == bln && T[i].tahun == thn {
			if T[i].jamSelesai > jamSekarang {
				sisaHariIni++

				var status string
				if jamSekarang >= T[i].jamMulai {
					status = ">> SEDANG BERLANGSUNG <<"
				} else {
					status = "-- BELUM MULAI --"
				}

				fmt.Printf("   +--------------------------------------------------+\n")
				fmt.Printf("   | KELAS KE-%-39d |\n", sisaHariIni)
				fmt.Printf("   +--------------------------------------------------+\n")
				fmt.Printf("   | Status      : %-34s |\n", status)
				fmt.Printf("   | Mata Kuliah : %-34s |\n", T[i].mk)
				fmt.Printf("   | Jam         : %05.2f - %05.2f                      |\n", T[i].jamMulai, T[i].jamSelesai)
				fmt.Printf("   | Dosen       : %-34s |\n", T[i].dosen)
				fmt.Printf("   | Ruangan     : %-34s |\n", T[i].ruangan)
				fmt.Printf("   +--------------------------------------------------+\n")
			}
		}
	}

	fmt.Println("  .------------------------------------------------------.")
	if sisaHariIni > 0 {
		fmt.Printf("  | Ada %d kelas lagi yang menanti hari ini!             ", sisaHariIni)
		fmt.Println("\n  '------------------------------------------------------'")

		fmt.Println("             ( >_< )")
		fmt.Println("             /|   |\\")
		fmt.Println("            / |___| \\")
		fmt.Println("               | |")
		fmt.Println("              _|_|_")
		fmt.Println("\n        [ GAS TERUS KULIAHNYA!! ]")
		fmt.Println("  ========================================================")
	} else {
		fmt.Printf("  | %-52s |\n", "MANTAP! Semua kelas hari ini sudah selesai/kosong.")
		fmt.Printf("  | %-52s |\n", "Selamat beristirahat!")
		fmt.Println("  '------------------------------------------------------'")
	}
}

func main() {
	var T daftarJadwal
	var n int
	var pilihan, x, opsiKategori, opsiMetode string
	var indeksHasil int
	var stop bool

	stop = false

	for !stop {
		fmt.Println(`=============================================================================`)
		fmt.Println(`|                                                                           |`)
		fmt.Println(`|               _   _    ____ __        __ _    _     _  __ _   _           |`)
		fmt.Println(`|              | | / \  |  _ \\ \      / // \  | |   | |/ /| | | |          |`)
		fmt.Println(`|           _  | |/ _ \ | | | |\ \ /\ / // _ \ | |   | ' / | | | |          |`)
		fmt.Println(`|          | |_| / ___ \| |_| | \ V  V // ___ \| |___| . \ | |_| |          |`)
		fmt.Println(`|           \___/_/   \_\____/   \_/\_//_/   \_|_____|_|\_\ \___/           |`)
		fmt.Println(`|                                                                           |`)
		fmt.Println(`|                    [ SISTEM MANAJEMEN JADWAL KULIAH ]                     |`)
		fmt.Println(`+===========================================================================+`)
		fmt.Println(`|                                                                           |`)
		fmt.Println(`|                        [ 1 ] Tambah Jadwal Kelas                          |`)
		fmt.Println(`|                        [ 2 ] Ubah Jadwal Kuliah                           |`)
		fmt.Println(`|                        [ 3 ] Tampilkan Seluruh Jadwal                     |`)
		fmt.Println(`|                        [ 4 ] Cari Data Jadwal                             |`)
		fmt.Println(`|                        [ 5 ] Hapus Jadwal                                 |`)
		fmt.Println(`|                        [ 6 ] Urutkan Jadwal (Sorting)                     |`)
		fmt.Println(`|                        [ 7 ] Statistik Jam Per Minggu                     |`)
		fmt.Println(`|                        [ 8 ] Cek Sisa Jadwal Hari Ini                     |`)
		fmt.Println(`|                        [ 9 ] Keluar Sistem (Exit)                         |`)
		fmt.Println(`|                                                                           |`)
		fmt.Println(`============================================================================`)
		fmt.Print("  Pilih Menu : ")
		fmt.Scan(&pilihan)

		if pilihan == "1" {
			fmt.Println()
			tambahData(&T, &n)
		} else if pilihan == "2" {
			if n == 0 {
				fmt.Println("\nJadwal masih kosong, tidak ada yang bisa diubah!")
			} else {
				ubahData(&T, n)
			}
		} else if pilihan == "3" {
			if n == 0 {
				fmt.Println("\nData masih kosong, silakan tambah jadwal dulu!")
			} else {
				TampilkanData(T, n)
			}
		} else if pilihan == "4" {
			if n == 0 {
				fmt.Println("\nData masih kosong, tidak ada yang bisa dicari!")
			} else {
				fmt.Println("===========================================")
				fmt.Println("|           KATEGORI PENCARIAN            |")
				fmt.Println("===========================================")
				fmt.Println("|  [ 1 ] Berdasarkan Nama Mata Kuliah     |")
				fmt.Println("|  [ 2 ] Berdasarkan Nama Dosen           |")
				fmt.Println("===========================================")
				fmt.Print("Pilih Kategori : ")
				fmt.Scan(&opsiKategori)
				if opsiKategori != "1" && opsiKategori != "2" {
					fmt.Println("\nPilihan kategori tidak valid! Kembali ke menu utama!")
				} else {
					fmt.Println("===========================================")
					fmt.Println("|            METODE PENCARIAN             |")
					fmt.Println("===========================================")
					fmt.Println("|  [ 1 ] Mencari Dengan Data Terurut      |")
					fmt.Println("|  [ 2 ] Mencari Dengan Data Acak         |")
					fmt.Println("===========================================")
					fmt.Print("Pilih Metode : ")
					fmt.Scan(&opsiMetode)
					if opsiMetode != "1" && opsiMetode != "2" {
						fmt.Println("\nMetode tidak valid! Kembali ke menu utama...")
					} else {
						if opsiKategori == "1" {
							fmt.Print("\nMasukkan nama mata kuliah : ")
							fmt.Scan(&x)

							if opsiMetode == "1" {
								indeksHasil = binarySearchBerdasarkanMatkul(T, n, x)
							} else if opsiMetode == "2" {
								indeksHasil = sequentialSearchBerdasarkanMatkul(T, n, x)
							}
							if indeksHasil != -1 {
								TampilkanDataSpesifik(T, n, x)
								fmt.Printf("Mata kuliah '%s' berhasil ditemukan!\n", x)
							} else {
								fmt.Printf("\nMata kuliah '%s' tidak ditemukan!\n", x)
								fmt.Println("Kembali ke menu utama...")
							}

						} else if opsiKategori == "2" {
							fmt.Print("\nMasukkan nama dosen : ")
							fmt.Scan(&x)
							if opsiMetode == "1" {
								indeksHasil = binarySearchBerdasarkanDosen(T, n, x)
							} else if opsiMetode == "2" {
								indeksHasil = sequentialSearchBerdasarkanDosen(T, n, x)
							}
							if indeksHasil != -1 {
								TampilkanDataSpesifikDosen(T, n, x)
								fmt.Printf("\nJadwal dengan dosen '%s' berhasil ditemukan!\n", x)
							} else {
								fmt.Printf("\nJadwal dengan dosen '%s' tidak ditemukan!\n", x)
								fmt.Println("Kembali ke menu utama!")
							}
						}
					}
				}
			}
		} else if pilihan == "5" {
			fmt.Println()
			menghapus(&T, &n)
		} else if pilihan == "6" {
			if n == 0 {
				fmt.Println("\nData masih kosong, tidak ada data yang bisa diurutkan!")
			} else {
				fmt.Println("===========================================")
				fmt.Println("|            METODE PENGURUTAN            |")
				fmt.Println("===========================================")
				fmt.Println("|  [ 1 ] Selection Sort                   |")
				fmt.Println("|  [ 2 ] Insertion Sort                   |")
				fmt.Println("===========================================")
				fmt.Println("Pilih Metode : ")
				fmt.Scan(&opsiMetode)

				if opsiMetode == "1" {
					selectionSortBerdasarkanJamMulai(&T, n)
					fmt.Println("\nKELAS BERHASIL DIURUTKAN (Selection Sort)")
					TampilkanData(T, n)
				} else if opsiMetode == "2" {
					insertionSortBerdasarkanJamMulai(&T, n)
					fmt.Println("\nKELAS BERHASIL DIURUTKAN (Insertion Sort)")
					TampilkanData(T, n)
				} else {
					fmt.Println("Pilihan metode tidak valid! Kembali ke menu utama.")
				}
			}
		} else if pilihan == "7" {
			HitungTotalJamPerMinggu(T, n)
		} else if pilihan == "8" {
			HitungSisaMataKuliahHariIni(T, n)
		} else if pilihan == "9" {
			fmt.Println("===========================================================================")
			fmt.Println("|                       SYSTEM SHUTDOWN INITIATED...                      |")
			fmt.Println("|                       Sampai jumpa kembali! ( >_< )                     |")
			fmt.Println("===========================================================================)")
			stop = true
		} else {
			fmt.Println("Masukan tidak valid! Silakan ketik angka (1-9).")
		}
	}
}
