// File store menyediakan penyimpanan data sementara selama program berjalan.
package main

import "fmt"

// Variabel global berikut menyimpan data utama aplikasi.
var (
	Students         []Student               // Seluruh data mahasiswa.
	Payments         []PaymentRecord         // Seluruh riwayat pembayaran.
	MonthlyDue       float64         = 50000 // Nominal iuran wajib per bulan dalam Rupiah.
	StartYear        int             = 2025  // Tahun awal pengumpulan iuran.
	StartMonth       int             = 1     // Bulan awal pengumpulan iuran.
	studentIDCounter int             = 1     // Nomor urut untuk membuat ID mahasiswa.
	paymentIDCounter int             = 1     // Nomor urut untuk membuat ID pembayaran.
)

// Init menyiapkan data awal aplikasi langsung di memori/cache.
func Init() {
	Students = []Student{
		{
			ID:   "S001",
			Name: "Wahid Satrio Aji",
			NIM:  "109082500005",
		},
		{
			ID:   "S002",
			Name: "Andi Pratama",
			NIM:  "109082500006",
		},
		{
			ID:   "S003",
			Name: "Budi Santoso",
			NIM:  "109082500007",
		},
		{
			ID:   "S004",
			Name: "Citra Lestari",
			NIM:  "109082500008",
		},
		{
			ID:   "S005",
			Name: "Dewi Anggraini",
			NIM:  "109082500009",
		},
	}

	Payments = []PaymentRecord{
		{
			ID:          "P001",
			StudentID:   "S001",
			Amount:      50000,
			PaymentDate: "05-01-2025",
			Month:       1,
			Year:        2025,
			Note:        "Iuran bulan Januari",
		},
		{
			ID:          "P002",
			StudentID:   "S001",
			Amount:      50000,
			PaymentDate: "05-02-2025",
			Month:       2,
			Year:        2025,
			Note:        "Iuran bulan Februari",
		},
		{
			ID:          "P003",
			StudentID:   "S002",
			Amount:      50000,
			PaymentDate: "06-01-2025",
			Month:       1,
			Year:        2025,
			Note:        "Iuran bulan Januari",
		},
		{
			ID:          "P004",
			StudentID:   "S003",
			Amount:      50000,
			PaymentDate: "07-01-2025",
			Month:       1,
			Year:        2025,
			Note:        "Iuran bulan Januari",
		},
		{
			ID:          "P005",
			StudentID:   "S003",
			Amount:      50000,
			PaymentDate: "07-02-2025",
			Month:       2,
			Year:        2025,
			Note:        "Iuran bulan Februari",
		},
		{
			ID:          "P006",
			StudentID:   "S003",
			Amount:      50000,
			PaymentDate: "07-03-2025",
			Month:       3,
			Year:        2025,
			Note:        "Iuran bulan Maret",
		},
	}

	MonthlyDue = 50000
	StartYear = 2025
	StartMonth = 1
	studentIDCounter = 6
	paymentIDCounter = 7
}

// NextStudentID menghasilkan ID mahasiswa berurutan dengan format S001, S002, dan seterusnya.
func NextStudentID() string {
	id := fmt.Sprintf("S%03d", studentIDCounter)
	studentIDCounter++
	return id
}

// NextPaymentID menghasilkan ID pembayaran berurutan dengan format P001, P002, dan seterusnya.
func NextPaymentID() string {
	id := fmt.Sprintf("P%03d", paymentIDCounter)
	paymentIDCounter++
	return id
}

// FindStudentByID mencari mahasiswa berdasarkan ID dan mengembalikan pointer datanya.
func FindStudentByID(id string) *Student {
	for i := range Students {
		if Students[i].ID == id {
			return &Students[i]
		}
	}
	return nil
}

// FindStudentIndexByID mencari posisi mahasiswa dalam slice berdasarkan ID.
func FindStudentIndexByID(id string) int {
	for i, s := range Students {
		if s.ID == id {
			return i
		}
	}
	return -1
}
