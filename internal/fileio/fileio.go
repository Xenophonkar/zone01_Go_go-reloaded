package fileio

import (
	"bufio"
	"os"
)

// ReadLines ανοίγει το αρχείο και στέλνει κάθε γραμμή σε ένα channel
func ReadLines(filename string) (<-chan string, <-chan error) {
	lines := make(chan string)
	errChan := make(chan error, 1)

	go func() {
		defer close(lines)
		defer close(errChan)

		file, err := os.Open(filename)
		if err != nil {
			errChan <- err
			return
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lines <- scanner.Text()
		}

		if err := scanner.Err(); err != nil {
			errChan <- err
		}
	}()

	return lines, errChan
}

// WriteLines παίρνει γραμμές από ένα channel και τις γράφει στο αρχείο εξόδου
func WriteLines(filename string, lines <-chan string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	firstLine := true

	for line := range lines {
		if !firstLine {
			if _, err := writer.WriteString("\n"); err != nil {
				return err
			}
		}
		firstLine = false

		if _, err := writer.WriteString(line); err != nil {
			return err
		}
	}

	return writer.Flush()
}
