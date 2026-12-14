package main

import (
	_ "embed"       // untuk menggunakan directive //go:embed agar file index.html dapat di-embed ke dalam binary Go
	"encoding/json" // untuk mengubah struct Go menjadi JSON
	"fmt"           // untuk format string
	"log"           // untuk mencetak log ke terminal
	"net/http"      // untuk menjalankan server HTTP
	"strconv"       // untuk mengubah string menjadi angka
)

//go:embed index.html
var halaman []byte

// TIPE: Titik — satu titik hasil ukur (n, waktu iteratif ns, waktu rekursif ns)
type Titik struct {
	N        int     `json:"n"`        // ukuran input n
	Iteratif float64 `json:"iteratif"` // untuk iteratif, waktu rata-rata pemanggilan fungsi PangkatIteratif (nanodetik)
	Rekursif float64 `json:"rekursif"` // untuk rekursif, waktu rata-rata pemanggilan fungsi PangkatRekursif (nanodetik)
}

// TIPE: Respons — isi JSON yang dikirim ke frontend
type Respons struct {
	Metode   string  `json:"metode"`   // metode yang digunakan: iteratif, rekursif, atau keduanya
	Proyeksi string  `json:"proyeksi"` // proyeksi N(t) = N0 * r^t untuk t = n akhir
	Titik    []Titik `json:"titik"`    // array dari titik hasil ukur
}

type Dasar struct {
	N0            float64 `json:"n0"`
	R             float64 `json:"r"`
	RataLamaRawat float64 `json:"rataLamaRawat"`
	Sumber        string  `json:"sumber"`
}

// FUNGSI: ukurTitik — mengukur waktu iteratif dan/atau rekursif (sesuai metode) untuk satu ukuran input n
func ukurTitik(metode string, r float64, n int) Titik {
	t := Titik{N: n}          // Titik digunakan untuk menyimpan hasil ukur untuk satu ukuran input n
	if metode != "rekursif" { // jika metode bukan rekursif, maka ukur waktu iteratif
		t.Iteratif = ukurWaktu(1, r, n) // ukurWaktu adalah fungsi yang mengukur waktu eksekusi fungsi PangkatIteratif dengan parameter r dan n
	}
	if metode != "iteratif" { // jika metode bukan iteratif, maka ukur waktu rekursif
		t.Rekursif = ukurWaktu(2, r, n)
	}
	return t // mengembalikan Titik yang berisi ukuran input n dan waktu eksekusi iteratif/rekursif
}

func handleDasar(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Dasar{N0: N0(), R: R(), RataLamaRawat: RataLamaRawat, Sumber: Sumber})
}

// fungsi handlebenchark digunakan untuk menangani permintaan HTTP ke endpoint /api/benchmark. Fungsi ini membaca parameter dari query string, mengukur waktu eksekusi fungsi PangkatIteratif dan PangkatRekursif
// untuk tiap ukuran input n, lalu mengirim hasilnya sebagai JSON.
func handleBenchmark(w http.ResponseWriter, req *http.Request) {
	q := req.URL.Query()                          // mengambil query string dari URL
	r, e1 := strconv.ParseFloat(q.Get("r"), 64)   // mengubah string menjadi float64 dan untuk mengukur waktu eksekusi fungsi PangkatIteratif dan PangkatRekursif
	n0, e2 := strconv.ParseFloat(q.Get("n0"), 64) // mengubah string menjadi float64 dan untuk menentukan nilai awal dari proyeksi N(t) = N0 * r^t
	awal, e3 := strconv.Atoi(q.Get("awal"))       // mengubah string menjadi int dan untuk menentukan batas awal ukuran input n
	akhir, e4 := strconv.Atoi(q.Get("akhir"))     // mengubah string menjadi int dan untuk menentukan batas akhir ukuran input n
	langkah, e5 := strconv.Atoi(q.Get("langkah")) // mengubah string menjadi int dan untuk menentukan langkah kenaikan ukuran input n
	metode := q.Get("metode")                     // digunakan

	// input dianggap valid bila semua angka terbaca dan berada dalam batas
	valid := e1 == nil && e2 == nil && e3 == nil && e4 == nil && e5 == nil &&
		awal >= 1 && akhir >= awal && langkah >= 1 && akhir <= 1000000 &&
		(akhir-awal)/langkah <= 500 // jika semua angka telah terbaca dan berada dalam batas, maka input dianggap valid

	if !valid { // jika data yang diterima tidak valid, maka kirimkan pesan error ke client
		http.Error(w, "Input tidak valid: n awal >= 1, n akhir <= 1.000.000, maksimum 500 titik.", http.StatusBadRequest)
	} else { // jika data yang diterima valid, maka lakukan pengukuran waktu eksekusi fungsi PangkatIteratif dan PangkatRekursif untuk tiap ukuran input n
		hasil := Respons{Metode: metode}
		for n := awal; n < akhir; n += langkah { // semua n dari awal sampai sebelum akhir
			hasil.Titik = append(hasil.Titik, ukurTitik(metode, r, n)) // ukurTitik adalah fungsi yang mengukur waktu eksekusi fungsi PangkatIteratif dan PangkatRekursif untuk satu ukuran input n
		}
		hasil.Titik = append(hasil.Titik, ukurTitik(metode, r, akhir)) // n akhir selalu ikut diukur, tepat satu kali

		// Proyeksi N(t) = N0 * r^t untuk t = n akhir
		hasil.Proyeksi = fmt.Sprintf("%.4g", n0*PangkatRekursif(r, akhir)) // PangkatRekursif adalah fungsi yang menghitung r^n dengan metode rekursif (fast exponentiation)

		w.Header().Set("Content-Type", "application/json") // mengatur header Content-Type menjadi application/json agar client tahu bahwa data yang dikirim adalah JSON
		json.NewEncoder(w).Encode(hasil)                   // mengubah struct Respons menjadi JSON dan mengirimkannya ke client
	}
}

// FUNGSI: main — TITIK MASUK PROGRAM. Menyajikan index.html di "/" dan menjalankan server di :8080.
func main() {
	// FUNGSI (handler): melayani halaman utama index.html
	http.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) { // http.HandleFunc adalah fungsi untuk menangani permintaan HTTP di Go. "/" adalah path yang ditangani, dan fungsi anonimus berikutnya adalah handler yang akan dijalankan ketika ada permintaan ke path tersebut.
		if req.URL.Path != "/" { // jika path bukan "/", maka kirim 404 Not Found
			http.NotFound(w, req) // digunakan untuk mengirimkan respons 404 Not Found ke client jika path yang diminta tidak ditemukan.
		} else {
			w.Header().Set("Content-Type", "text/html; charset=utf-8") // mengatur header Content-Type menjadi text/html agar browser tahu bahwa data yang dikirim adalah HTML
			w.Write(halaman)                                           // menulis halaman index.html ke response writer agar dikirim ke client
		}
	})
	http.HandleFunc("/api/benchmark", handleBenchmark) // http.HandleFunc adalah fungsi untuk menangani permintaan HTTP di Go. "/api/benchmark" adalah path yang ditangani, dan handleBenchmark adalah handler yang akan dijalankan ketika ada permintaan ke path tersebut.
	http.HandleFunc("/api/dasar", handleDasar)
	
	log.Println("Buka http://localhost:8080")    // mencetak pesan ke terminal agar user tahu alamat server yang dijalankan.
	log.Fatal(http.ListenAndServe(":8080", nil)) // digunakan untuk menjalankan server HTTP di port 8080. Jika terjadi error saat menjalankan server, log.Fatal akan mencetak pesan error dan menghentikan program.
}
