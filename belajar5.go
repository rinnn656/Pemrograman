package main

import "fmt"

func main() {
	// 1. Operator Aritmatika
	a := 10
	b := 3
	fmt.Println("Penjumlahan (10 + 3):", a+b) // Output: 13
	fmt.Println("Sisa bagi (10 % 3):", a%b)   // Output: 1

	// 2. Operator Perbandingan (menghasilkan bool: true/false)
	x := 5
	y := 7
	fmt.Println("Apakah 5 < 7?", x < y)   // Output: true
	fmt.Println("Apakah 5 == 7?", x == y) // Output: false

	// 3. Operator Logika (khusus tipe data bool)
	// Nama variabel diubah menjadi p dan q agar tidak bentrok dengan a dan b di atas
	p := true
	q := false
	fmt.Println("Logika AND (p && q):", p && q) // Output: false
	fmt.Println("Logika OR (p || q):", p || q)  // Output: true
	fmt.Println("Logika NOT (!p):", !p)         // Output: false
}
