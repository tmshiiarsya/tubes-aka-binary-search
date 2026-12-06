package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// CountryData menyimpan data populasi negara yang sudah bersih
type CountryData struct {
	Code        string
	Name        string
	Populations map[string]int64 // Key: Tahun (1990..2024), Value: Jumlah Populasi
}

// Daftar tahun valid pada dataset (2025 diabaikan karena seluruhnya berisi "..")
var ValidYears = []string{
	"1990", "2000", "2016", "2017", "2018",
	"2019", "2020", "2021", "2022", "2023", "2024",
}

// LoadAndCleanDataset membaca CSV, membersihkan baris tidak valid, dan mengurutkannya (A-Z)
func LoadAndCleanDataset(filepath string) ([]CountryData, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka file CSV: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("gagal membaca isi CSV: %w", err)
	}

	var cleaned []CountryData

	// Mulai dari indeks 1 untuk melewati baris header
	for i := 1; i < len(records); i++ {
		row := records[i]
		if len(row) < 16 {
			continue
		}

		seriesCode := strings.TrimSpace(row[2])
		countryName := strings.TrimSpace(row[3])
		countryCode := strings.TrimSpace(row[4])

		// 1. Filter hanya baris data populasi valid (membuang 2 baris metadata di akhir file)
		if seriesCode != "SP.POP.TOTL" {
			continue
		}

		// 2. Buang baris "Not classified" (INX) yang seluruh nilainya ".."
		if countryCode == "INX" || strings.EqualFold(countryName, "Not classified") {
			continue
		}

		// 3. Parsing kolom populasi tahun 1990 (indeks 5) sampai 2024 (indeks 15)
		popMap := make(map[string]int64)
		for idx, year := range ValidYears {
			rawVal := strings.TrimSpace(row[5+idx])
			if rawVal == ".." || rawVal == "" {
				popMap[year] = 0
			} else {
				val, err := strconv.ParseInt(rawVal, 10, 64)
				if err != nil {
					popMap[year] = 0
				} else {
					popMap[year] = val
				}
			}
		}

		cleaned = append(cleaned, CountryData{
			Code:        countryCode,
			Name:        countryName,
			Populations: popMap,
		})
	}

	// 4. Pre-sorting leksikografis berdasarkan Country Name (A-Z)
	sort.Slice(cleaned, func(i, j int) bool {
		return strings.ToLower(cleaned[i].Name) < strings.ToLower(cleaned[j].Name)
	})

	return cleaned, nil
}

// PrintPreview menampilkan sejumlah data awal ke terminal (mirip df.head() di Python)
func PrintPreview(data []CountryData, count int) {
	if count > len(data) {
		count = len(data)
	}
	fmt.Printf("=== PREVIEW %d DATA PERTAMA (TOTAL DATA BERSIH: %d) ===\n", count, len(data))
	for i := 0; i < count; i++ {
		fmt.Printf("[%d] %s (%s) -> Populasi 2024: %d\n",
			i, data[i].Name, data[i].Code, data[i].Populations["2024"])
	}
	fmt.Println("=======================================================")
}

// GenerateInputSize menyiapkan slice dengan ukuran n tertentu untuk benchmark running time
func GenerateInputSize(baseData []CountryData, n int) []CountryData {
	if n <= len(baseData) {
		subset := make([]CountryData, n)
		copy(subset, baseData[:n])
		return subset
	}

	// Jika n > jumlah dataset asli (265), gandakan data secara sintetis namun tetap terurut
	expanded := make([]CountryData, 0, n)
	multiplier := (n / len(baseData)) + 1

	for _, item := range baseData {
		for m := 1; m <= multiplier && len(expanded) < n; m++ {
			expanded = append(expanded, CountryData{
				Code:        fmt.Sprintf("%s_%04d", item.Code, m),
				Name:        fmt.Sprintf("%s_%04d", item.Name, m),
				Populations: item.Populations,
			})
		}
	}

	// Pastikan tetap terurut leksikografis
	sort.Slice(expanded, func(i, j int) bool {
		return strings.ToLower(expanded[i].Name) < strings.ToLower(expanded[j].Name)
	})

	return expanded
}
