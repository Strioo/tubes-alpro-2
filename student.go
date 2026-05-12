// File student menyediakan operasi tambah, ubah, hapus, dan tampil data mahasiswa.
package main

import (
	"fmt"
	"strings"
)

// AddStudent menambahkan data mahasiswa baru ke dalam sistem.
func AddStudent() {
	ClearScreen()
	DisplaySectionHeader("TAMBAH MAHASISWA")

	fmt.Print("Nama Mahasiswa : ")
	name := ReadLine()
	if strings.TrimSpace(name) == "" {
		DisplayError("Nama tidak boleh kosong!")
		return
	}

	fmt.Print("NIM Mahasiswa  : ")
	nim := ReadLine()
	if strings.TrimSpace(nim) == "" {
		DisplayError("NIM tidak boleh kosong!")
		return
	}

	// NIM harus unik agar satu mahasiswa tidak tercatat dua kali.
	for _, s := range Students {
		if s.NIM == nim {
			DisplayError(fmt.Sprintf("NIM %s sudah terdaftar atas nama %s!", nim, s.Name))
			return
		}
	}

	newStudent := Student{
		ID:   NextStudentID(),
		Name: name,
		NIM:  nim,
	}

	Students = append(Students, newStudent)
	if err := SaveData(); err != nil {
		DisplayError(fmt.Sprintf("Mahasiswa berhasil ditambahkan, tetapi data gagal disimpan ke JSON: %v", err))
		return
	}

	DisplaySuccess(fmt.Sprintf("Mahasiswa '%s' berhasil ditambahkan! (ID: %s)", name, newStudent.ID))
}

// EditStudent mengubah nama atau NIM mahasiswa berdasarkan ID.
func EditStudent() {
	ClearScreen()

	if len(Students) == 0 {
		DisplayError("Belum ada data mahasiswa yang terdaftar!")
		return
	}

	DisplaySectionHeader("UBAH DATA MAHASISWA")
	ListStudents()

	fmt.Print("\nMasukkan ID mahasiswa yang akan diubah: ")
	id := ReadLine()

	idx := FindStudentIndexByID(id)
	if idx == -1 {
		DisplayError(fmt.Sprintf("Mahasiswa dengan ID '%s' tidak ditemukan!", id))
		return
	}

	fmt.Printf("\nData saat ini:\n")
	fmt.Printf("  Nama : %s\n", Students[idx].Name)
	fmt.Printf("  NIM  : %s\n", Students[idx].NIM)
	fmt.Println("\n(Kosongkan field jika tidak ingin mengubah)")

	// Input kosong berarti data lama tetap dipakai.
	fmt.Print("Nama baru : ")
	newName := ReadLine()

	fmt.Print("NIM baru  : ")
	newNIM := ReadLine()

	if strings.TrimSpace(newName) != "" {
		Students[idx].Name = newName
	}

	if strings.TrimSpace(newNIM) != "" {
		// NIM baru tidak boleh sama dengan NIM mahasiswa lain.
		for i, s := range Students {
			if s.NIM == newNIM && i != idx {
				DisplayError(fmt.Sprintf("NIM %s sudah digunakan oleh mahasiswa lain (%s)!", newNIM, s.Name))
				return
			}
		}
		Students[idx].NIM = newNIM
	}

	if err := SaveData(); err != nil {
		DisplayError(fmt.Sprintf("Data mahasiswa berhasil diperbarui, tetapi gagal disimpan ke JSON: %v", err))
		return
	}

	DisplaySuccess("Data mahasiswa berhasil diperbarui!")
}

// DeleteStudent menghapus data mahasiswa beserta seluruh riwayat pembayarannya.
func DeleteStudent() {
	ClearScreen()

	if len(Students) == 0 {
		DisplayError("Belum ada data mahasiswa yang terdaftar!")
		return
	}

	DisplaySectionHeader("HAPUS DATA MAHASISWA")
	ListStudents()

	fmt.Print("\nMasukkan ID mahasiswa yang akan dihapus: ")
	id := ReadLine()

	idx := FindStudentIndexByID(id)
	if idx == -1 {
		DisplayError(fmt.Sprintf("Mahasiswa dengan ID '%s' tidak ditemukan!", id))
		return
	}

	studentName := Students[idx].Name

	fmt.Printf("\nApakah Anda yakin ingin menghapus mahasiswa '%s'? (y/n): ", studentName)
	confirm := ReadLine()

	if strings.ToLower(confirm) != "y" {
		DisplayInfo("Penghapusan dibatalkan.")
		return
	}

	// Menghapus elemen dari slice dengan menggabungkan bagian sebelum dan sesudah index.
	Students = append(Students[:idx], Students[idx+1:]...)

	// Riwayat pembayaran mahasiswa tersebut ikut dihapus agar data tetap konsisten.
	newPayments := []PaymentRecord{}
	for _, p := range Payments {
		if p.StudentID != id {
			newPayments = append(newPayments, p)
		}
	}
	Payments = newPayments

	if err := SaveData(); err != nil {
		DisplayError(fmt.Sprintf("Mahasiswa berhasil dihapus, tetapi data gagal disimpan ke JSON: %v", err))
		return
	}

	DisplaySuccess(fmt.Sprintf("Mahasiswa '%s' dan seluruh riwayat pembayarannya berhasil dihapus!", studentName))
}

// ListStudents menampilkan seluruh data mahasiswa dalam format tabel.
func ListStudents() {
	if len(Students) == 0 {
		DisplayInfo("Belum ada data mahasiswa yang terdaftar.")
		return
	}

	fmt.Println()
	fmt.Println("+-----------+------------------------+-----------------+")
	fmt.Println("|    ID     |          Nama          |       NIM       |")
	fmt.Println("+-----------+------------------------+-----------------+")

	for _, s := range Students {
		fmt.Printf("| %-9s | %-22s | %-15s |\n", s.ID, s.Name, s.NIM)
	}

	fmt.Println("+-----------+------------------------+-----------------+")
	fmt.Printf("  Total: %d mahasiswa terdaftar\n", len(Students))
}
