package main

import "fmt"

// Konstanta bisa diletakkan di luar main (global)
const phi = 3.14
const aplikasi = "Belajar Golang"
const angka = 10
const umur int = 25

// Deklarasi berkelompok
const (
	satu = 1
	dua  = 2
	tiga = 3
)

// Penggunaan iota untuk urutan otomatis (0, 1, 2)
const (
	A = iota // 0
	B        // 1
	C        // 2
)

func main() {
	fmt.Println("Aplikasi:", aplikasi)
	fmt.Println("Phi:", phi)
	fmt.Println("Umur:", umur)

	// Contoh keunggulan untyped constant 'angka': bisa langsung dikali float64
	hasil := angka * phi
	fmt.Println("Hasil 10 * 3.14:", hasil)

	fmt.Println("Kelompok angka:", satu, dua, tiga)
	fmt.Println("Nilai iota A, B, C:", A, B, C)
}
