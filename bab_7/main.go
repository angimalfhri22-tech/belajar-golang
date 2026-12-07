package main

import "fmt"

func main () {
	
	nilai := 80

	if nilai >= 90 {
		fmt.Println("a")
	} 	else if nilai >= 80 {
		fmt.Println("b")
	}	else {
		fmt.Println("nilai c atau di bawahnya")
	}

	hari := "senin"

	switch hari {
	case "senin":
		fmt.Println("awal minggu")
	case "sabtu", "minggu":
		fmt.Println("weakend!")
	default:
		fmt.Println("hari biasa")
	}

	for i := 0; i < 5; i++ {
		fmt.Println("i")
	}

	for {
		fmt.Println("terus jalan...")
		break // kelauar dari loop
	}

	angka := []int{1, 2, 3, 4, 5}


	for index, value := range angka{
		fmt.Println(index,value)
	}
}