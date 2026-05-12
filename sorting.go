// File sorting menyediakan implementasi Selection Sort dan Insertion Sort.
package main

import (
	"fmt"
	"strings"
)

// SelectionSortByName mengurutkan mahasiswa berdasarkan nama A-Z menggunakan Selection Sort.
func SelectionSortByName(students []Student) []Student {
	// Data disalin agar urutan asli di daftar mahasiswa tidak berubah.
	result := make([]Student, len(students))
	copy(result, students)
	n := len(result)

	for i := 0; i < n-1; i++ {
		minIdx := i

		// Cari nama terkecil dari bagian data yang belum terurut.
		for j := i + 1; j < n; j++ {
			if strings.ToLower(result[j].Name) < strings.ToLower(result[minIdx].Name) {
				minIdx = j
			}
		}

		// Tukar data terkecil ke posisi saat ini.
		if minIdx != i {
			result[i], result[minIdx] = result[minIdx], result[i]
		}
	}
	return result
}

// InsertionSortByTunggakan mengurutkan mahasiswa berdasarkan tunggakan dari terkecil ke terbesar.
func InsertionSortByTunggakan(students []Student) []Student {
	// Data disalin agar urutan asli di daftar mahasiswa tidak berubah.
	result := make([]Student, len(students))
	copy(result, students)
	n := len(result)

	for i := 1; i < n; i++ {
		key := result[i]
		keyTunggakan := GetTunggakan(key.ID)
		j := i - 1

		// Geser data yang tunggakannya lebih besar ke kanan.
		for j >= 0 && GetTunggakan(result[j].ID) > keyTunggakan {
			result[j+1] = result[j]
			j--
		}

		// Sisipkan data pada posisi yang sudah sesuai.
		result[j+1] = key
	}
	return result
}

// RunSelectionSortByName menjalankan Selection Sort berdasarkan nama dan menampilkan hasilnya.
func RunSelectionSortByName() {
	ClearScreen()

	if len(Students) == 0 {
		DisplayError("Belum ada data mahasiswa yang terdaftar!")
		return
	}

	DisplaySectionHeader("SELECTION SORT - BERDASARKAN NAMA (A-Z)")
	fmt.Println("(Selection Sort: mencari elemen minimum & menukar ke posisi yang benar)")
	PrintLine()

	sorted := SelectionSortByName(Students)

	fmt.Println("Data SEBELUM diurutkan:")
	printSortedTable(Students)

	fmt.Println("\nData SESUDAH diurutkan (A-Z berdasarkan Nama):")
	printSortedTable(sorted)
}

// RunInsertionSortByTunggakan menjalankan Insertion Sort berdasarkan tunggakan dan menampilkan hasilnya.
func RunInsertionSortByTunggakan() {
	ClearScreen()

	if len(Students) == 0 {
		DisplayError("Belum ada data mahasiswa yang terdaftar!")
		return
	}

	DisplaySectionHeader("INSERTION SORT - BERDASARKAN TUNGGAKAN")
	fmt.Println("(Insertion Sort: menyisipkan elemen ke posisi tepat pada bagian terurut)")
	PrintLine()

	sorted := InsertionSortByTunggakan(Students)

	fmt.Println("Data SEBELUM diurutkan:")
	printSortedTableWithTunggakan(Students)

	fmt.Println("\nData SESUDAH diurutkan (Tunggakan terkecil ke terbesar):")
	printSortedTableWithTunggakan(sorted)
}

// printSortedTable mencetak tabel data mahasiswa.
func printSortedTable(students []Student) {
	fmt.Println("+-----------+------------------------+-----------------+")
	fmt.Println("|    ID     |          Nama          |       NIM       |")
	fmt.Println("+-----------+------------------------+-----------------+")

	for _, s := range students {
		fmt.Printf("| %-9s | %-22s | %-15s |\n", s.ID, s.Name, s.NIM)
	}

	fmt.Println("+-----------+------------------------+-----------------+")
}

// printSortedTableWithTunggakan mencetak tabel mahasiswa beserta total tunggakan.
func printSortedTableWithTunggakan(students []Student) {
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
