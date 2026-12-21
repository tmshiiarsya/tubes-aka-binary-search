package main

import (
	"strings"
	"testing"
)

func TestBinarySearchEquivalenceAllCountries(t *testing.T) {
	data, err := LoadDataset("world_population_clean.csv")
	if err != nil {
		t.Fatalf("LoadDataset gagal: %v", err)
	}
	if len(data) != 265 {
		t.Fatalf("jumlah data diharapkan 265, dapat %d", len(data))
	}

	// Uji semua 265 negara dengan variasi huruf besar/kecil dan spasi
	for expectedIdx, c := range data {
		queries := []string{
			c.Name,
			strings.ToLower(c.Name),
			strings.ToUpper(c.Name),
			"  " + c.Name + "  ",
		}
		for _, q := range queries {
			idxIter := BinarySearchIterative(data, q)
			idxRec := BinarySearchRecursive(data, q, 0, len(data)-1)
			if idxIter != expectedIdx {
				t.Fatalf("Iterative(%q) = %d, diharapkan %d", q, idxIter, expectedIdx)
			}
			if idxRec != expectedIdx {
				t.Fatalf("Recursive(%q) = %d, diharapkan %d", q, idxRec, expectedIdx)
			}
		}
	}
}

func TestBinarySearchEdgeCases(t *testing.T) {
	data, err := LoadDataset("world_population_clean.csv")
	if err != nil {
		t.Fatalf("LoadDataset gagal: %v", err)
	}

	// Target kosong / spasi / tidak ada
	for _, target := range []string{"", "   ", "ZZZ_Tidak_Ditemukan", "Wakanda"} {
		if idx := BinarySearchIterative(data, target); idx != -1 {
			t.Errorf("Iterative(%q) = %d, diharapkan -1", target, idx)
		}
		if idx := BinarySearchRecursive(data, target, 0, len(data)-1); idx != -1 {
			t.Errorf("Recursive(%q) = %d, diharapkan -1", target, idx)
		}
	}

	// Slice kosong
	var empty []CountryData
	if idx := BinarySearchIterative(empty, "Indonesia"); idx != -1 {
		t.Errorf("Iterative pada slice kosong = %d, diharapkan -1", idx)
	}
	if idx := BinarySearchRecursive(empty, "Indonesia", 0, len(empty)-1); idx != -1 {
		t.Errorf("Recursive pada slice kosong = %d, diharapkan -1", idx)
	}
}

func TestGenerateInputSize(t *testing.T) {
	data, err := LoadDataset("world_population_clean.csv")
	if err != nil {
		t.Fatalf("LoadDataset gagal: %v", err)
	}

	subset := GenerateInputSize(data, 50)
	if len(subset) != 50 {
		t.Fatalf("GenerateInputSize(50) len = %d, diharapkan 50", len(subset))
	}

	expanded := GenerateInputSize(data, 1000)
	if len(expanded) != 1000 {
		t.Fatalf("GenerateInputSize(1000) len = %d, diharapkan 1000", len(expanded))
	}
	for i := 1; i < len(expanded); i++ {
		if strings.ToLower(expanded[i-1].Name) > strings.ToLower(expanded[i].Name) {
			t.Fatalf("expanded tidak terurut pada indeks %d", i)
		}
	}
}
