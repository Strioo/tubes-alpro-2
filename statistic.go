// File statistic menyediakan fungsi untuk menampilkan ringkasan kas kelas.
package main

import "fmt"

// ShowStatistics menampilkan ringkasan jumlah mahasiswa, status pembayaran, saldo, dan tunggakan.
func ShowStatistics() {
	ClearScreen()

	fmt.Println()
	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
	fmt.Println("+++     SIKAS - Sistem Informasi Kas Mahasiswa    +++")
	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
	fmt.Println("+++              STATISTIK KAS KELAS             +++")
	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
	fmt.Println()

	totalStudents := len(Students)

	paidStudents := GetPaidStudents()
	unpaidStudents := GetUnpaidStudents()

	totalPaid := len(paidStudents)
	totalUnpaid := len(unpaidStudents)

	totalBalance := GetTotalBalance()

	activeMonths := GetActiveMonthsCount()

	// Total tunggakan dihitung dari tunggakan tiap mahasiswa.
	totalTunggakan := 0.0
	for _, s := range Students {
		totalTunggakan += GetTunggakan(s.ID)
	}

	fmt.Println("  UMUM:")
	PrintLine()
	fmt.Printf("  Total Mahasiswa Terdaftar  : %d orang\n", totalStudents)
	fmt.Printf("  Bulan Aktif Pengumpulan    : %d bulan (mulai %02d/%d)\n",
		activeMonths, StartMonth, StartYear)
	fmt.Printf("  Nominal Iuran Per Bulan    : Rp %.0f\n", MonthlyDue)
	fmt.Println()

	fmt.Println("  STATUS PEMBAYARAN:")
	PrintLine()
	fmt.Printf("  Mahasiswa Sudah Lunas      : %d orang\n", totalPaid)
	fmt.Printf("  Mahasiswa Belum Lunas      : %d orang\n", totalUnpaid)

	if totalStudents > 0 {
		percentage := float64(totalPaid) / float64(totalStudents) * 100
		fmt.Printf("  Persentase Pelunasan       : %.1f%%\n", percentage)
	}
	fmt.Println()

	fmt.Println("  KEUANGAN:")
	PrintLine()
	fmt.Printf("  Total Saldo Kas Terkumpul  : Rp %.0f\n", totalBalance)
	fmt.Printf("  Total Tunggakan Keseluruhan: Rp %.0f\n", totalTunggakan)
	fmt.Printf("  Total Transaksi Pembayaran : %d transaksi\n", len(Payments))
	fmt.Println()

	if len(paidStudents) > 0 {
		fmt.Println("  MAHASISWA SUDAH LUNAS:")
		PrintLine()
		for i, s := range paidStudents {
			totalPaidAmount := GetTotalPaid(s.ID)
			fmt.Printf("  %d. %-25s | NIM: %-15s | Total Bayar: Rp %.0f\n",
				i+1, s.Name, s.NIM, totalPaidAmount)
		}
		fmt.Println()
	}

	if len(unpaidStudents) > 0 {
		fmt.Println("  MAHASISWA BELUM LUNAS:")
		PrintLine()
		for i, s := range unpaidStudents {
			tunggakan := GetTunggakan(s.ID)
			paidMonths := GetPaidMonthsCount(s.ID)
			fmt.Printf("  %d. %-25s | NIM: %-15s | Lunas: %d bln | Tunggakan: Rp %.0f\n",
				i+1, s.Name, s.NIM, paidMonths, tunggakan)
		}
		fmt.Println()
	}

	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
}
