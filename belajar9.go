package main

import "fmt"

func main() {
	// ==========================================
	// 1. ARRAY (Ukuran tetap / fixed size)
	// ==========================================
	var angka1 [3]int
	angka1[0] = 10
	angka1[1] = 20
	angka1[2] = 30
	fmt.Println("Array 1:", angka1)

	angka2 := [3]int{10, 20, 30}
	fmt.Println("Elemen index 1 Array 2:", angka2[1]) // Output: 20

	// ==========================================
	// 2. SLICE (Ukuran dinamis, bisa ditambah)
	// ==========================================
	angkaSlice := []int{10, 20, 30}
	fmt.Println("Elemen index 0 Slice:", angkaSlice[0]) // Output: 10

	// Menambah elemen baru ke dalam slice
	angkaSlice = append(angkaSlice, 40)
	fmt.Println("Slice setelah append:", angkaSlice) // Output: [10 20 30 40]

	// Mengiris (slicing) dari Array ke Slice
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]                    // Ambil dari index 1 sampai sebelum index 4
	fmt.Println("Hasil slicing:", slice) // Output: [2 3 4]

	// ==========================================
	// 3. MAP (Pasangan Key - Value)
	// ==========================================
	nilai := map[string]int{
		"Salsa": 90,
		"Arini": 85,
	}
	fmt.Println("Nilai Andi:", nilai["Salsa"]) // Output: 90

	// Menambah & menghapus data di map
	nilai["Citra"] = 88
	delete(nilai, "Arini")
	fmt.Println("Isi map sekarang:", nilai)

	// Mengecek apakah sebuah key ada di dalam map (Comma Ok Idiom)
	val, ok := nilai["Dina"]
	if ok {
		fmt.Println("Ada:", val)
	} else {
		fmt.Println("Tidak ditemukan") // Output: Tidak ditemukan
	}
}
