package main

import "fmt"

// PSEUDOCODE:
// FUNCTION faktorial(n)
//     hasil <- 1
//     FOR i <- 1 TO n DO
//         hasil <- hasil * i
//     END FOR
//     RETURN hasil
// END FUNCTION
//
// FUNCTION kombinasi(x, y)
//     IF x >= y THEN
//         n <- x
//         r <- y
//     ELSE
//         n <- y
//         r <- x
//     END IF
//
//     RETURN faktorial(n) /
//            (faktorial(r) * faktorial(n-r))
// END FUNCTION
//
// ALGORITMA UTAMA:
// INPUT x, y
// hasil1 <- faktorial(x)
// hasil2 <- faktorial(y)
// hasil3 <- kombinasi(x, y)
// OUTPUT hasil1, hasil2, hasil3

func faktorial(n int) int {
	hasil := 1

	for i := 1; i <= n; i++ {
		hasil *= i
	}

	return hasil
}

func kombinasi(x, y int) int {
	n := x
	r := y

	if x < y {
		n = y
		r = x
	}

	return faktorial(n) / (faktorial(r) * faktorial(n-r))
}

func main() {
	var x, y int

	fmt.Scan(&x, &y)

	if x < 0 || y < 0 {
		fmt.Println("Input harus bilangan nonnegatif.")
		return
	}

	fmt.Println(faktorial(x), faktorial(y), kombinasi(x, y))
}