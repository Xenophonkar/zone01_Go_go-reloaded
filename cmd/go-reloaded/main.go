package main

import (
	"fmt"
	"os"

	"go-reloaded/internal/fileio"
	"go-reloaded/internal/transform"
	//"go-reloaded/internal/transform"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run ./cmd/go-reloaded input.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// 1. Κλήση της 1ης συνάρτησης (Άνοιγμα & Διάβασμα)
	inLines, readErr := fileio.ReadLines(inputFile)

	// 2. Κανάλι για τις επεξεργασμένες γραμμές
	outLines := make(chan string)
	/*
		go func() {
			defer close(outLines)
			for line := range inLines {
				outLines <- line
			}
		}()
	*/
	// Επεξεργασία κάθε γραμμής καθώς έρχεται
	go func() {
		defer close(outLines)
		for line := range inLines {
			modified := transform.Process(line)
			outLines <- modified
		}
	}()

	// 3. Κλήση της 2ης συνάρτησης (Άνοιγμα & Εγγραφή)
	if err := fileio.WriteLines(outputFile, outLines); err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	// Έλεγχος αν υπήρξε σφάλμα κατά το διάβασμα
	if err := <-readErr; err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
}
