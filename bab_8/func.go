package main

import "fmt"

func sapa() {
	fmt.Println("Hallo, selamat datang di bab VIII")
}

func halo(angga string) {
	fmt.Println("halo", angga)
}

func tambah(a int, b int) {
	fmt.Println("hasil:", a+b)
}

func kali(a, b int) int {
	return a * b
}

func hitung(a, b int) (int, int) {
return a + b, a * b
}
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {

		sapa()

		halo("angga imam alfahri")

		tambah(90, 20)

		fmt.Println("hasil perkalian:", kali(9, 20))

		jumlah, perkalian := hitung(10, 23)
		fmt.Println("jumlah:", jumlah)
		fmt.Println("perkalian:", perkalian)

		fmt.Println("hasil pembagian:" , bagi(100, 15))

		f := func(nama string) {
			fmt.Println("hai", nama)
		}
		f("angga imam alfahri")

	}
