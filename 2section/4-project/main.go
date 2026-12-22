package main

import (
	"fmt"
	"strings"
)

var salesInventory = map[string]float64{
	"Mug":    10.00,
	"Tshirt": 25.99,
	"Tape":   2.00,
}

func calculateSalePrice(itemCode string) (float64, bool) {
	basePrice, found := salesInventory[itemCode]
	if !found {
		if before, ok := strings.CutSuffix(itemCode, "_SALE"); ok {
			if nbasePrice, nfound := salesInventory[before]; nfound {
				return nbasePrice, true
			}
		}
		return 0.0, found
	}

	return basePrice, found
}

func main() {
	fmt.Println(calculateSalePrice("Tape_SALE"))
}
