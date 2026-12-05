package main

import "fmt"

func main() {
	// 1. Deklarasi dengan var
	var usia int = 25
	var tinggi float32 = 175.5
	var nama string = "Golang"
	var aktif bool = true

	// 2. Deklarasi singkat (:=)
	pesan := `Halo,
Ini adalah teks dengan banyak baris.`

	// Karena variabel 'nama' sudah ada di atas, gunakan '=' (bukan ':=') untuk mengubah nilainya
	nama = "Belajar Golang"

	umur := 20
	lulus := true

	// 3. Nilai bawaan (Zero value)
	var angka int
	fmt.Println("Nilai angka:", angka) // Output: 0

	// 4. Konversi tipe data
	var x int = 10
	var y float64 = float64(x)

	// 5. Semua variabel wajib dipakai agar tidak error saat di-run
	fmt.Println("Usia:", usia)
	fmt.Println("Tinggi:", tinggi)
	fmt.Println("Nama:", nama)
	fmt.Println("Aktif:", aktif)
	fmt.Println("Pesan:", pesan)
	fmt.Println("Umur:", umur)
	fmt.Println("Lulus:", lulus)
	fmt.Println("Nilai y (float64):", y)
}
