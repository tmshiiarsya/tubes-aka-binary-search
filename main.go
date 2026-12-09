package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

type SearchResponse struct {
	Found      bool        `json:"found"`
	Index      int         `json:"index"`
	Country    CountryData `json:"country"`
	RecTimeNs  float64     `json:"recTimeNs"`
	IterTimeNs float64     `json:"iterTimeNs"`
	Years      []string    `json:"years"`
}

type BenchmarkRow struct {
	N          int     `json:"n"`
	Scenario   string  `json:"scenario"`
	IterTimeNs float64 `json:"iterTimeNs"`
	RecTimeNs  float64 `json:"recTimeNs"`
}

func main() {
	baseData, err := LoadDataset("world_population_clean.csv")
	if err != nil {
		log.Fatal("Gagal membaca dataset:", err)
	}

	// 1. Halaman Utama Website (mengirim file index.html ke browser)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	// 2. Jalur Pencarian 1 Negara (dipanggil saat user klik tombol Cari di web)
	http.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		target := r.URL.Query().Get("target")
		const repeat = 10000 // Diulang 10.000x agar rata-rata waktunya akurat

		var idxRec, idxIter int

		startRec := time.Now()
		for i := 0; i < repeat; i++ {
			idxRec = BinarySearchRecursive(baseData, target, 0, len(baseData)-1)
		}
		avgRec := float64(time.Since(startRec).Nanoseconds()) / float64(repeat)

		startIter := time.Now()
		for i := 0; i < repeat; i++ {
			idxIter = BinarySearchIterative(baseData, target)
		}
		avgIter := float64(time.Since(startIter).Nanoseconds()) / float64(repeat)

		_ = idxIter
		resp := SearchResponse{
			Found:      idxRec != -1,
			Index:      idxRec,
			RecTimeNs:  avgRec,
			IterTimeNs: avgIter,
			Years:      Years,
		}
		if idxRec != -1 {
			resp.Country = baseData[idxRec]
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	// 3. Jalur Benchmark Multi-Ukuran n (dipanggil saat user klik tombol Grafik)
	http.HandleFunc("/api/benchmark", func(w http.ResponseWriter, r *http.Request) {
		scenario := r.URL.Query().Get("scenario") // "best" atau "worst"
		customN, _ := strconv.Atoi(r.URL.Query().Get("customN"))

		sizes := []int{10, 50, 100, 265, 1000, 5000, 10000, 50000}
		if customN > 0 {
			sizes = append(sizes, customN)
		}

		const repeat = 10000
		var results []BenchmarkRow

		for _, n := range sizes {
			testData := GenerateInputSize(baseData, n)
			var target, label string

			if scenario == "best" {
				mid := (len(testData) - 1) / 2
				target = testData[mid].Name
				label = "Best-Case O(1)"
			} else {
				target = "ZZZ_Tidak_Ditemukan"
				label = "Worst-Case O(log n)"
			}

			startIter := time.Now()
			for i := 0; i < repeat; i++ {
				BinarySearchIterative(testData, target)
			}
			avgIter := float64(time.Since(startIter).Nanoseconds()) / float64(repeat)

			startRec := time.Now()
			for i := 0; i < repeat; i++ {
				BinarySearchRecursive(testData, target, 0, len(testData)-1)
			}
			avgRec := float64(time.Since(startRec).Nanoseconds()) / float64(repeat)

			results = append(results, BenchmarkRow{
				N:          n,
				Scenario:   label,
				IterTimeNs: avgIter,
				RecTimeNs:  avgRec,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	fmt.Println("Server berjalan! Buka browser dan akses: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
