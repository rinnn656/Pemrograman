package main

import "fmt"

// Variabel tingkat package (global) boleh ditaruh di luar main, asal pakai 'var'
var versi = "1.0.0"

func main() {
	// 1. Deklarasi dengan var
	var nama string = "Golang"
	var umur int = 25
	var status bool
	var kota = "Jakarta" // otomatis bertipe string

	// 2. Deklarasi singkat (:=) - wajib di dalam fungsi
	judul := "Belajar Golang"
	nilai := 90

	// 3. Deklarasi banyak variabel sekaligus (multiple variables)
	var a, b, c int = 1, 2, 3
	x, y, z := "A", "B", "C"

	// 4. Mengubah nilai variabel (reassignment) - wajib di dalam fungsi
	var jumlah int = 10
	jumlah = 15

	// 5. Menampilkan semua variabel agar tidak terjadi error 'unused variable'
	fmt.Println("Versi:", versi)
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
	fmt.Println("Status:", status) // Output: false
	fmt.Println("Kota:", kota)
	fmt.Println("Judul:", judul)
	fmt.Println("Nilai:", nilai)
	fmt.Println("Angka a, b, c:", a, b, c)
	fmt.Println("Huruf x, y, z:", x, y, z)
	fmt.Println("Jumlah akhir:", jumlah) // Output: 15
}
