package main

import "fmt"

func tentukanKuadran(x, y int) string {
	if x == 0 && y == 0 {
		return "Titik Asal"
	} else if x == 0 {
		return "Sumbu Y"
	} else if y == 0 {
		return "Sumbu X"
	} else if x > 0 && y > 0 {
		return "Kuadran I"
	} else if x < 0 && y > 0 {
		return "Kuadran II"
	} else if x < 0 && y < 0 {
		return "Kuadran III"
	}

	return "Kuadran IV"
}

func main() {
	var x, y int

	fmt.Scan(&x, &y)

	fmt.Println(tentukanKuadran(x, y))
}

// PSEUDOCODE:
// FUNCTION tentukanKuadran(x, y)
//     IF x = 0 AND y = 0 THEN
//         RETURN "Titik Asal"
//     ELSE IF x = 0 THEN
//         RETURN "Sumbu Y"
//     ELSE IF y = 0 THEN
//         RETURN "Sumbu X"
//     ELSE IF x > 0 AND y > 0 THEN
//         RETURN "Kuadran I"
//     ELSE IF x < 0 AND y > 0 THEN
//         RETURN "Kuadran II"
//     ELSE IF x < 0 AND y < 0 THEN
//         RETURN "Kuadran III"
//     ELSE
//         RETURN "Kuadran IV"
//     END IF
// END FUNCTION
//
// ALGORITMA UTAMA:
// INPUT x, y
// hasil <- tentukanKuadran(x, y)
// OUTPUT hasil