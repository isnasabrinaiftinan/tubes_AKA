package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

type RankItem struct {
	ID          int
	RatingCount int
}

func bacaDataset(namaFile string, kolomIndex int) ([]RankItem, error) {
	if kolomIndex < 0 {
		return nil, fmt.Errorf("kolomIndex tidak boleh negatif: %d", kolomIndex)
	}

	file, err := os.Open(namaFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Lewati baris header jika ada
	if _, err := reader.Read(); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	hitung := make(map[int]int)
	for {
		baris, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if kolomIndex >= len(baris) {
			continue
		}

		id, err := strconv.Atoi(baris[kolomIndex])
		if err != nil {
			continue
		}
		hitung[id]++
	}

	hasil := make([]RankItem, 0, len(hitung))
	for id, total := range hitung {
		hasil = append(hasil, RankItem{ID: id, RatingCount: total})
	}
	return hasil, nil
}
