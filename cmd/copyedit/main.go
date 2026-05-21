package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("large_logfile.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close() // Ensure the file closes when main finishes

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		// Process each line individually without loading the whole file
		fmt.Println(scanner.Text()) 
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error during scan:", err)
	}
}
