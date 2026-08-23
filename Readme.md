# SIKAS

SIKAS adalah aplikasi Command Line Interface (CLI) berbasis Go untuk membantu bendahara kelas mengelola data mahasiswa, pembayaran iuran, tunggakan, dan saldo kas.

Proyek ini menerapkan struktur data dan algoritma dasar secara langsung tanpa framework atau database. Data disimpan sementara di memori menggunakan `struct` dan `slice`, sedangkan pointer digunakan untuk mengakses dan mengubah data mahasiswa.

## Fitur

- Menambah, mengubah, dan menghapus data mahasiswa.
- Mencatat nominal, periode, tanggal, dan catatan pembayaran iuran.
- Menampilkan riwayat pembayaran.
- Mencari mahasiswa yang belum membayar menggunakan Sequential Search atau Binary Search.
- Mengurutkan mahasiswa berdasarkan nama menggunakan Selection Sort.
- Mengurutkan mahasiswa berdasarkan total tunggakan menggunakan Insertion Sort.
- Menampilkan total saldo kas, total tunggakan, jumlah transaksi, dan status pelunasan mahasiswa.

## Implementasi teknis

### Penyimpanan data

Data utama direpresentasikan melalui dua `struct`:

- `Student` menyimpan ID, nama, dan NIM mahasiswa.
- `PaymentRecord` menyimpan ID transaksi, ID mahasiswa, nominal, tanggal pembayaran, periode iuran, dan catatan.

Kumpulan mahasiswa dan pembayaran disimpan dalam `slice`. Operasi tambah menggunakan `append`, sedangkan operasi ubah memanfaatkan pointer ke elemen mahasiswa yang ditemukan. Data hanya tersedia selama program berjalan dan akan kembali ke data awal saat aplikasi dijalankan ulang.

### Pencarian data

#### Sequential Search

Sequential Search memeriksa daftar mahasiswa yang masih memiliki tunggakan dari awal hingga akhir. Pencarian nama mendukung kecocokan sebagian tanpa membedakan huruf besar dan kecil.

- Data tidak harus terurut.
- Kompleksitas waktu: `O(n)`.

#### Binary Search

Binary Search digunakan untuk mencari nama mahasiswa yang masih memiliki tunggakan. Data disalin dan diurutkan berdasarkan nama sebelum pencarian dilakukan. Nama harus dimasukkan secara lengkap, tetapi pencarian tidak membedakan huruf besar dan kecil.

- Data harus terurut berdasarkan atribut pencarian.
- Kompleksitas pencarian: `O(log n)`.
- Proses pengurutan dilakukan sebelum pencarian.

### Pengurutan data

#### Selection Sort

Selection Sort mengurutkan mahasiswa berdasarkan nama secara alfabetis dari A sampai Z. Setiap iterasi mencari nama terkecil pada bagian data yang belum terurut, kemudian menukarnya ke posisi yang sesuai.

- Kompleksitas waktu: `O(n²)`.
- Kompleksitas ruang tambahan: `O(n)` karena fungsi membuat salinan `slice` agar urutan data utama tidak berubah.

#### Insertion Sort

Insertion Sort mengurutkan mahasiswa berdasarkan total tunggakan dari nilai terkecil ke terbesar. Setiap mahasiswa disisipkan ke posisi yang tepat pada bagian data yang sudah terurut.

- Kompleksitas waktu rata-rata: `O(n²)`.
- Kompleksitas waktu terbaik: `O(n)`.
- Kompleksitas ruang tambahan: `O(n)` karena fungsi membuat salinan `slice`.

## Struktur proyek

```text
.
├── main.go       # Entry point aplikasi
├── menu.go       # Navigasi menu CLI
├── model.go      # Definisi struktur data
├── store.go      # Data awal dan penyimpanan dalam memori
├── student.go    # Operasi CRUD mahasiswa
├── payment.go    # Pencatatan dan perhitungan pembayaran
├── search.go     # Sequential Search dan Binary Search
├── sorting.go    # Selection Sort dan Insertion Sort
├── statistic.go  # Ringkasan kas dan status pembayaran
├── ui.go         # Input dan tampilan terminal
└── go.mod        # Konfigurasi modul Go
```

## Menjalankan aplikasi

### Prasyarat

- Go 1.21 atau versi lebih baru.
- Terminal atau command prompt.

Periksa instalasi Go:

```bash
go version
```

Clone repository dan masuk ke direktori proyek:

```bash
git clone <repository-url>
cd <repository-directory>
```

Jalankan aplikasi tanpa membuat executable:

```bash
go run .
```

Atau buat executable:

```bash
go build -o sikas .
```

Jalankan hasil build pada Linux atau macOS:

```bash
./sikas
```

Pada Windows:

```powershell
.\sikas.exe
```

## Tujuan pembelajaran

Proyek ini menerapkan materi Algoritma dan Pemrograman berikut:

- Pemodelan data menggunakan `struct`.
- Pengelolaan kumpulan data menggunakan `slice`.
- Akses dan perubahan data menggunakan pointer.
- Operasi CRUD pada data di memori.
- Pencarian data menggunakan Sequential Search dan Binary Search.
- Pengurutan data menggunakan Selection Sort dan Insertion Sort.
- Perhitungan saldo, tunggakan, dan status pembayaran.
- Validasi input dan pengelolaan alur menu CLI.

## Batasan

- Data tidak disimpan ke file atau database.
- Data kembali ke kondisi awal setelah aplikasi dihentikan dan dijalankan ulang.
- Aplikasi hanya menyediakan antarmuka terminal.
- Algoritma pencarian dan pengurutan ditulis secara langsung untuk kebutuhan pembelajaran.

## Identitas

- Nama Lengkap: `Wahid Satrio Aji`
- NIM: `109082500005`
- Program Studi: Teknik Informatika
- Kelas: S1IF-13-06
