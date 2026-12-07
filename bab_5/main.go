package main

import "fmt"

func main() {

	const phi = 3.14
const aplikasi = "Belajar Golang"

	fmt.Println(phi)
	fmt.Println(aplikasi)

	const angka = 10

	fmt.Println("angka:", angka)

	const umur int = 25

	fmt.Println("umur:", umur)

	const (
		satu = 1
		dua = 2
		tiga = 3
	)

	fmt.Println("satu:", satu)
	fmt.Println("dua:", dua)
	fmt.Println("tiga:", tiga)

	const(
		a = iota
		b
		c	
	)

	fmt.Println("a:", a)
	fmt.Println("b:", b)
	fmt.Println("c:", c)
}

