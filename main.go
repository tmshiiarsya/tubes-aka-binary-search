package main

import (
	"fmt"
	"log"
)

func main() {
	data, err := LoadAndCleanDataset("World Population.csv")
	if err != nil {
		log.Fatal(err)
	}

	PrintPreview(data, 5)
	fmt.Printf("Data terakhir: %s (%s)\n", data[len(data)-1].Name, data[len(data)-1].Code)
}
