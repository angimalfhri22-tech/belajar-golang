
package main

import "fmt"

// membuat struct
type Mahasiswa struct {
    Nama string
    Umur int
}

// method perkenalan
func (m Mahasiswa) Perkenalan() {
    fmt.Println("Nama:", m.Nama)
    fmt.Println("Umur:", m.Umur)
}

// method tahun lahir
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
    return tahunSekarang - m.Umur
}

// method mengubah nama baru
func (m *Mahasiswa) UbahNamaBaru(nama string) {
    m.Nama = nama
}

// method mengubah nama
func (m *Mahasiswa) UbahNama(nama string) {
    m.Nama = nama
}

func main() {

    // objek mahasiswa pertama
    mhs := Mahasiswa{
        Nama: "Angga Imam Alfahri",
        Umur: 18,
    }

    // objek mahasiswa kedua
    mhs2 := Mahasiswa{
        Nama: "Adit",
        Umur: 21,
    }

    // memanggil method perkenalan
    mhs.Perkenalan()
    mhs2.Perkenalan()

    // memanggil method tahun lahir
    fmt.Println("Tahun lahir:", mhs.TahunLahir(2026))
    fmt.Println("Tahun lahir:", mhs2.TahunLahir(2026))

    // mengubah nama mahasiswa
    mhs.UbahNamaBaru("Angga Baru")
    fmt.Println("Nama baru:", mhs.Nama)

    // mengubah nama lagi
    mhs.UbahNama("Angga Alfahri")
    fmt.Println("Nama setelah diubah:", mhs.Nama)

    // contoh perubahan nama Rudi menjadi Santi
    mhs3 := Mahasiswa{
        Nama: "Rudi",
        Umur: 22,
    }

    mhs3.UbahNama("Santi")
    fmt.Println(mhs3.Nama)
}
