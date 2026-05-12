// File ui menyediakan fungsi pembantu untuk input dan tampilan terminal.
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// reader membaca input dari terminal secara konsisten di seluruh aplikasi.
var reader = bufio.NewReader(os.Stdin)

// ReadLine membaca satu baris input pengguna dan menghapus spasi di awal/akhir.
func ReadLine() string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

// ClearScreen membersihkan layar terminal agar tampilan menu tidak menumpuk.
func ClearScreen() {
	command := "clear"
	args := []string{}

	if runtime.GOOS == "windows" {
		command = "cmd"
		args = []string{"/c", "cls"}
	}

	cmd := exec.Command(command, args...)
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		fmt.Print("\033[H\033[2J")
	}
}

// DisplayHeader menampilkan judul utama aplikasi.
func DisplayHeader() {
	fmt.Println()
	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
	fmt.Println("+++     SIKAS - Sistem Informasi Kas Mahasiswa    +++")
	fmt.Println("++++++++++++++++++++++++++++++++++++++++++++++++++++")
	fmt.Println()
}

// DisplaySectionHeader menampilkan judul bagian dengan garis pembatas.
func DisplaySectionHeader(title string) {
	fmt.Println()
	fmt.Println("======================================================")
	padding := (52 - len(title)) / 2
	fmt.Printf("%s%s\n", strings.Repeat(" ", padding), title)
	fmt.Println("======================================================")
}

// DisplaySuccess menampilkan pesan keberhasilan.
func DisplaySuccess(msg string) {
	fmt.Printf("[SUKSES] %s\n", msg)
}

// DisplayError menampilkan pesan kesalahan.
func DisplayError(msg string) {
	fmt.Printf("[ERROR]  %s\n", msg)
}

// DisplayInfo menampilkan pesan informasi.
func DisplayInfo(msg string) {
	fmt.Printf("[INFO]   %s\n", msg)
}

// PressEnterToContinue memberi jeda sampai pengguna menekan Enter.
func PressEnterToContinue() {
	fmt.Print("\nTekan Enter untuk melanjutkan...")
	ReadLine()
	ClearScreen()
}

// PrintLine mencetak garis pemisah horizontal.
func PrintLine() {
	fmt.Println("------------------------------------------------------")
}
