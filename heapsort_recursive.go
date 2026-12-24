package main

// Merapikan posisi pohon (Min-Heap) secara rekursif (memanggil dirinya sendiri)
func rapikanHeapRekursif(data []RankItem, n int, induk int) {
	terkecil := induk    // Anggap induk paling kecil
	kiri := 2*induk + 1  // Indeks anak kiri
	kanan := 2*induk + 2 // Indeks anak kanan

	// Cek apakah anak kiri ada dan jumlah ratingnya lebih kecil dari induk
	if kiri < n && data[kiri].RatingCount < data[terkecil].RatingCount {
		terkecil = kiri
	}

	// Cek apakah anak kanan ada dan jumlah ratingnya lebih kecil lagi
	if kanan < n && data[kanan].RatingCount < data[terkecil].RatingCount {
		terkecil = kanan
	}

	// Kalau ada anak yang lebih kecil dari induk, tukar lalu panggil lagi ke bawah
	if terkecil != induk {
		data[induk], data[terkecil] = data[terkecil], data[induk]
		rapikanHeapRekursif(data, n, terkecil)
	}
}

// Fungsi utama Heap Sort Rekursif (mengurutkan dari TERBESAR ke TERKECIL)
func heapSortRekursif(data []RankItem) {
	n := len(data)

	// 1. Susun seluruh data menjadi Min-Heap
	for i := n/2 - 1; i >= 0; i-- {
		rapikanHeapRekursif(data, n, i)
	}

	// 2. Pindahkan elemen terkecil (indeks 0) ke paling belakang satu per satu
	for i := n - 1; i > 0; i-- {
		data[0], data[i] = data[i], data[0]
		rapikanHeapRekursif(data, i, 0)
	}
}
