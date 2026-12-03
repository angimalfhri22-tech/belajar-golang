package main

import "fmt"

var usia int = 25

var tinggi float32 = 175.5

var nama string = "golang"

var aktif bool = true

var angka int

var x int = 10
var y float64 = float64(x)


func main() {
	fmt.Println("usia:", usia)
	fmt.Println("tinggi:", tinggi)
	fmt.Printf("nama: %s\n", nama)
	fmt.Printf("aktif: %t\n", aktif)
	pesan := `Halo,
Ini adalah teks
dengan banyak baris.`
	fmt.Println(pesan)
	nama := "Belajar Golang"
umur := 20
lulus := true

fmt.Printf("nama: %s\n", nama)
fmt.Printf("umur: %d\n", umur)
fmt.Printf("lulus: %t\n", lulus)
fmt.Printf("angka: %d\n", 10)
fmt.Printf("x: %d\n", x)
fmt.Printf("y: %f\n", y)
}