package main

// Merapikan struktur Min-Heap secara iteratif (pakai loop for)
func rapikanHeapIteratif(data []RankItem, n int, induk int) {
	for {
		terkecil := induk    // Anggap induk paling kecil
		kiri := 2*induk + 1  // Indeks anak kiri
		kanan := 2*induk + 2 // Indeks anak kanan

		// Cek apakah anak kiri lebih kecil dari induk
		if kiri < n && data[kiri].RatingCount < data[terkecil].RatingCount {
			terkecil = kiri
		}

		// Cek apakah anak kanan lebih kecil lagi
		if kanan < n && data[kanan].RatingCount < data[terkecil].RatingCount {
			terkecil = kanan
		}

		// Jika induk sudah paling kecil, berhenti
		if terkecil == induk {
			break
		}

		// Tukar posisi induk dengan anak yang lebih kecil
		data[induk], data[terkecil] = data[terkecil], data[induk]

		// Turun ke posisi anak yang barusan ditukar
		induk = terkecil
	}
}

// Fungsi utama Heap Sort Iteratif (mengurutkan dari TERBESAR ke TERKECIL)
func heapSortIteratif(data []RankItem) {
	n := len(data)

	// 1. Susun seluruh data menjadi Min-Heap
	for i := n/2 - 1; i >= 0; i-- {
		rapikanHeapIteratif(data, n, i)
	}

	// 2. Pindahkan elemen terkecil (indeks 0) ke paling belakang satu per satu
	for i := n - 1; i > 0; i-- {
		data[0], data[i] = data[i], data[0]
		rapikanHeapIteratif(data, i, 0)
	}
}
