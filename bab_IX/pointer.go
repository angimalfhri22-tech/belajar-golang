package main

import "fmt"

var angka int =10
var ptr *int = &angka

func ubah(x *int) {

	*x = 100

	fmt.Println("nilai x:", *x)
}
func main() {

	fmt.Println("nilai angka:", angka)
	fmt.Println("alamat angka:", &angka)
	fmt.Println("pointer ptr:", ptr)

	fmt.Println("nilai melalui pointer:", *ptr)

	ubah(&angka)
	fmt.Println("nilai angka setelah diubah:", angka)

	angka := new(int)
	*angka = 50
	fmt.Println(*angka)

	
	
}