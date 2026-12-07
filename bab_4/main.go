package main

import "fmt"

var nama string = "golang"
var usia int = 25
var status bool = true
var kota string = "Jakarta"

var a, b, c int = 1, 2, 3

var versi = "1.0.0"
	
func main() {
    fmt.Println("Nama:", nama)
    fmt.Println("Usia:", usia)
    fmt.Println("Status:", status)
	fmt.Println("Kota:", kota)

	belajar := "belajar golang"
	nilai := 90

	fmt.Printf("Belajar: %s\n", belajar)
	fmt.Printf("Nilai: %d\n", nilai)

	fmt.Println("nilai a:", a, "Nilai b:", b, "Nilai c:", c)

	var jumlah int = 10
	jumlah = 15

	fmt.Println("jumlah:", jumlah)

	fmt.Println("versi:", versi)
}
