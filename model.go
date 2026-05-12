// File model mendefinisikan struktur data utama aplikasi SIKAS.
package main

// Student menyimpan data identitas mahasiswa.
type Student struct {
	ID   string // Identitas unik mahasiswa dalam sistem.
	Name string // Nama lengkap mahasiswa.
	NIM  string // Nomor Induk Mahasiswa.
}

// PaymentRecord menyimpan data satu transaksi pembayaran iuran bulanan.
type PaymentRecord struct {
	ID          string  // Identitas unik transaksi pembayaran.
	StudentID   string  // ID mahasiswa yang melakukan pembayaran.
	Amount      float64 // Nominal iuran yang dibayarkan.
	PaymentDate string  // Tanggal pembayaran dengan format DD-MM-YYYY.
	Month       int     // Bulan iuran yang dibayar (1-12).
	Year        int     // Tahun iuran yang dibayar.
	Note        string  // Catatan tambahan pembayaran.
}
