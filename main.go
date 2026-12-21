package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

type BenchmarkRow struct {
	N          int
	Scenario   string
	Algorithm  string
	IterTimeNs float64
	RecTimeNs  float64
}

func bacaBaris(scanner *bufio.Scanner) string {
	if !scanner.Scan() {
		return ""
	}
	return trimSpaceManual(scanner.Text())
}

func pilihAlgoritma(scanner *bufio.Scanner) string {
	fmt.Println("Pilih Algoritma:")
	fmt.Println("1. Iteratif")
	fmt.Println("2. Rekursif")
	fmt.Println("3. Keduanya")
	fmt.Print("Pilihan (1/2/3): ")

	switch bacaBaris(scanner) {
	case "1":
		return "iterative"
	case "2":
		return "recursive"
	default:
		return "both"
	}
}

func main() {
	baseData, err := LoadDataset("world_population_clean.csv")
	if err != nil {
		log.Fatal("Gagal membaca dataset:", err)
	}

	scanner := bufio.NewScanner(os.Stdin)
	const repeat = 10000 // Diulang 10.000x agar rata-rata waktunya akurat

	fmt.Println("=== Binary Search Populasi Dunia (CMD) ===")
	fmt.Printf("Dataset dimuat: %d data\n", len(baseData))

	for {
		fmt.Println("\nMenu:")
		fmt.Println("1. Cari 1 Negara")
		fmt.Println("2. Benchmark Multi-Ukuran n")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih menu (1/2/3): ")

		menu := bacaBaris(scanner)

		// 1. Pencarian 1 Negara
		if menu == "1" {
			fmt.Print("\nMasukkan nama negara: ")
			target := bacaBaris(scanner)
			algo := pilihAlgoritma(scanner)

			idx := -1
			var avgIter, avgRec float64

			if algo == "recursive" || algo == "both" {
				var idxRec int
				startRec := time.Now()
				for i := 0; i < repeat; i++ {
					idxRec = BinarySearchRecursive(baseData, target, 0, len(baseData)-1)
				}
				avgRec = float64(time.Since(startRec).Nanoseconds()) / float64(repeat)
				idx = idxRec
			}

			if algo == "iterative" || algo == "both" {
				var idxIter int
				startIter := time.Now()
				for i := 0; i < repeat; i++ {
					idxIter = BinarySearchIterative(baseData, target)
				}
				avgIter = float64(time.Since(startIter).Nanoseconds()) / float64(repeat)
				idx = idxIter
			}

			fmt.Println("\nHasil Pencarian:")
			fmt.Println("Algoritma :", algo)
			if algo == "iterative" || algo == "both" {
				fmt.Printf("Iteratif  : %.2f ns\n", avgIter)
			}
			if algo == "recursive" || algo == "both" {
				fmt.Printf("Rekursif  : %.2f ns\n", avgRec)
			}

			if idx == -1 {
				fmt.Println("Status    : Tidak ditemukan")
			} else {
				c := baseData[idx]
				fmt.Printf("Status    : Ditemukan di indeks %d (%s - %s)\n", idx, c.Name, c.Code)
				for _, thn := range Years {
					fmt.Printf("  %s : %d\n", thn, c.Populations[thn])
				}
			}

		// 2. Benchmark Multi-Ukuran n
		} else if menu == "2" {
			fmt.Println()
			algo := pilihAlgoritma(scanner)

			fmt.Print("Pilih skenario (best / worst): ")
			scenario := toLowerManual(bacaBaris(scanner))

			fmt.Print("Input customN (angka > 0, Enter jika tidak): ")
			customN, _ := strconv.Atoi(bacaBaris(scanner))

			sizes := []int{10, 50, 100, 265, 1000, 5000, 10000, 50000}
			if customN > 0 {
				sizes = append(sizes, customN)
			}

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

			fmt.Println("\nTabel Perbandingan Running Time:")
			fmt.Printf("%-10s | %-20s | %-14s | %-14s\n", "Input (n)", "Skenario", "Iteratif (ns)", "Rekursif (ns)")
			fmt.Println("-----------+----------------------+----------------+---------------")
			for _, r := range results {
				fmt.Printf("%-10d | %-20s | %-14.2f | %-14.2f\n", r.N, r.Scenario, r.IterTimeNs, r.RecTimeNs)
			}

		// 3. Keluar
		} else if menu == "3" {
			fmt.Println("Program selesai.")
			break
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
