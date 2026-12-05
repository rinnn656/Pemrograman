package main

import "fmt"

// 1. Fungsi tanpa parameter dan tanpa return
func sapa() {
	fmt.Println("Halo dari fungsi!")
}

// 2. Fungsi dengan satu parameter
func halo(nama string) {
	fmt.Println("Halo", nama)
}

// 3. Fungsi dengan dua parameter (penulisan tipe terpisah)
func tambah(a int, b int) {
	fmt.Println("Hasil tambah:", a+b)
}

// 4. Fungsi dengan dua parameter bertipe sama (penulisan tipe disingkat)
// Nama diubah menjadi tambahSingkat agar tidak bentrok dengan fungsi tambah di atas
func tambahSingkat(a, b int) {
	fmt.Println("Hasil tambahSingkat:", a+b)
}

// 5. Fungsi dengan satu nilai kembalian (return)
func kali(a, b int) int {
	return a * b
}

// 6. Fungsi dengan banyak nilai kembalian (multiple return values)
func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// 7. Fungsi dengan named return value
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return // otomatis mengembalikan variabel 'hasil'
}

func main() {
	// Memanggil fungsi-fungsi yang sudah didefinisikan di atas
	sapa()
	halo("Golang")
	tambah(10, 5)
	tambahSingkat(20, 30)

	hasil := kali(3, 4)
	fmt.Println("Hasil kali:", hasil) // Output: 12

	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)       // Output: 7
	fmt.Println("Perkalian:", perkalian) // Output: 10

	hasilBagi := bagi(20, 4)
	fmt.Println("Hasil bagi:", hasilBagi) // Output: 5

	// 8. Anonymous function (fungsi tanpa nama yang disimpan ke variabel)
	// Boleh dan umum ditulis langsung di dalam func main()
	f := func(nama string) {
		fmt.Println("Hai", nama)
	}
	f("Golang")
}
