// File model mendefinisikan struktur data utama aplikasi SIKAS.
package main

// Student menyimpan data identitas mahasiswa.
type Student struct {
	ID   string `json:"id"`   // Identitas unik mahasiswa dalam sistem.
	Name string `json:"name"` // Nama lengkap mahasiswa.
	NIM  string `json:"nim"`  // Nomor Induk Mahasiswa.
}

// PaymentRecord menyimpan data satu transaksi pembayaran iuran bulanan.
type PaymentRecord struct {
	ID          string  `json:"id"`           // Identitas unik transaksi pembayaran.
	StudentID   string  `json:"student_id"`   // ID mahasiswa yang melakukan pembayaran.
	Amount      float64 `json:"amount"`       // Nominal iuran yang dibayarkan.
	PaymentDate string  `json:"payment_date"` // Tanggal pembayaran dengan format DD-MM-YYYY.
	Month       int     `json:"month"`        // Bulan iuran yang dibayar (1-12).
	Year        int     `json:"year"`         // Tahun iuran yang dibayar.
	Note        string  `json:"note"`         // Catatan tambahan pembayaran.
}
