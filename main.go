package main

// tambah embed ca buat configurasi vercel
import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// untuk configurasi vercelnya ca biar bisa live aja
//
//go:embed index.html
var embeddedIndexHTML []byte

//go:embed world_population_clean.csv
var embeddedCSV []byte

// penambahan algorithm buat biar bisa milih mau gunain iteratif atau rekursif
type SearchResponse struct {
	Algorithm  string      `json:"algorithm"`
	InputSize  int         `json:"inputSize"`
	Found      bool        `json:"found"`
	Index      int         `json:"index"`
	Country    CountryData `json:"country"`
	RecTimeNs  float64     `json:"recTimeNs"`
	IterTimeNs float64     `json:"iterTimeNs"`
	Years      []string    `json:"years"`
}

// penambahan algorithm buat biar bisa milih mau gunain iteratif atau rekursif
type BenchmarkRow struct {
	N          int     `json:"n"`
	Scenario   string  `json:"scenario"`
	Algorithm  string  `json:"algorithm"`
	IterTimeNs float64 `json:"iterTimeNs"`
	RecTimeNs  float64 `json:"recTimeNs"`
}

func parseAlgorithm(raw string) (string, bool) {
	algo := strings.ToLower(strings.TrimSpace(raw))
	if algo == "" {
		return "both", true // default jika tidak diisi
	}
	switch algo {
	case "iterative", "recursive", "both":
		return algo, true
	default:
		return "", false
	}
}

// insertionSortInts mengurutkan daftar ukuran input n secara manual (tanpa library sort)
func insertionSortInts(arr []int) {
	for i := 1; i < len(arr); i++ {
		key := arr[i]
		j := i - 1
		for j >= 0 && arr[j] > key {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = key
	}
}

func containsInt(arr []int, target int) bool {
	for i := 0; i < len(arr); i++ {
		if arr[i] == target {
			return true
		}
	}
	return false
}

func main() {
	baseData, err := LoadDatasetFromBytes(embeddedCSV)
	if err != nil {
		log.Fatal("Gagal membaca dataset:", err)
	}

	// 1. Halaman Utama Website (mengirim file index.html ke browser)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		// Saat jalan di lokal pakai file langsung agar perubahan HTML langsung terlihat;
		// saat di Vercel pakai versi yang sudah di-embed di binary Go.
		if _, err := os.Stat("index.html"); err == nil {
			http.ServeFile(w, r, "index.html")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(embeddedIndexHTML)
	})

	// 1b. Daftar Negara sesuai ukuran n (untuk dropdown & autocomplete di frontend)
	http.HandleFunc("/api/countries", func(w http.ResponseWriter, r *http.Request) {
		nVal := len(baseData)
		nParam := strings.TrimSpace(r.URL.Query().Get("n"))
		if nParam != "" {
			if parsed, err := strconv.Atoi(nParam); err == nil && parsed >= 1 && parsed <= 100000 {
				nVal = parsed
			}
		}

		var names []string
		if nVal <= len(baseData) {
			names = make([]string, nVal)
			for i := 0; i < nVal; i++ {
				names[i] = baseData[i].Name
			}
		} else {
			multiplier := (nVal / len(baseData)) + 1
			for i, item := range baseData {
				if i*multiplier >= nVal {
					break
				}
				names = append(names, fmt.Sprintf("%s_0001", item.Name))
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(names)
	})

	// 2. Jalur Pencarian 1 Negara (dipanggil saat user klik tombol Cari di web)
	http.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		target := r.URL.Query().Get("target")
		algo, ok := parseAlgorithm(r.URL.Query().Get("algo"))
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Parameter algo tidak valid. Gunakan: iterative, recursive, atau both",
			})
			return
		}

		// Baca ukuran input n dari dropdown atas (default 265 = seluruh dataset asli)
		searchData := baseData
		nParam := strings.TrimSpace(r.URL.Query().Get("n"))
		if nParam != "" {
			nVal, err := strconv.Atoi(nParam)
			if err != nil || nVal < 1 || nVal > 100000 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{
					"error": "Ukuran input n harus berupa angka bulat antara 1 sampai 100000",
				})
				return
			}
			searchData = GenerateInputSize(baseData, nVal)
		}

		const repeat = 10000 // Diulang 10.000x agar rata-rata waktunya akurat
		idx := -1
		idxRec := -1
		idxIter := -1
		var avgRec, avgIter float64

		if algo == "recursive" || algo == "both" {
			startRec := time.Now()
			for i := 0; i < repeat; i++ {
				idxRec = BinarySearchRecursive(searchData, target, 0, len(searchData)-1)
			}
			avgRec = float64(time.Since(startRec).Nanoseconds()) / float64(repeat)
			idx = idxRec
		}

		if algo == "iterative" || algo == "both" {
			startIter := time.Now()
			for i := 0; i < repeat; i++ {
				idxIter = BinarySearchIterative(searchData, target)
			}
			avgIter = float64(time.Since(startIter).Nanoseconds()) / float64(repeat)
			idx = idxIter
		}

		// Cek konsistensi jika keduanya dijalankan
		if algo == "both" && idxIter != idxRec {
			log.Printf("Peringatan: hasil iteratif (%d) != rekursif (%d) untuk target %q", idxIter, idxRec, target)
		}

		resp := SearchResponse{
			Algorithm:  algo,
			InputSize:  len(searchData),
			Found:      idx != -1,
			Index:      idx,
			RecTimeNs:  avgRec,
			IterTimeNs: avgIter,
			Years:      Years,
		}
		if idx != -1 {
			resp.Country = searchData[idx]
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	// 3. Jalur Benchmark Multi-Ukuran n (dipanggil saat user klik tombol Grafik)
	http.HandleFunc("/api/benchmark", func(w http.ResponseWriter, r *http.Request) {
		scenario := r.URL.Query().Get("scenario") // "best" atau "worst"
		customN, _ := strconv.Atoi(r.URL.Query().Get("customN"))
		algo, ok := parseAlgorithm(r.URL.Query().Get("algo"))
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Parameter algo tidak valid. Gunakan: iterative, recursive, atau both",
			})
			return
		}

		sizes := []int{10, 50, 100, 265, 1000, 5000, 10000, 50000}
		if customN >= 1 && customN <= 100000 && !containsInt(sizes, customN) {
			sizes = append(sizes, customN)
			insertionSortInts(sizes)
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

			var avgIter, avgRec float64

			if algo == "iterative" || algo == "both" {
				startIter := time.Now()
				for i := 0; i < repeat; i++ {
					BinarySearchIterative(testData, target)
				}
				avgIter = float64(time.Since(startIter).Nanoseconds()) / float64(repeat)
			}

			if algo == "recursive" || algo == "both" {
				startRec := time.Now()
				for i := 0; i < repeat; i++ {
					BinarySearchRecursive(testData, target, 0, len(testData)-1)
				}
				avgRec = float64(time.Since(startRec).Nanoseconds()) / float64(repeat)
			}

			results = append(results, BenchmarkRow{
				N:          n,
				Scenario:   label,
				Algorithm:  algo,
				IterTimeNs: avgIter,
				RecTimeNs:  avgRec,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})
	// server configurasi buat cloudflare jadi jangan di apapain oke!!
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Server berjalan! Buka browser dan akses: http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
