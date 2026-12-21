package main

import "strings"

// akan di implementasikan 2 orang
// BinarySearchIterative mencari target nama negara (case-insensitive) pada slice terurut
// menggunakan pendekatan iteratif (loop) dan mengembalikan indeksnya (-1 jika tidak ditemukan).
func BinarySearchIterative(data []CountryData, target string) int {
	low := 0
	high := len(data) - 1
	targetLower := strings.ToLower(strings.TrimSpace(target))

	for low <= high {
		mid := low + (high-low)/2
		midName := strings.ToLower(data[mid].Name)

		if midName == targetLower {
			return mid
		} else if midName < targetLower {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return -1
}
