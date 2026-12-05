package main

import "fmt"

type Mahasiswa struct {
	Nama string
	Umur int
}

// 1. Value Receiver: hanya membaca data (tidak bisa mengubah data asli)
func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}

// 2. Method dengan parameter dan nilai kembalian (return)
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// 3. Value Receiver untuk mengubah data (TIDAK AKAN BEREFEK pada struct asli)
func (m Mahasiswa) UbahNamaBaru(nama string) {
	m.Nama = nama // Hanya mengubah salinan sementara
}

// 4. Pointer Receiver (*Mahasiswa) untuk mengubah data (BEREFEK pada struct asli)
func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama // Mengubah langsung ke alamat memori asli
}

func main() {
	// Contoh 1: Memanggil method Perkenalan & TahunLahir
	mhs1 := Mahasiswa{Nama: "Arini", Umur: 21}
	mhs1.Perkenalan()
	fmt.Println("Tahun lahir Arini:", mhs1.TahunLahir(2026))

	fmt.Println("----------------------------")

	// Contoh 2: Perbandingan Value Receiver vs Pointer Receiver
	mhs2 := Mahasiswa{Nama: "Fahira", Umur: 22}

	mhs2.UbahNamaBaru("Anna")
	fmt.Println("Setelah UbahNamaBaru (Value):", mhs2.Nama) // Tetap "Rudi"

	mhs2.UbahNama("Rara")
	fmt.Println("Setelah UbahNama (Pointer):", mhs2.Nama) // Berubah jadi "Santi"
}
