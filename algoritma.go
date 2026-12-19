package main

import "time" // untuk mengukur waktu eksekusi fungsi

var sink float64

func PangkatIteratif(r float64, n int) float64 {
	var i int
	hasil := 1.0
	for i = 0; i < n; i++ {
		hasil *= r // akan terjadi perulangan sebanyak n kali, sehingga hasil akhir adalah r^n
	}
	return hasil
}

// input size = n
// operasi dasar = di perkalian
// n =0 sigma n 1
// = n - 1 + 1
// n

func PangkatRekursif(r float64, n int) float64 {
	var hasil float64
	if n == 0 {
		return 1
	} else {
		setengah := PangkatRekursif(r, n/2) // (2^10) = (2^5)^2
		hasil = setengah * setengah
		if n%2 == 1 { // jika n ganjil, maka hasil = setengah * setengah * r sebagai contoh, 2^5 = 2^2 * 2^2 * 2
			hasil *= r
		}
	}
	return hasil
}

// t(0) = 0  = 0
// t(1) = 1 = 1
// t(n) = t(n/2) + 1 n>1   n = 2^k k = log2 n
// t(2^k) = t(2^k/2) + 1
// t(2^k) = t(2^(k-1)) + 1
// t(k) = t(k-1) + 1
// t(k) - t(k-1) = 1
// (r-1)(r-1) = 0
// t(2^k) = c1 + c2 . k
// t(n)= c1 + c2 log2 n
// t(1) = c1 + c2 * 0 = 1
// c1 = 1
// t(2) = c1 + c2 log2 2 = 2
// t(2) = 1 + c2 * 1 = 2
// c2 = 1
// t(n) = 1 + log2 n = big O(log2 n)

func ukurWaktu(metode int, r float64, n int) float64 {
	ulang := 1
	for {
		var s float64
		mulai := time.Now() // untuk mencatat waktu mulai eksekusi fungsi
		for i := 0; i < ulang; i++ {
			if metode == 1 {
				s = PangkatIteratif(r, n)
			} else {
				s = PangkatRekursif(r, n)
			}
		}
		d := time.Since(mulai)                         // untuk menghitung durasi waktu eksekusi fungsi
		sink = s                                       // menyimpan hasil agar compiler tidak menghapus perhitungan saat diukur
		if d >= 2*time.Millisecond || ulang >= 1<<24 { // jika durasi eksekusi fungsi sudah lebih dari 2 milidetik atau jumlah pengulangan sudah mencapai batas tertentu, maka keluar dari loop
			return float64(d.Nanoseconds()) / float64(ulang) // rata-rata nanodetik per pemanggilan
		}
		ulang *= 4
	}
}
