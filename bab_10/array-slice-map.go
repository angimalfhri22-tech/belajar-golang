package main

import "fmt"

var angka [3]int

func main() {

	angka[0] =10
	angka[1] =20
	angka[2] =30	

	fmt.Println(angka)

	fmt.Println(angka[1])

	angka := []int{10, 20, 30}
	fmt.Println(angka[0])

	angka = append(angka, 40)
	fmt.Println(angka) 

	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]
	fmt.Println("slice:", slice)

	nilai := map[string]int{
    "Andi": 90,
    "Budi": 85,
}

fmt.Println(nilai["Andi"]) // Output: 90
fmt.Println(nilai["Budi"]) // Output: 85

// menambah data baru ke map
nilai["Citra"] = 88
fmt.Println(nilai["Citra"]) // Output: 88

// menghapus data dari map
delete(nilai, "Budi")

//cek apakah key ada

val, ok := nilai["dina"]

if ok {
	fmt.Println("ada:", val)
} else {
	fmt.Println("tidak ditemukan")
}

}

	