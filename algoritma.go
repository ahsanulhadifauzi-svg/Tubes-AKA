package main

import "time" // untuk mengukur waktu eksekusi fungsi

// VARIABEL: sink — menampung hasil agar compiler tidak membuang perhitungan saat diukur.
var sink float64

// FUNGSI: PangkatIteratif — ALGORITMA ITERATIF. Menghitung r^n dengan loop biasa: n perkalian -> O(n).
func PangkatIteratif(r float64, n int) float64 {
	hasil := 1.0
	for i := 0; i < n; i++ {
		hasil *= r // hasil = hasil * r
	}
	return hasil
}

// input size = 0
// operasi dasar = di perkalian
// n =0 sigma n 1
// = n - 1 + 1
// n

// FUNGSI: PangkatRekursif — ALGORITMA REKURSIF (fast exponentiation). Menghitung r^n dengan divide & conquer:
// T(n) = T(n/2) + c -> O(log n). r^(n/2) dihitung SEKALI saja.
func PangkatRekursif(r float64, n int) float64 {
	if n == 0 {
		return 1 // basis: r^0 = 1
	} else {
		setengah := PangkatRekursif(r, n/2) // hitung r^(n/2) cukup sekali
		if n%2 == 0 {
			return setengah * setengah // n genap: (r^(n/2))^2
		} else {
			return setengah * setengah * r // n ganjil: (r^(n/2))^2 * r
		}
	}
}

// t(0) = 0 n = 0
// t(1) = 1 n= 1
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
// t(n) = 1 + log2 n = big O(log n)

// fungsi ukurWaktu digunakan untuk mengukur waktu eksekusi fungsi PangkatIteratif atau PangkatRekursif. Fungsi ini menerima parameter metode (1 untuk iteratif, 2 untuk rekursif), r (basis), dan n (eksponen). Fungsi ini akan menjalankan metode yang dipilih sebanyak beberapa kali hingga waktu eksekusi mencapai minimal 2 milidetik atau jumlah pengulangan mencapai batas tertentu. Hasil rata-rata waktu eksekusi per pemanggilan dikembalikan dalam satuan nanodetik.
// kalo metode = 1, maka panggil PangkatIteratif(r, n), kalo metode = 2, maka panggil PangkatRekursif(r, n). Hasil dari pemanggilan fungsi disimpan di variabel sink agar compiler tidak menghapus perhitungan saat diukur.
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
