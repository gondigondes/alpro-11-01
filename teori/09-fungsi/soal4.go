package main

import "fmt"

// PSEUDOCODE:
// FUNCTION jumlahKuadrat(n)
//     total <- 0
//     FOR i <- 1 TO n DO
//         total <- total + i * i
//     END FOR
//     RETURN total
// END FUNCTION
//
// ALGORITMA UTAMA:
// INPUT n
// hasil <- jumlahKuadrat(n)
// OUTPUT hasil

func jumlahKuadrat(n int) int {
	total := 0

	for i := 1; i <= n; i++ {
		total += i * i
	}

	return total
}

func main() {
	var n int

	fmt.Scan(&n)

	if n < 1 {
		fmt.Println("N harus bilangan positif.")
		return
	}

	fmt.Println(jumlahKuadrat(n))
}