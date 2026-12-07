package main

import "fmt"

// membuat interface
type BisaBerjalan interface {
	Jalan()
}

// struct manusia
type Manusia struct {
	Nama string
}

// struct robot
type Robot struct {
	Kode string
}

// method manusia
func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

// method robot
func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

// fungsi menerima parameter interface
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// fungsi menerima semua jenis data menggunakan interface{}
func CetakData(data interface{}) {
	fmt.Println(data)
}

func main() {

	// membuat objek manusia
	orang := Manusia{
		Nama: "Angga",
	}

	// membuat objek robot
	mesin := Robot{
		Kode: "R001",
	}

	// menggunakan interface secara langsung
	var aktivitas BisaBerjalan

	aktivitas = orang
	aktivitas.Jalan()

	aktivitas = mesin
	aktivitas.Jalan()

	// menggunakan fungsi Gerakkan
	Gerakkan(orang)
	Gerakkan(mesin)

	// contoh objek manusia dan robot lainnya
	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	Gerakkan(m)
	Gerakkan(r)

	// menggunakan fungsi CetakData
	CetakData("Belajar Golang")
	CetakData(100)
	CetakData(true)
	CetakData(orang)
	CetakData(mesin)
}