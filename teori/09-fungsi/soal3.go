package main

import "fmt"

// PSEUDOCODE:
// FUNCTION hitungTarif(jam)
//     IF jam <= 0 THEN
//         RETURN 0
//     ELSE IF jam <= 2 THEN
//         RETURN 5000
//     ELSE
//         RETURN 5000 + (jam - 2) * 3000
//     END IF
// END FUNCTION
//
// ALGORITMA UTAMA:
// INPUT jam
// tarif <- hitungTarif(jam)
// OUTPUT tarif

func hitungTarif(jam int) int {
	if jam <= 0 {
		return 0
	} else if jam <= 2 {
		return 5000
	}

	return 5000 + (jam-2)*3000
}

func main() {
	var jam int

	fmt.Scan(&jam)

	fmt.Println(hitungTarif(jam))
}