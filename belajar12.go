package main

import "fmt"

// 1. Definisi Interface (Kontrak perilaku)
type BisaBerjalan interface {
	Jalan()
}

// 2. Definisi dua Struct yang berbeda
type Manusia struct {
	Nama string
}

type Robot struct {
	Kode string
}

// 3. Implementasi method Jalan() pada masing-masing Struct
func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

// 4. Fungsi yang menerima parameter bertipe Interface
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// 5. Empty Interface (interface{}) yang bisa menerima tipe data apa saja
func CetakData(data interface{}) {
	fmt.Println("Data diterima:", data)
}

func main() {
	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	// Keduanya bisa masuk ke fungsi Gerakkan() karena sama-sama punya method Jalan()
	Gerakkan(m)
	Gerakkan(r)

	fmt.Println("----------------------------")

	// Contoh memanggil CetakData dengan berbagai tipe data berbeda
	CetakData("Teks String")
	CetakData(12345)
	CetakData(true)
	CetakData(m)
}
