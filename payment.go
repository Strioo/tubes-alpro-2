// File payment menyediakan fungsi pencatatan dan perhitungan pembayaran iuran.
package main

import (
	"fmt"
	"strconv"
	"time"
)

// RecordPayment mencatat pembayaran iuran bulanan seorang mahasiswa.
func RecordPayment() {
	ClearScreen()

	if len(Students) == 0 {
		DisplayError("Belum ada data mahasiswa yang terdaftar!")
		return
	}

	DisplaySectionHeader("CATAT PEMBAYARAN IURAN")

	fmt.Print("ID Mahasiswa: ")
	studentID := ReadLine()

	student := FindStudentByID(studentID)
	if student == nil {
		DisplayError(fmt.Sprintf("Mahasiswa dengan ID '%s' tidak ditemukan!", studentID))
		return
	}

	fmt.Printf("Mahasiswa  : %s (%s)\n", student.Name, student.NIM)
	PrintLine()

	// Waktu saat ini dipakai sebagai nilai default bulan, tahun, dan tanggal pembayaran.
	now := time.Now()

	fmt.Printf("Bulan (1-12) [default: %d]: ", int(now.Month()))
	monthStr := ReadLine()
	month := int(now.Month())
	if monthStr != "" {
		if m, err := strconv.Atoi(monthStr); err == nil && m >= 1 && m <= 12 {
			month = m
		} else {
			DisplayError("Bulan tidak valid! Menggunakan bulan sekarang.")
		}
	}

	fmt.Printf("Tahun [default: %d]: ", now.Year())
	yearStr := ReadLine()
	year := now.Year()
	if yearStr != "" {
		if y, err := strconv.Atoi(yearStr); err == nil && y >= 2000 && y <= 2100 {
			year = y
		} else {
			DisplayError("Tahun tidak valid! Menggunakan tahun sekarang.")
		}
	}

	// Satu mahasiswa hanya boleh memiliki satu pembayaran untuk bulan dan tahun yang sama.
	for _, p := range Payments {
		if p.StudentID == studentID && p.Month == month && p.Year == year {
			DisplayError(fmt.Sprintf(
				"Mahasiswa %s sudah membayar iuran untuk bulan %02d/%d!",
				student.Name, month, year,
			))
			return
		}
	}

	fmt.Printf("Jumlah Iuran [default: Rp %.0f]: ", MonthlyDue)
	amountStr := ReadLine()
	amount := MonthlyDue
	if amountStr != "" {
		if a, err := strconv.ParseFloat(amountStr, 64); err == nil && a > 0 {
			amount = a
		} else {
			DisplayError("Nominal tidak valid! Menggunakan nominal default.")
		}
	}

	fmt.Print("Catatan (opsional): ")
	note := ReadLine()

	paymentDate := fmt.Sprintf("%02d-%02d-%04d", now.Day(), int(now.Month()), now.Year())

	newPayment := PaymentRecord{
		ID:          NextPaymentID(),
		StudentID:   studentID,
		Amount:      amount,
		PaymentDate: paymentDate,
		Month:       month,
		Year:        year,
		Note:        note,
	}

	Payments = append(Payments, newPayment)
	if err := SaveData(); err != nil {
		DisplayError(fmt.Sprintf("Pembayaran berhasil dicatat, tetapi data gagal disimpan ke JSON: %v", err))
		return
	}

	DisplaySuccess(fmt.Sprintf(
		"Pembayaran Rp %.0f untuk %s bulan %02d/%d berhasil dicatat! (ID: %s)",
		amount, student.Name, month, year, newPayment.ID,
	))
}

// ListPayments menampilkan seluruh riwayat pembayaran dalam format tabel.
func ListPayments() {
	if len(Payments) == 0 {
		DisplayInfo("Belum ada riwayat pembayaran.")
		return
	}

	DisplaySectionHeader("RIWAYAT PEMBAYARAN IURAN")

	fmt.Println("+----------+----------+---------------------+------------+------------+")
	fmt.Println("| ID Bayar | ID Mhs   | Nama Mahasiswa      | Bulan/Thn  | Jumlah (Rp)|")
	fmt.Println("+----------+----------+---------------------+------------+------------+")

	totalAmount := 0.0

	for _, p := range Payments {
		studentName := "Tidak Diketahui"
		if s := FindStudentByID(p.StudentID); s != nil {
			studentName = s.Name
		}

		monthYear := fmt.Sprintf("%02d/%04d", p.Month, p.Year)
		fmt.Printf("| %-8s | %-8s | %-19s | %-10s | %10.0f |\n",
			p.ID, p.StudentID, studentName, monthYear, p.Amount)
		totalAmount += p.Amount
	}

	fmt.Println("+----------+----------+---------------------+------------+------------+")
	fmt.Printf("  Total Kas Terkumpul : Rp %.0f\n", totalAmount)
	fmt.Printf("  Total Transaksi     : %d transaksi\n", len(Payments))
}

// GetTotalPaid menghitung total nominal yang sudah dibayarkan oleh seorang mahasiswa.
func GetTotalPaid(studentID string) float64 {
	total := 0.0
	for _, p := range Payments {
		if p.StudentID == studentID {
			total += p.Amount
		}
	}
	return total
}

// GetPaidMonthsCount menghitung jumlah bulan yang sudah dibayar oleh mahasiswa.
func GetPaidMonthsCount(studentID string) int {
	count := 0
	for _, p := range Payments {
		if p.StudentID == studentID {
			count++
		}
	}
	return count
}

// GetActiveMonthsCount menghitung jumlah bulan pengumpulan iuran dari periode awal sampai bulan ini.
func GetActiveMonthsCount() int {
	now := time.Now()
	yearDiff := now.Year() - StartYear
	monthDiff := int(now.Month()) - StartMonth
	total := yearDiff*12 + monthDiff + 1
	if total < 0 {
		return 0
	}
	return total
}

// GetTunggakan menghitung total tunggakan iuran seorang mahasiswa dalam Rupiah.
func GetTunggakan(studentID string) float64 {
	activeMonths := GetActiveMonthsCount()
	paidMonths := GetPaidMonthsCount(studentID)

	unpaidMonths := activeMonths - paidMonths
	if unpaidMonths < 0 {
		unpaidMonths = 0
	}
	return float64(unpaidMonths) * MonthlyDue
}

// IsUnpaid memeriksa apakah mahasiswa masih memiliki tunggakan iuran.
func IsUnpaid(studentID string) bool {
	return GetTunggakan(studentID) > 0
}

// GetUnpaidStudents mengambil daftar mahasiswa yang masih memiliki tunggakan.
func GetUnpaidStudents() []Student {
	unpaid := []Student{}
	for _, s := range Students {
		if IsUnpaid(s.ID) {
			unpaid = append(unpaid, s)
		}
	}
	return unpaid
}

// GetPaidStudents mengambil daftar mahasiswa yang tidak memiliki tunggakan.
func GetPaidStudents() []Student {
	paid := []Student{}
	for _, s := range Students {
		if !IsUnpaid(s.ID) {
			paid = append(paid, s)
		}
	}
	return paid
}

// GetTotalBalance menghitung total saldo kas yang terkumpul dari seluruh pembayaran.
func GetTotalBalance() float64 {
	total := 0.0
	for _, p := range Payments {
		total += p.Amount
	}
	return total
}
