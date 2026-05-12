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

// Init menyiapkan slice data saat aplikasi mulai dijalankan.
func Init() {
	Students = []Student{}
	Payments = []PaymentRecord{}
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
