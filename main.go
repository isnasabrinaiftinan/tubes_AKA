package main

import (
	"fmt"
	"log"
)

func main() {
	namaFile := "dataset/rating.csv" 
	kolomIndex := 0          

	items, err := bacaDataset(namaFile, kolomIndex)
	if err != nil {
		log.Fatalf("gagal membaca dataset: %v", err)
	}

	fmt.Printf("Total ID unik: %d\n", len(items))
	for i := 0; i < len(items) && i < 10; i++ {
		fmt.Printf("ID: %d | RatingCount: %d\n", items[i].ID, items[i].RatingCount)
	}
}
