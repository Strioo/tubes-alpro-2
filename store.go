// File store menyediakan penyimpanan data aplikasi dan akses ke file JSON.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const dataFileName = "data.json"

// appData adalah bentuk data yang disimpan ke dalam file JSON.
type appData struct {
	Students         []Student       `json:"students"`
	Payments         []PaymentRecord `json:"payments"`
	MonthlyDue       float64         `json:"monthly_due"`
	StartYear        int             `json:"start_year"`
	StartMonth       int             `json:"start_month"`
	StudentIDCounter int             `json:"student_id_counter"`
	PaymentIDCounter int             `json:"payment_id_counter"`
}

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

// Init menyiapkan data awal lalu membaca data dari file JSON jika tersedia.
func Init() {
	Students = []Student{}
	Payments = []PaymentRecord{}
	MonthlyDue = 50000
	StartYear = 2025
	StartMonth = 1
	studentIDCounter = 1
	paymentIDCounter = 1

	if err := LoadData(); err != nil {
		fmt.Printf("Peringatan: data JSON tidak dapat dibaca: %v\n", err)
	}
}

// LoadData membaca data aplikasi dari file data.json.
func LoadData() error {
	dataBytes, err := os.ReadFile(dataFileName)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	if len(dataBytes) == 0 {
		return nil
	}

	var data appData
	if err := json.Unmarshal(dataBytes, &data); err != nil {
		return err
	}

	Students = data.Students
	Payments = data.Payments
	if Students == nil {
		Students = []Student{}
	}
	if Payments == nil {
		Payments = []PaymentRecord{}
	}

	if data.MonthlyDue > 0 {
		MonthlyDue = data.MonthlyDue
	}
	if data.StartYear >= 2000 {
		StartYear = data.StartYear
	}
	if data.StartMonth >= 1 && data.StartMonth <= 12 {
		StartMonth = data.StartMonth
	}

	studentIDCounter = data.StudentIDCounter
	paymentIDCounter = data.PaymentIDCounter
	recalculateCounters()

	return nil
}

// SaveData menyimpan seluruh data aplikasi ke file data.json.
func SaveData() error {
	data := appData{
		Students:         Students,
		Payments:         Payments,
		MonthlyDue:       MonthlyDue,
		StartYear:        StartYear,
		StartMonth:       StartMonth,
		StudentIDCounter: studentIDCounter,
		PaymentIDCounter: paymentIDCounter,
	}

	dataBytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(dataFileName, dataBytes, 0644)
}

// recalculateCounters memastikan ID berikutnya tidak bentrok dengan data dari JSON.
func recalculateCounters() {
	maxStudentNumber := 0
	for _, s := range Students {
		if number := parseIDNumber(s.ID, "S"); number > maxStudentNumber {
			maxStudentNumber = number
		}
	}
	if studentIDCounter <= maxStudentNumber {
		studentIDCounter = maxStudentNumber + 1
	}
	if studentIDCounter < 1 {
		studentIDCounter = 1
	}

	maxPaymentNumber := 0
	for _, p := range Payments {
		if number := parseIDNumber(p.ID, "P"); number > maxPaymentNumber {
			maxPaymentNumber = number
		}
	}
	if paymentIDCounter <= maxPaymentNumber {
		paymentIDCounter = maxPaymentNumber + 1
	}
	if paymentIDCounter < 1 {
		paymentIDCounter = 1
	}
}

// parseIDNumber mengambil angka dari ID seperti S001 atau P001.
func parseIDNumber(id, prefix string) int {
	if !strings.HasPrefix(id, prefix) {
		return 0
	}

	number, err := strconv.Atoi(strings.TrimPrefix(id, prefix))
	if err != nil {
		return 0
	}
	return number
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
