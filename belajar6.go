package main

import "fmt"

func main() {
	// 1. Percabangan if - else if - else
	nilai := 85
	if nilai >= 90 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B") // Ini yang akan dijalankan
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	// 2. Percabangan switch
	hari := "Senin"
	switch hari {
	case "Senin":
		fmt.Println("Awal minggu") // Ini yang akan dijalankan
	case "Sabtu", "Minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")
	}

	// 3. Perulangan for standar
	fmt.Println("--- Loop standar ---")
	for i := 0; i < 5; i++ {
		fmt.Println(i) // Mencetak 0 sampai 4
	}

	// 4. Perulangan tanpa batas (infinite loop) dengan break
	fmt.Println("--- Infinite loop ---")
	for {
		fmt.Println("Terus jalan...")
		break // Langsung berhenti agar tidak looping selamanya
	}

	// 5. Perulangan for-range untuk slice/array
	angka := []int{1, 2, 3, 4}

	fmt.Println("--- Range dengan index & value ---")
	for index, value := range angka {
		fmt.Println("Index:", index, "Value:", value)
	}

	fmt.Println("--- Range hanya value (mengabaikan index) ---")
	for _, value := range angka {
		fmt.Println("Value:", value)
	}
}
