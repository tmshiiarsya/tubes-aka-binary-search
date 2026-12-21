package main

// toLowerManual mengubah huruf kapital ASCII (A-Z) menjadi huruf kecil (a-z) secara manual tanpa library.
func toLowerManual(s string) string {
	hasil := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c = c + 32
		}
		hasil[i] = c
	}
	return string(hasil)
}

// trimSpaceManual menghapus spasi di awal dan akhir string.
func trimSpaceManual(s string) string {
	awal := 0
	akhir := len(s) - 1

	for awal <= akhir && (s[awal] == ' ' || s[awal] == '\t' || s[awal] == '\n' || s[awal] == '\r') {
		awal++
	}
	for akhir >= awal && (s[akhir] == ' ' || s[akhir] == '\t' || s[akhir] == '\n' || s[akhir] == '\r') {
		akhir--
	}

	if awal > akhir {
		return ""
	}
	return s[awal : akhir+1]
}

// BinarySearchIterative mencari nama negara secara case-insensitive pada slice terurut
// menggunakan perulangan (iteratif) dan mengembalikan indeksnya (-1 jika tidak ditemukan).
func BinarySearchIterative(data []CountryData, target string) int {
	targetBersih := toLowerManual(trimSpaceManual(target))
	if len(data) == 0 || targetBersih == "" {
		return -1
	}

	low := 0
	high := len(data) - 1

	for low <= high {
		mid := low + (high-low)/2
		midName := toLowerManual(data[mid].Name)

		if midName == targetBersih {
			return mid
		} else if midName < targetBersih {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return -1
}
