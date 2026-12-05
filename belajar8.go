package main

import "fmt"

// 1. Pass by Value: hanya menerima salinan nilai, variabel asli tidak berubah
func ubahTanpaPointer(x int) {
	x = 100
}

// 2. Pass by Reference (Pointer): menerima alamat memori, variabel asli ikut berubah
func ubahDenganPointer(x *int) {
	*x = 100
}

func main() {
	// Bagian 1: Dasar Pointer (& dan *)
	var angka int = 10
	var ptr *int = &angka // ptr menyimpan alamat memori dari 'angka'

	fmt.Println("Nilai angka:", angka)          // Output: 10
	fmt.Println("Alamat angka:", &angka)        // Output: 0xc000... (alamat hex)
	fmt.Println("Pointer ptr:", ptr)            // Output: 0xc000... (sama dengan &angka)
	fmt.Println("Nilai melalui pointer:", *ptr) // Output: 10 (dereferencing)

	fmt.Println("----------------------------")

	// Bagian 2: Perbandingan fungsi tanpa pointer vs dengan pointer
	a := 10
	ubahTanpaPointer(a)
	fmt.Println("Setelah ubahTanpaPointer:", a) // Output: Tetap 10

	ubahDenganPointer(&a)                        // Mengirim alamat memori 'a' menggunakan '&'
	fmt.Println("Setelah ubahDenganPointer:", a) // Output: Berubah jadi 100

	fmt.Println("----------------------------")

	// Bagian 3: Membuat pointer baru dengan fungsi new()
	angkaBaru := new(int) // Otomatis mengalokasikan memori bertipe int (nilai awal 0)
	*angkaBaru = 50       // Mengisi nilai ke alamat memori tersebut
	fmt.Println("Nilai dari new(int):", *angkaBaru) // Output: 50
}
