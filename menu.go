// File menu mengatur tampilan menu dan alur navigasi pengguna.
package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ShowMainMenu menampilkan menu utama dan mengarahkan pilihan pengguna.
func ShowMainMenu() {
	for {
		ClearScreen()
		printMainMenu()

		fmt.Print("Pilihan Anda: ")
		choice := ReadLine()

		switch choice {
		case "1":
			showStudentMenu()
		case "2":
			showPaymentMenu()
		case "3":
			showSearchMenu()
		case "4":
			showSortMenu()
		case "5":
			ShowStatistics()
			PressEnterToContinue()
		case "6":
			showSettingsMenu()
		case "0":
			ClearScreen()
			fmt.Println()
			fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
			fmt.Println("+++      Terima kasih telah menggunakan SIKAS!     +++")
			fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
			fmt.Println()
			return
		default:
			DisplayError("Pilihan tidak valid! Masukkan angka 0-6.")
			PressEnterToContinue()
		}
	}
}

// printMainMenu mencetak daftar pilihan pada menu utama.
func printMainMenu() {
	fmt.Println()
	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
	fmt.Println("+++     SIKAS - Sistem Informasi Kas Mahasiswa    +++")
	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
	fmt.Println("  1. Manajemen Mahasiswa")
	fmt.Println("  2. Manajemen Pembayaran")
	fmt.Println("  3. Pencarian Data (Search)")
	fmt.Println("  4. Pengurutan Data (Sort)")
	fmt.Println("  5. Statistik Kas Kelas")
	fmt.Println("  6. Pengaturan Sistem")
	fmt.Println("  0. Keluar")
	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
}

// showStudentMenu menampilkan submenu untuk mengelola data mahasiswa.
func showStudentMenu() {
	for {
		ClearScreen()
		DisplaySectionHeader("MANAJEMEN MAHASISWA")
		fmt.Println("  1. Tambah Mahasiswa")
		fmt.Println("  2. Ubah Data Mahasiswa")
		fmt.Println("  3. Hapus Mahasiswa")
		fmt.Println("  4. Tampilkan Semua Mahasiswa")
		fmt.Println("  0. Kembali ke Menu Utama")
		PrintLine()
		fmt.Print("Pilihan Anda: ")
		choice := ReadLine()

		switch choice {
		case "1":
			AddStudent()
		case "2":
			EditStudent()
		case "3":
			DeleteStudent()
		case "4":
			ClearScreen()
			DisplaySectionHeader("DAFTAR SEMUA MAHASISWA")
			ListStudents()
		case "0":
			return
		default:
			DisplayError("Pilihan tidak valid!")
		}
		PressEnterToContinue()
	}
}

// showPaymentMenu menampilkan submenu untuk pencatatan dan riwayat pembayaran.
func showPaymentMenu() {
	for {
		ClearScreen()
		DisplaySectionHeader("MANAJEMEN PEMBAYARAN")
		fmt.Println("  1. Catat Pembayaran Iuran")
		fmt.Println("  2. Lihat Riwayat Pembayaran")
		fmt.Println("  3. Lihat Status Pembayaran per Mahasiswa")
		fmt.Println("  0. Kembali ke Menu Utama")
		PrintLine()
		fmt.Print("Pilihan Anda: ")
		choice := ReadLine()

		switch choice {
		case "1":
			RecordPayment()
		case "2":
			ListPayments()
		case "3":
			showPaymentStatusPerStudent()
		case "0":
			return
		default:
			DisplayError("Pilihan tidak valid!")
		}
		PressEnterToContinue()
	}
}

// showPaymentStatusPerStudent menampilkan status pembayaran setiap mahasiswa.
func showPaymentStatusPerStudent() {
	ClearScreen()

	if len(Students) == 0 {
		DisplayError("Belum ada data mahasiswa!")
		return
	}

	DisplaySectionHeader("STATUS PEMBAYARAN PER MAHASISWA")

	fmt.Println("+-----------+------------------------+----------+----------+------------------+")
	fmt.Println("|    ID     |          Nama          | Bln Bayar| Bln Aktif| Tunggakan (Rp)   |")
	fmt.Println("+-----------+------------------------+----------+----------+------------------+")

	for _, s := range Students {
		paidMonths := GetPaidMonthsCount(s.ID)
		activeMonths := GetActiveMonthsCount()
		tunggakan := GetTunggakan(s.ID)
		status := ""
		if tunggakan == 0 {
			status = "LUNAS"
		}
		_ = status
		fmt.Printf("| %-9s | %-22s | %8d | %8d | %16.0f |\n",
			s.ID, s.Name, paidMonths, activeMonths, tunggakan)
	}
	fmt.Println("+-----------+------------------------+----------+----------+------------------+")
}

// showSearchMenu menampilkan pilihan algoritma pencarian data.
func showSearchMenu() {
	for {
		ClearScreen()
		DisplaySectionHeader("PENCARIAN DATA")
		fmt.Println("  1. Sequential Search (Mahasiswa Belum Bayar)")
		fmt.Println("  2. Binary Search (Mahasiswa Belum Bayar)")
		fmt.Println("  0. Kembali ke Menu Utama")
		PrintLine()
		fmt.Print("Pilihan Anda: ")
		choice := ReadLine()

		switch choice {
		case "1":
			RunSequentialSearch()
		case "2":
			RunBinarySearch()
		case "0":
			return
		default:
			DisplayError("Pilihan tidak valid!")
		}
		PressEnterToContinue()
	}
}

// showSortMenu menampilkan pilihan algoritma pengurutan data.
func showSortMenu() {
	for {
		ClearScreen()
		DisplaySectionHeader("PENGURUTAN DATA")
		fmt.Println("  1. Selection Sort (berdasarkan Nama A-Z)")
		fmt.Println("  2. Insertion Sort (berdasarkan Total Tunggakan)")
		fmt.Println("  0. Kembali ke Menu Utama")
		PrintLine()
		fmt.Print("Pilihan Anda: ")
		choice := ReadLine()

		switch choice {
		case "1":
			RunSelectionSortByName()
		case "2":
			RunInsertionSortByTunggakan()
		case "0":
			return
		default:
			DisplayError("Pilihan tidak valid!")
		}
		PressEnterToContinue()
	}
}

// showSettingsMenu menampilkan pengaturan nominal iuran dan periode awal kas.
func showSettingsMenu() {
	for {
		ClearScreen()
		DisplaySectionHeader("PENGATURAN SISTEM")
		fmt.Printf("  Iuran Saat Ini     : Rp %.0f/bulan\n", MonthlyDue)
		fmt.Printf("  Periode Mulai      : %02d/%d\n", StartMonth, StartYear)
		fmt.Printf("  Bulan Aktif        : %d bulan\n", GetActiveMonthsCount())
		PrintLine()
		fmt.Println("  1. Ubah Nominal Iuran Bulanan")
		fmt.Println("  2. Ubah Periode Mulai Pengumpulan")
		fmt.Println("  0. Kembali ke Menu Utama")
		PrintLine()
		fmt.Print("Pilihan Anda: ")
		choice := ReadLine()

		switch choice {
		case "1":
			changeMonthlyDue()
		case "2":
			changeStartPeriod()
		case "0":
			return
		default:
			DisplayError("Pilihan tidak valid!")
		}
		PressEnterToContinue()
	}
}

// changeMonthlyDue mengubah nominal iuran bulanan.
func changeMonthlyDue() {
	ClearScreen()
	DisplaySectionHeader("UBAH NOMINAL IURAN BULANAN")

	fmt.Printf("Nominal iuran saat ini : Rp %.0f\n", MonthlyDue)
	fmt.Print("Masukkan nominal iuran baru: Rp ")
	input := ReadLine()

	if amount, err := strconv.ParseFloat(strings.TrimSpace(input), 64); err == nil && amount > 0 {
		MonthlyDue = amount
		if err := SaveData(); err != nil {
			DisplayError(fmt.Sprintf("Nominal iuran berhasil diubah, tetapi gagal disimpan ke JSON: %v", err))
			return
		}

		DisplaySuccess(fmt.Sprintf("Nominal iuran berhasil diubah menjadi Rp %.0f/bulan!", amount))
	} else {
		DisplayError("Nominal tidak valid! Harus berupa angka positif.")
	}
}

// changeStartPeriod mengubah bulan dan tahun awal pengumpulan iuran.
func changeStartPeriod() {
	ClearScreen()
	DisplaySectionHeader("UBAH PERIODE MULAI PENGUMPULAN")

	fmt.Printf("Periode mulai saat ini : %02d/%d\n", StartMonth, StartYear)

	fmt.Print("Masukkan bulan mulai baru (1-12): ")
	monthStr := ReadLine()
	month, err1 := strconv.Atoi(strings.TrimSpace(monthStr))

	fmt.Print("Masukkan tahun mulai baru: ")
	yearStr := ReadLine()
	year, err2 := strconv.Atoi(strings.TrimSpace(yearStr))

	if err1 == nil && err2 == nil && month >= 1 && month <= 12 && year >= 2000 {
		StartMonth = month
		StartYear = year
		if err := SaveData(); err != nil {
			DisplayError(fmt.Sprintf("Periode mulai berhasil diubah, tetapi gagal disimpan ke JSON: %v", err))
			return
		}

		DisplaySuccess(fmt.Sprintf("Periode mulai berhasil diubah menjadi %02d/%d!", month, year))
	} else {
		DisplayError("Input tidak valid! Bulan (1-12) dan Tahun (>= 2000).")
	}
}
