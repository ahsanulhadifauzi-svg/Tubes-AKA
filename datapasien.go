// Sumber : Healthcare Dataset, Kaggle, diunggah oleh Prasad Patil
//
//	https://www.kaggle.com/datasets/prasad22/healthcare-dataset
//
// Catatan: dataset ini SINTETIS (data buatan, bukan data pasien asli).
// Isi    : jumlah admisi per bulan (dikelompokkan dari kolom Date of Admission), rata-rata lama rawat
//
//	(Discharge Date - Date of Admission), dan proporsi pasien tiap obat (kolom Medication).
//	Dihitung dari berkas healthcare_dataset.csv yang berisi 55.500 baris.
package main

import "math"

// KONSTANTA: ringkasan dataset
const (
	Sumber        = "Healthcare Dataset, Kaggle (Prasad Patil), dataset sintetis"
	JumlahBaris   = 55500
	RataLamaRawat = 15.51 // hari
)

// VARIABEL: ProporsiObat — bagian pasien yang memakai tiap obat (jumlah seluruhnya 1)
var ProporsiObat = map[string]float64{
	"Aspirin":     0.1999,
	"Ibuprofen":   0.2005,
	"Lipitor":     0.2007,
	"Paracetamol": 0.1995,
	"Penicillin":  0.1994,
}

// VARIABEL: Bulanan — jumlah pasien yang masuk per bulan, urut dari bulan paling lama ke terbaru.
// Indeks 0 = Mei 2019, indeks 60 = Mei 2024 (61 bulan berurutan, tidak ada bulan yang terlewat).
var Bulanan = []int{
	686, 907, 957, 1001, 936, 1013, 959, 928, 950, 881,
	937, 924, 978, 935, 1007, 1014, 904, 962, 904, 889,
	933, 837, 969, 870, 903, 926, 978, 894, 867, 893,
	908, 953, 969, 777, 938, 880, 892, 970, 951, 955,
	919, 912, 896, 958, 931, 880, 922, 898, 927, 961,
	919, 968, 920, 898, 881, 921, 909, 880, 906, 946,
	213,
}

// FUNGSI: dipakai — bulan yang dipakai untuk estimasi: semua bulan kecuali bulan pertama dan terakhir
// (kemungkinan belum lengkap), selama data minimal 4 bulan
func dipakai() []int {
	if len(Bulanan) >= 4 {
		return Bulanan[1 : len(Bulanan)-1]
	}
	return Bulanan
}

// FUNGSI: N0 — jumlah pasien per bulan pada bulan terakhir yang dipakai (nilai awal model N(t) = N0 · r^t)
func N0() float64 {
	b := dipakai()
	return float64(b[len(b)-1])
}

// FUNGSI: R — faktor pertumbuhan rata-rata per bulan: (pasien bulan akhir / pasien bulan awal) dipangkatkan 1/(jumlah bulan − 1)
func R() float64 {
	b := dipakai()
	awal, akhir := float64(b[0]), float64(b[len(b)-1])
	return math.Pow(akhir/awal, 1/float64(len(b)-1))
}
