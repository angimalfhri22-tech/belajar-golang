
package main

import "fmt"

// struktur mahasiswa
type mahasiswa struct {
    nama  string
    umur  int
    aktif bool
}

// struktur alamat
type alamat struct {
    kota  string
    jalan string
}

// struct dalam struct
type Mahasiswa struct {
    Nama   string
    Umur   int
    Alamat alamat
}

func main() {

    // membuat struct literal
    mhs := mahasiswa{
        nama:  "angga imam alfahri",
        umur:  18,
        aktif: true,
    }

    // membuat variabel dari struct
    var mhs1 mahasiswa
    mhs1.nama = "juned"
    mhs1.umur = 20
    mhs1.aktif = true

    // struct literal langsung isi
    mhs2 := mahasiswa{
        nama:  "Ani",
        umur:  22,
        aktif: false,
    }

    // menampilkan data
    fmt.Println(mhs)
    fmt.Println(mhs1)
    fmt.Println(mhs2)

    // akses field
    fmt.Println("Nama:", mhs2.nama)
    fmt.Println("Umur:", mhs2.umur)

    // membuat struct dalam struct
    mhs3 := Mahasiswa{
        Nama: "Citra",
        Umur: 21,
        Alamat: alamat{
            kota:  "Bandung",
            jalan: "Jl. Merdeka",
        },
    }

    // mengakses field struct di dalam struct
    fmt.Println("Nama:", mhs3.Nama)
    fmt.Println("Umur:", mhs3.Umur)
    fmt.Println("Kota:", mhs3.Alamat.kota)
    fmt.Println("Jalan:", mhs3.Alamat.jalan)
}
