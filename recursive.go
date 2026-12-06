package main

import "strings"

// BinarySearchRecursive mencari target nama negara (case-insensitive) pada slice terurut
// menggunakan pendekatan rekursif dan mengembalikan indeksnya (-1 jika tidak ditemukan).
func BinarySearchRecursive(data []CountryData, target string, low int, high int) int {
	if low > high {
		return -1
	}

	mid := low + (high-low)/2
	midName := strings.ToLower(data[mid].Name)
	targetLower := strings.ToLower(strings.TrimSpace(target))

	if midName == targetLower {
		return mid
	} else if midName < targetLower {
		return BinarySearchRecursive(data, target, mid+1, high)
	} else {
		return BinarySearchRecursive(data, target, low, mid-1)
	}
}
