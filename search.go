// File search menyediakan implementasi Sequential Search dan Binary Search.
package main

import (
	"fmt"
	"sort"
	"strings"
)

// SequentialSearchUnpaid mencari mahasiswa belum bayar dengan memeriksa data satu per satu dari awal sampai akhir.
func SequentialSearchUnpaid(keyword string) []Student {
	results := []Student{}
	unpaidStudents := GetUnpaidStudents()
	keywordLower := strings.ToLower(keyword)

	for _, s := range unpaidStudents {
		if strings.Contains(strings.ToLower(s.Name), keywordLower) {
			results = append(results, s)
		}
	}
	return results
}

// BinarySearchUnpaid mencari mahasiswa belum bayar pada data yang sudah diurutkan berdasarkan nama.
func BinarySearchUnpaid(keyword string) *Student {
	unpaidStudents := GetUnpaidStudents()

	// Binary Search membutuhkan data terurut sebelum proses pencarian dimulai.
	sort.Slice(unpaidStudents, func(i, j int) bool {
		return strings.ToLower(unpaidStudents[i].Name) < strings.ToLower(unpaidStudents[j].Name)
	})

	keywordLower := strings.ToLower(keyword)

	left := 0
	right := len(unpaidStudents) - 1

	for left <= right {
		mid := (left + right) / 2
		midNameLower := strings.ToLower(unpaidStudents[mid].Name)

		if midNameLower == keywordLower {
			return &unpaidStudents[mid]
		}

		if midNameLower < keywordLower {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return nil
}

// RunSequentialSearch menjalankan pencarian sequential melalui input pengguna.
func RunSequentialSearch() {
	ClearScreen()

	if len(GetUnpaidStudents()) == 0 {
		DisplayInfo("Semua mahasiswa sudah melunasi iuran! Tidak ada data untuk dicari.")
		return
	}

	DisplaySectionHeader("SEQUENTIAL SEARCH - MAHASISWA BELUM BAYAR")

	fmt.Print("Masukkan nama mahasiswa yang dicari: ")
	keyword := ReadLine()

	if strings.TrimSpace(keyword) == "" {
		DisplayError("Kata kunci tidak boleh kosong!")
		return
	}

	fmt.Printf("\nMencari mahasiswa belum bayar dengan nama mengandung '%s'...\n", keyword)
	fmt.Println("(Sequential Search: memeriksa setiap elemen dari awal hingga akhir)")
	PrintLine()

	results := SequentialSearchUnpaid(keyword)

	if len(results) == 0 {
		DisplayInfo(fmt.Sprintf("Tidak ditemukan mahasiswa belum bayar dengan nama '%s'.", keyword))
		return
	}

	fmt.Printf("Ditemukan %d mahasiswa:\n\n", len(results))
	printUnpaidTable(results)
}

// RunBinarySearch menjalankan pencarian binary melalui input pengguna.
func RunBinarySearch() {
	ClearScreen()

	if len(GetUnpaidStudents()) == 0 {
		DisplayInfo("Semua mahasiswa sudah melunasi iuran! Tidak ada data untuk dicari.")
		return
	}

	DisplaySectionHeader("BINARY SEARCH - MAHASISWA BELUM BAYAR")

	// Binary Search di sini memakai pencarian nama yang harus sama persis.
	fmt.Print("Masukkan nama mahasiswa (harus tepat): ")
	keyword := ReadLine()

	if strings.TrimSpace(keyword) == "" {
		DisplayError("Kata kunci tidak boleh kosong!")
		return
	}

	fmt.Printf("\nMencari mahasiswa belum bayar dengan nama '%s'...\n", keyword)
	fmt.Println("(Binary Search: data diurutkan dulu, lalu pencarian dibagi dua secara berulang)")
	PrintLine()

	result := BinarySearchUnpaid(keyword)

	if result == nil {
		DisplayInfo(fmt.Sprintf("Mahasiswa belum bayar dengan nama tepat '%s' tidak ditemukan.", keyword))
		DisplayInfo("Catatan: Binary Search membutuhkan nama yang tepat (exact match).")
		return
	}

	fmt.Println("Mahasiswa ditemukan!")
	fmt.Println()
	printUnpaidTable([]Student{*result})
}

// printUnpaidTable mencetak daftar mahasiswa belum bayar beserta tunggakannya.
func printUnpaidTable(students []Student) {
	fmt.Println("+-----------+------------------------+-----------------+------------------+")
	fmt.Println("|    ID     |          Nama          |       NIM       | Tunggakan (Rp)   |")
	fmt.Println("+-----------+------------------------+-----------------+------------------+")

	for _, s := range students {
		tunggakan := GetTunggakan(s.ID)
		fmt.Printf("| %-9s | %-22s | %-15s | %16.0f |\n",
			s.ID, s.Name, s.NIM, tunggakan)
	}

	fmt.Println("+-----------+------------------------+-----------------+------------------+")
}
