package main

import (
	"fmt"
)

type eel int
type jebb_24 string

const NMAX = 100

type Produk struct {
	ID       jebb_24
	Nama     jebb_24
	Kategori jebb_24
	Ukuran   jebb_24
	Warna    jebb_24
	Harga    eel
	Stok     eel
	Terjual  eel
}

type arrProduk [NMAX]Produk

var dataProduk arrProduk
var nProduk eel = 0

func main() {
	var pilihan int
	for {
		fmt.Println("\n=== MENU SIFASHION ===")
		fmt.Println("1. Tambah Produk")
		fmt.Println("2. Tampilkan Semua Produk")
		fmt.Println("3. Urutkan Produk (Harga - Insertion Sort)")
		fmt.Println("4. Urutkan Produk (Stok - Selection Sort)")
		fmt.Println("5. Cari Produk (Warna - Sequential Search)")
		fmt.Println("6. Cari Produk (Ukuran - Binary Search)")
		fmt.Println("7. Statistik SiFashion")
		fmt.Println("8. Ubah Data Produk")
		fmt.Println("9. Hapus Data Produk")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scanln(&pilihan)

		if pilihan == 1 {
			tambahProduk()
		} else if pilihan == 2 {
			tampilProduk(dataProduk, nProduk)
		} else if pilihan == 3 {
			// Validasi: Jika data masih kosong, beri peringatan
			if nProduk == 0 {
				fmt.Println("\n[!] Gagal: Belum ada data produk. Silakan tambah produk terlebih dahulu di Menu 1.")
			} else {
				insertionSortByHarga(&dataProduk, nProduk)
				fmt.Println("\nData berhasil diurutkan berdasarkan harga!")
				tampilProduk(dataProduk, nProduk)
			}
		} else if pilihan == 4 {
			// Validasi: Jika data masih kosong, beri peringatan
			if nProduk == 0 {
				fmt.Println("\n[!] Gagal: Belum ada data produk. Silakan tambah produk terlebih dahulu di Menu 1.")
			} else {
				selectionSortByStok(&dataProduk, nProduk)
				fmt.Println("\nData berhasil diurutkan berdasarkan stok!")
				tampilProduk(dataProduk, nProduk)
			}
		} else if pilihan == 5 {
			cariSequentialByWarna()
		} else if pilihan == 6 {
			cariBinaryByUkuran()
		} else if pilihan == 7 {
			tampilkanStatistik()
		} else if pilihan == 8 {
			ubahProduk()
		} else if pilihan == 9 {
			hapusProduk()
		} else if pilihan == 0 {
			fmt.Println("Terima kasih telah menggunakan SiFashion!")
			break
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func tambahProduk() {
	if nProduk < NMAX {
		var p Produk
		var hrg, stk, trj int
		var id, nm, kt, uk, wr string

		fmt.Print("Masukkan ID: ")
		fmt.Scanln(&id)
		fmt.Print("Masukkan Nama: ")
		fmt.Scanln(&nm)
		fmt.Print("Masukkan Kategori: ")
		fmt.Scanln(&kt)
		fmt.Print("Masukkan Ukuran (S/M/L/XL): ")
		fmt.Scanln(&uk)
		fmt.Print("Masukkan Warna: ")
		fmt.Scanln(&wr)
		fmt.Print("Masukkan Harga: ")
		fmt.Scanln(&hrg)
		fmt.Print("Masukkan Stok: ")
		fmt.Scanln(&stk)
		fmt.Print("Masukkan Terjual: ")
		fmt.Scanln(&trj)

		p.ID = jebb_24(id)
		p.Nama = jebb_24(nm)
		p.Kategori = jebb_24(kt)
		p.Ukuran = jebb_24(uk)
		p.Warna = jebb_24(wr)
		p.Harga = eel(hrg)
		p.Stok = eel(stk)
		p.Terjual = eel(trj)

		dataProduk[nProduk] = p
		nProduk++
		fmt.Println("Produk berhasil ditambahkan!")
	} else {
		fmt.Println("Kapasitas penyimpanan penuh!")
	}
}

func tampilProduk(A arrProduk, n eel) {
	if n == 0 {
		fmt.Println("Daftar produk kosong.")
		return
	}
	fmt.Println("\n--- Daftar Produk ---")
	for i := 0; i < int(n); i++ {
		fmt.Printf("ID: %s | Nama: %s | Ukuran: %s | Warna: %s | Harga: %d | Stok: %d | Terjual: %d\n", A[i].ID, A[i].Nama, A[i].Ukuran, A[i].Warna, A[i].Harga, A[i].Stok, A[i].Terjual)
	}
}

func insertionSortByHarga(A *arrProduk, n eel) {
	for i := 1; i < int(n); i++ {
		key := A[i]
		j := i - 1
		for j >= 0 && A[j].Harga > key.Harga {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = key
	}
}

func selectionSortByStok(A *arrProduk, n eel) {
	for i := 0; i < int(n)-1; i++ {
		minIdx := i
		for j := i + 1; j < int(n); j++ {
			if A[j].Stok < A[minIdx].Stok {
				minIdx = j
			}
		}
		A[i], A[minIdx] = A[minIdx], A[i]
	}
}

func cariSequentialByWarna() {
	var warna string
	fmt.Print("Masukkan warna yang dicari: ")
	fmt.Scanln(&warna)
	w := jebb_24(warna)

	found := false
	fmt.Println("\nHasil Pencarian:")
	for i := 0; i < int(nProduk); i++ {
		if dataProduk[i].Warna == w {
			fmt.Printf("- %s (Stok: %d, Harga: %d)\n", dataProduk[i].Nama, dataProduk[i].Stok, dataProduk[i].Harga)
			found = true
		}
	}
	if !found {
		fmt.Println("Produk dengan warna tersebut tidak ditemukan.")
	}
}

func sortA_ZUkuran(A *arrProduk, n eel) {
	for i := 1; i < int(n); i++ {
		key := A[i]
		j := i - 1
		for j >= 0 && A[j].Ukuran > key.Ukuran {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = key
	}
}

func cariBinaryByUkuran() {
	sortA_ZUkuran(&dataProduk, nProduk)

	var uk string
	fmt.Print("Masukkan ukuran yang dicari (S/M/L/XL): ")
	fmt.Scanln(&uk)
	u := jebb_24(uk)

	kr := 0
	kn := int(nProduk) - 1
	found := false

	fmt.Println("\nHasil Pencarian:")
	for kr <= kn && !found {
		mid := (kr + kn) / 2
		if dataProduk[mid].Ukuran == u {
			fmt.Printf("- %s (Warna: %s, Stok: %d)\n", dataProduk[mid].Nama, dataProduk[mid].Warna, dataProduk[mid].Stok)
			found = true
		} else if dataProduk[mid].Ukuran < u {
			kr = mid + 1
		} else {
			kn = mid - 1
		}
	}
	if !found {
		fmt.Println("Produk dengan ukuran tersebut tidak ditemukan.")
	}
}

func tampilkanStatistik() {
	if nProduk == 0 {
		fmt.Println("Belum ada data produk.")
		return
	}

	fmt.Println("\n+++ SiFashion +++")
	var totalStok eel = 0
	var popProduk Produk

	for i := 0; i < int(nProduk); i++ {
		totalStok += dataProduk[i].Stok
		if i == 0 || dataProduk[i].Terjual > popProduk.Terjual {
			popProduk = dataProduk[i]
		}
	}

	fmt.Printf("Produk Paling Populer: %s (Terjual: %d)\n", popProduk.Nama, popProduk.Terjual)
	fmt.Printf("Sisa Total Stok Keseluruhan: %d\n", totalStok)
	fmt.Println("+++ SiFashion +++")
}

func ubahProduk() {
	if nProduk == 0 {
		fmt.Println("Belum ada data produk yang bisa diubah.")
		return
	}

	var idCari string
	fmt.Print("Masukkan ID Produk yang ingin diubah: ")
	fmt.Scanln(&idCari)
	targetID := jebb_24(idCari)

	idx := -1
	for i := 0; i < int(nProduk); i++ {
		if dataProduk[i].ID == targetID {
			idx = i
			break
		}
	}

	if idx != -1 {
		var hrg, stk, trj int
		var nm, kt, uk, wr string

		fmt.Println("\n--- Masukkan Data Baru ---")
		fmt.Print("Masukkan Nama Baru: ")
		fmt.Scanln(&nm)
		fmt.Print("Masukkan Kategori Baru: ")
		fmt.Scanln(&kt)
		fmt.Print("Masukkan Ukuran Baru (S/M/L/XL): ")
		fmt.Scanln(&uk)
		fmt.Print("Masukkan Warna Baru: ")
		fmt.Scanln(&wr)
		fmt.Print("Masukkan Harga Baru: ")
		fmt.Scanln(&hrg)
		fmt.Print("Masukkan Stok Baru: ")
		fmt.Scanln(&stk)
		fmt.Print("Masukkan Terjual Baru: ")
		fmt.Scanln(&trj)

		dataProduk[idx].Nama = jebb_24(nm)
		dataProduk[idx].Kategori = jebb_24(kt)
		dataProduk[idx].Ukuran = jebb_24(uk)
		dataProduk[idx].Warna = jebb_24(wr)
		dataProduk[idx].Harga = eel(hrg)
		dataProduk[idx].Stok = eel(stk)
		dataProduk[idx].Terjual = eel(trj)

		fmt.Println("Data produk berhasil diperbarui!")
	} else {
		fmt.Println("Produk dengan ID tersebut tidak ditemukan.")
	}
}

func hapusProduk() {
	if nProduk == 0 {
		fmt.Println("Belum ada data produk yang bisa dihapus.")
		return
	}

	var idCari string
	fmt.Print("Masukkan ID Produk yang ingin dihapus: ")
	fmt.Scanln(&idCari)
	targetID := jebb_24(idCari)

	idx := -1
	for i := 0; i < int(nProduk); i++ {
		if dataProduk[i].ID == targetID {
			idx = i
			break
		}
	}

	if idx != -1 {
		for i := idx; i < int(nProduk)-1; i++ {
			dataProduk[i] = dataProduk[i+1]
		}
		nProduk--
		fmt.Println("Produk berhasil dihapus dari sistem!")
	} else {
		fmt.Println("Produk dengan ID tersebut tidak ditemukan.")
	}
}