package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const colors = "roygbv"

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	barcodes := strings.Fields(string(data))
	total := 0
	for _, barcode := range barcodes {
		if !validBarcode(barcode) {
			log.Fatal("invalid barcode ", barcode)
		}
		total += minInstructions(barcode)
	}

	fmt.Println("part 1:", total)
	fmt.Println("part 2:", minInstructions(strings.Join(barcodes, "")))
}

func validBarcode(barcode string) bool {
	for i := 0; i < len(barcode); i++ {
		if barcode[i] != '?' && strings.IndexByte(colors, barcode[i]) < 0 {
			return false
		}
	}
	return true
}

// minInstructions is the smallest period consistent with the known colors
func minInstructions(barcode string) int {
	base := make([]byte, len(barcode))
	for period := 1; period <= len(barcode); period++ {
		if consistent(barcode, period, base) {
			return period
		}
	}
	return len(barcode)
}

func consistent(barcode string, period int, base []byte) bool {
	clear(base[:period])
	for i := 0; i < len(barcode); i++ {
		c := barcode[i]
		if c == '?' {
			continue
		}
		if base[i%period] == 0 {
			base[i%period] = c
		} else if base[i%period] != c {
			return false
		}
	}
	return true
}
