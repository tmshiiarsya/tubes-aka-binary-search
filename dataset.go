package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type CountryData struct {
	Name        string           `json:"name"`
	Code        string           `json:"code"`
	Populations map[string]int64 `json:"populations"`
}

var Years = []string{
	"1990", "2000", "2016", "2017", "2018",
	"2019", "2020", "2021", "2022", "2023", "2024",
}

// LoadDataset : membaca file CSV yang sudah bersih ke dalam slice CountryData
func LoadDataset(filepath string) ([]CountryData, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return parseDataset(file)
}

// LoadDatasetFromBytes : membaca CSV dari memori (dipakai untuk go:embed saat deploy di Vercel)
func LoadDatasetFromBytes(raw []byte) ([]CountryData, error) {
	return parseDataset(bytes.NewReader(raw))
}

func parseDataset(r io.Reader) ([]CountryData, error) {
	rows, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}

	var data []CountryData
	for i := 1; i < len(rows); i++ {
		pop := make(map[string]int64)
		for idx, year := range Years {
			angka, _ := strconv.ParseInt(rows[i][2+idx], 10, 64)
			pop[year] = angka
		}

		data = append(data, CountryData{
			Name:        rows[i][0],
			Code:        rows[i][1],
			Populations: pop,
		})
	}

	return data, nil
}

// GenerateInputSize : menyiapkan slice ukuran n (10 sampai puluhan ribu) untuk uji grafik
func GenerateInputSize(baseData []CountryData, n int) []CountryData {
	if n <= len(baseData) {
		subset := make([]CountryData, n)
		copy(subset, baseData[:n])
		return subset
	}

	expanded := make([]CountryData, 0, n)
	multiplier := (n / len(baseData)) + 1

	for _, item := range baseData {
		for m := 1; m <= multiplier && len(expanded) < n; m++ {
			expanded = append(expanded, CountryData{
				Name:        fmt.Sprintf("%s_%04d", item.Name, m),
				Code:        fmt.Sprintf("%s_%04d", item.Code, m),
				Populations: item.Populations,
			})
		}
	}

	sort.Slice(expanded, func(i, j int) bool {
		return strings.ToLower(expanded[i].Name) < strings.ToLower(expanded[j].Name)
	})

	return expanded
}
