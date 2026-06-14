package main

import "fmt"

const NMAX = 50

type Meja struct {
	NomorMeja int
	Kapasitas int
	Status    string
}
type Pelanggan struct {
	IDPelanggan int
	Nama        string
	Kontak      string
}
type Reservasi struct {
	IDReservasi int
	IDPelanggan int
	NomorMeja   int
	Tanggal     string
	Waktu       int
	Durasi      int
}
type tabMeja [NMAX]Meja
type tabPelanggan [1000]Pelanggan
type tabReservasi [1000]Reservasi

var dataMeja tabMeja
var jumlahMeja int = 0
var dataPelanggan tabPelanggan
var jumlahPelanggan int = 0
var daftarReservasi tabReservasi
var jumlahReservasi int = 0

func clearScreen() {
	for i := 0; i < 50; i++ {
		fmt.Println()
	}
}
func tungguEnter() {
	var pause string
	fmt.Scanln(&pause)
	for pause != "" {
		pause = ""
		fmt.Print("   Hey, no no! cukup tekan Enter aja ya (ꐦ • ᴗ •) : ")
		fmt.Scanln(&pause)
	}
}

//dummy data
func DataDummyMeja(meja *tabMeja, n *int) {
	meja[0] = Meja{NomorMeja: 1, Kapasitas: 2, Status: "Tersedia"}
	meja[1] = Meja{NomorMeja: 2, Kapasitas: 2, Status: "Tersedia"}
	meja[2] = Meja{NomorMeja: 3, Kapasitas: 2, Status: "Tidak Tersedia"}
	meja[3] = Meja{NomorMeja: 4, Kapasitas: 4, Status: "Tersedia"}
	meja[4] = Meja{NomorMeja: 5, Kapasitas: 4, Status: "Tersedia"}
	meja[5] = Meja{NomorMeja: 6, Kapasitas: 4, Status: "Tersedia"}
	meja[6] = Meja{NomorMeja: 7, Kapasitas: 4, Status: "Tersedia"}
	meja[7] = Meja{NomorMeja: 8, Kapasitas: 6, Status: "Tersedia"}
	meja[8] = Meja{NomorMeja: 9, Kapasitas: 6, Status: "Tersedia"}
	meja[9] = Meja{NomorMeja: 10, Kapasitas: 8, Status: "Tersedia"}
	*n = 10
}
func DataDummyPelanggan(pelanggan *tabPelanggan, n *int) {
	pelanggan[0] = Pelanggan{IDPelanggan: 1, Nama: "Andi", Kontak: "081234567890"}
	pelanggan[1] = Pelanggan{IDPelanggan: 2, Nama: "Budi", Kontak: "081987654321"}
	pelanggan[2] = Pelanggan{IDPelanggan: 3, Nama: "Citra", Kontak: "085612345678"}
	pelanggan[3] = Pelanggan{IDPelanggan: 4, Nama: "Dewi", Kontak: "087711223344"}
	pelanggan[4] = Pelanggan{IDPelanggan: 5, Nama: "Eko", Kontak: "089988776655"}
	pelanggan[5] = Pelanggan{IDPelanggan: 6, Nama: "Fajar", Kontak: "081344556677"}
	pelanggan[6] = Pelanggan{IDPelanggan: 7, Nama: "Gita", Kontak: "085788990011"}
	pelanggan[7] = Pelanggan{IDPelanggan: 8, Nama: "Hadi", Kontak: "082122334455"}
	pelanggan[8] = Pelanggan{IDPelanggan: 9, Nama: "Intan", Kontak: "089677889900"}
	pelanggan[9] = Pelanggan{IDPelanggan: 10, Nama: "Joko", Kontak: "081199887766"}
	*n = 10
}
func DataDummyReservasi(reservasi *tabReservasi, n *int) {
	reservasi[0] = Reservasi{IDReservasi: 101, IDPelanggan: 1, NomorMeja: 1, Tanggal: "03-06-2026", Waktu: 12, Durasi: 2}
	reservasi[1] = Reservasi{IDReservasi: 102, IDPelanggan: 2, NomorMeja: 4, Tanggal: "03-06-2026", Waktu: 18, Durasi: 3}
	reservasi[2] = Reservasi{IDReservasi: 103, IDPelanggan: 3, NomorMeja: 10, Tanggal: "04-06-2026", Waktu: 19, Durasi: 2}
	reservasi[3] = Reservasi{IDReservasi: 104, IDPelanggan: 4, NomorMeja: 5, Tanggal: "04-06-2026", Waktu: 12, Durasi: 2}
	reservasi[4] = Reservasi{IDReservasi: 105, IDPelanggan: 5, NomorMeja: 8, Tanggal: "05-06-2026", Waktu: 20, Durasi: 2}
	reservasi[5] = Reservasi{IDReservasi: 106, IDPelanggan: 1, NomorMeja: 2, Tanggal: "06-06-2026", Waktu: 18, Durasi: 2}
	reservasi[6] = Reservasi{IDReservasi: 107, IDPelanggan: 6, NomorMeja: 6, Tanggal: "05-06-2026", Waktu: 13, Durasi: 2}
	reservasi[7] = Reservasi{IDReservasi: 108, IDPelanggan: 7, NomorMeja: 7, Tanggal: "07-06-2026", Waktu: 10, Durasi: 3}
	reservasi[8] = Reservasi{IDReservasi: 109, IDPelanggan: 7, NomorMeja: 7, Tanggal: "09-06-2026", Waktu: 15, Durasi: 2}
	reservasi[9] = Reservasi{IDReservasi: 110, IDPelanggan: 8, NomorMeja: 9, Tanggal: "03-06-2026", Waktu: 19, Durasi: 2}
	reservasi[10] = Reservasi{IDReservasi: 111, IDPelanggan: 9, NomorMeja: 1, Tanggal: "03-06-2026", Waktu: 15, Durasi: 2}
	reservasi[11] = Reservasi{IDReservasi: 112, IDPelanggan: 10, NomorMeja: 10, Tanggal: "08-06-2026", Waktu: 18, Durasi: 4}
	reservasi[12] = Reservasi{IDReservasi: 113, IDPelanggan: 1, NomorMeja: 4, Tanggal: "04-06-2026", Waktu: 15, Durasi: 2}
	reservasi[13] = Reservasi{IDReservasi: 114, IDPelanggan: 2, NomorMeja: 6, Tanggal: "05-06-2026", Waktu: 11, Durasi: 2}
	reservasi[14] = Reservasi{IDReservasi: 115, IDPelanggan: 3, NomorMeja: 8, Tanggal: "06-06-2026", Waktu: 19, Durasi: 2}
	*n = 15
}
func main() {
	var pilihan string
	var aplikasiBerjalan bool = true
	DataDummyMeja(&dataMeja, &jumlahMeja)
	DataDummyPelanggan(&dataPelanggan, &jumlahPelanggan)
	DataDummyReservasi(&daftarReservasi, &jumlahReservasi)
	for aplikasiBerjalan {
		clearScreen()
		fmt.Println(" ╭──────────────────────────────────────────────╮")
		fmt.Println(" │ ⋆ ˚｡ ⋆ ☕ Welcome to ReservaResto! 🍵 ⋆ ｡˚ ⋆ │")
		fmt.Println(" │      Nyam nyam, let's reserve your table!    │")
		fmt.Println(" ├┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
		fmt.Println(" │          ♨ MAIN MENU RESERVARESTO ♨          │")
		fmt.Println(" ├┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
		fmt.Println(" │   𝟏 ⟢ 𓎩  Kelola Data Meja                    │")
		fmt.Println(" │   𝟐 ⟢ 𐀪𐀪 Kelola Data Pelanggan               │")
		fmt.Println(" │   𝟑 ⟢ ⏱  Kelola Reservasi Meja               │")
		fmt.Println(" │   𝟒 ⟢ 🗐  Laporan & Statistik                 │")
		fmt.Println(" │   𝟓 ⟢ ✗  Keluar dari Aplikasi                │")
		fmt.Println(" ╰──────────────────────────────────────────────╯")
		fmt.Print(" ☕ Mau pilih menu nomor berapa? ⬩➤ ")
		fmt.Scanln(&pilihan)
		switch pilihan {
		case "1":
			var subMenuBerjalan bool = true
			for subMenuBerjalan {
				clearScreen()
				fmt.Println(" ╭──────────────────────────────────────────────╮")
				fmt.Println(" │    🗂️👩🏻‍💻 MENU KELOLA DATA MEJA 👨🏼‍💻🗂️     │")
				fmt.Println(" ├┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
				fmt.Println(" │   𝟏 ⟢ ✙  Tambah Data Meja                    │")
				fmt.Println(" │   𝟐 ⟢ 🗐  Dashboard Meja                      │")
				fmt.Println(" │   𝟎 ⟢ ↩  Kembali ke Menu Utama               │")
				fmt.Println(" ╰──────────────────────────────────────────────╯")
				fmt.Print(" ☕ Mau pilih menu nomor berapa? ⬩➤ ")
				var subPilihan string
				fmt.Scanln(&subPilihan)
				if subPilihan == "1" {
					clearScreen()
					tambahMeja(&dataMeja, &jumlahMeja)
					fmt.Print("\n   ⬩ Tekan Enter untuk kembali ke sub-menu...")
					tungguEnter()
				} else if subPilihan == "2" {
					clearScreen()
					fmt.Println("\n   ✧ ˚ · . 🗐  DASHBOARD MEJA . · ˚ ✧")
					fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
					dashboardMenu(&dataMeja, &jumlahMeja)
					fmt.Print("\n   ⬩ Tekan Enter untuk kembali ke sub-menu...")
					tungguEnter()
				} else if subPilihan == "0" || subPilihan == "" {
					subMenuBerjalan = false
				} else {
					fmt.Println("\n ❌ Oops! Pilihan tidak valid.")
					fmt.Print(" ⬩ Tekan Enter untuk mengulang...")
					tungguEnter()
				}
			}
		case "2":
			var subMenuBerjalan bool = true
			for subMenuBerjalan {
				clearScreen()
				fmt.Println(" ╭──────────────────────────────────────────────╮")
				fmt.Println(" │   𐀪𐀪 ○˚｡ MENU KELOLA DATA PELANGGAN ｡˚○ 𐀪𐀪   │")
				fmt.Println(" ├┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
				fmt.Println(" │   𝟏 ⟢ ≔  Tampilkan Daftar Pelanggan          │")
				fmt.Println(" │   𝟐 ⟢ ✍︎  Ubah Data Pelanggan                 │")
				fmt.Println(" │   𝟑 ⟢ 🗑  Hapus Data Pelanggan                │")
				fmt.Println(" │   𝟎 ⟢ ↩  Kembali ke Menu Utama               │")
				fmt.Println(" ╰──────────────────────────────────────────────╯")
				fmt.Print("   ☕ Mau pilih menu nomor berapa? ⬩➤ ")
				var subPilihan string
				fmt.Scanln(&subPilihan)
				if subPilihan == "1" {
					clearScreen()
					tampilkanPelanggan(&dataPelanggan, jumlahPelanggan, &daftarReservasi, jumlahReservasi)
					fmt.Print("\n   ⬩ Tekan Enter untuk kembali ke sub-menu...")
					tungguEnter()
				} else if subPilihan == "2" {
					clearScreen()
					fmt.Println("\n       ✧ ˚ · . ✍︎  UBAH DATA PELANGGAN . · ˚ ✧")
					fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
					ubahDataPelanggan(&dataPelanggan, jumlahPelanggan)
					fmt.Print("\n   ⬩ Tekan Enter untuk kembali ke sub-menu...")
					tungguEnter()
				} else if subPilihan == "3" {
					clearScreen()
					fmt.Println("\n          ✧ ˚ · . 🗑  HAPUS DATA PELANGGAN . · ˚ ✧")
					fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
					hapusDataPelanggan(&dataPelanggan, &jumlahPelanggan)
					fmt.Print("\n   ⬩ Tekan Enter untuk kembali ke sub-menu...")
					tungguEnter()
				} else if subPilihan == "0" || subPilihan == "" {
					subMenuBerjalan = false
				} else {
					fmt.Println("\n   ❌ Oops! Pilihan tidak valid.")
					fmt.Print("   ⬩ Tekan Enter untuk mengulang...")
					tungguEnter()
				}
			}
		case "3":
			var subMenuBerjalan bool = true
			for subMenuBerjalan {
				clearScreen()
				fmt.Println(" ╭──────────────────────────────────────────────╮")
				fmt.Println(" │        🖳°༺ MENU KELOLA RESERVASI ༻°🖳         │")
				fmt.Println(" ├┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
				fmt.Println(" │   𝟏 ⟢ ✚🗎 Buat Reservasi Baru                 │")
				fmt.Println(" │   𝟐 ⟢ 🗁  Lihat Jadwal Reservasi              │")
				fmt.Println(" │   𝟎 ⟢ ↩  Kembali ke Menu Utama               │")
				fmt.Println(" ╰──────────────────────────────────────────────╯")
				fmt.Print("   ☕ Mau pilih menu nomor berapa? ⬩➤ ")
				var subPilihan string
				fmt.Scanln(&subPilihan)
				if subPilihan == "1" {
					clearScreen()
					buatReservasi(&dataMeja, &jumlahMeja, &dataPelanggan, &jumlahPelanggan, &daftarReservasi, &jumlahReservasi)
					fmt.Print("\n   ⬩ Tekan Enter untuk kembali ke sub-menu...")
					tungguEnter()
				} else if subPilihan == "2" {
					clearScreen()
					fmt.Println("\n        ✧ ˚ · . 🗁  JADWAL RESERVASI . · ˚ ✧")
					fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
					fmt.Println("   ⬩ Tampilkan jadwal berdasarkan:")
					fmt.Println("     1. 📅 Urutan Waktu (Tanggal & Jam Terdekat)")
					fmt.Println("     2. 🪪  Urutan ID Reservasi")
					fmt.Print("     Pilihan (1/2): ")
					var pilUrut string
					fmt.Scanln(&pilUrut)
					if pilUrut == "1" {
						sortReservasiByTanggal(&daftarReservasi, jumlahReservasi)
						clearScreen()
						tampilkanJadwalReservasi(&daftarReservasi, jumlahReservasi)
						fmt.Print("\n   ⬩ Tekan Enter untuk kembali ke sub-menu...")
						tungguEnter()
					} else if pilUrut == "2" {
						sortReservasiByID(&daftarReservasi, jumlahReservasi)
						clearScreen()
						tampilkanJadwalReservasi(&daftarReservasi, jumlahReservasi)
						fmt.Print("\n   ⬩ Tekan Enter untuk kembali ke sub-menu...")
						tungguEnter()
					} else {
						fmt.Println("\n   ❌ Aksi dibatalkan. Kembali ke menu sebelumnya...")
						fmt.Print("   ⬩ Tekan Enter untuk melanjutkan...")
						tungguEnter()
					}
				} else if subPilihan == "0" || subPilihan == "" {
					subMenuBerjalan = false
				} else {
					fmt.Println("\n   ❌ Oops! Pilihan tidak valid.")
					fmt.Print("   ⬩ Tekan Enter untuk mengulang...")
					tungguEnter()
				}
			}
		case "4":
			var subMenuBerjalan bool = true
			for subMenuBerjalan {
				clearScreen()
				fmt.Println(" ╭──────────────────────────────────────────────╮")
				fmt.Println(" │  📊📈˗ˏˋ MENU LAPORAN & STATISTIK ˎˊ˗📉📋    │")
				fmt.Println(" ├┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
				fmt.Println(" │   𝟏 ⟢ 〽 Statistik Reservasi Harian          │")
				fmt.Println(" │   𝟐 ⟢ 𓊯  Meja Terfavorit                     │")
				fmt.Println(" │   𝟎 ⟢ ↩  Kembali ke Menu Utama               │")
				fmt.Println(" ╰──────────────────────────────────────────────╯")
				fmt.Print("   ☕ Mau pilih menu nomor berapa? ⬩➤ ")

				var subPilihan string
				fmt.Scanln(&subPilihan)

				if subPilihan == "1" {
					clearScreen()
					statistikHarian(&daftarReservasi, jumlahReservasi)
					fmt.Print("\n   ⬩ Tekan Enter untuk kembali ke sub-menu...")
					tungguEnter()
				} else if subPilihan == "2" {
					clearScreen()
					mejaTerfavorit(&daftarReservasi, jumlahReservasi)
					fmt.Print("\n   ⬩ Tekan Enter untuk kembali ke sub-menu...")
					tungguEnter()
				} else if subPilihan == "0" || subPilihan == "" {
					subMenuBerjalan = false
				} else {
					fmt.Println("\n   ❌ Oops! Pilihan tidak valid.")
					fmt.Print("   ⬩ Tekan Enter untuk mengulang...")
					tungguEnter()
				}
			}
		case "5":
			aplikasiBerjalan = false
			clearScreen()
			fmt.Println("           ⊱ ─────── { 🍽️ ⋆ ˚ ✿ ☕ ✿ ˚ ⋆ 🍽️ } ─────── ⊰ ")
			fmt.Println("   ╭──────────────────────────────────────────────────────────────────╮")
			fmt.Println("   │    Terima Kasih Telah Menggunakan Layanan Aplikasi RESERVARESTO  │")
			fmt.Println("   │                Sampai Jumpa Lagi! Bye-bye~ 👋😊                  │")
			fmt.Println("   ╰──────────────────────────────────────────────────────────────────╯")
			fmt.Println("           ⊱ ─────── { 🍽️ ⋆ ˚ ✿ ☕ ✿ ˚ ⋆ 🍽️ } ─────── ⊰ ")
		default:
			fmt.Println("\n ❌ Oops! Pilihan salah, coba ketik 1 sampai 5 yaa.")
			fmt.Print(" ⬩ Tekan Enter untuk mengulang...")
			tungguEnter()
		}
	}
}

//case 1:
func tambahMeja(meja *tabMeja, n *int) {
	if *n >= NMAX {
		fmt.Println("   ❌ Oops! Kapasitas penyimpanan data meja sudah penuh!")
		return
	}
	fmt.Println("\n   ╭──────────────────────────────────────────────╮")
	fmt.Println("   │           ✙ TAMBAH DATA MEJA ✙               │")
	fmt.Println("   ╰──────────────────────────────────────────────╯")
	fmt.Println()
	var nomorBaru, kapasitasBaru int
	var statusBaru string
	var nomorValid bool = false
	for nomorValid == false {
		var inputNomor string
		fmt.Print("   ⬩ Nomor Meja Baru  : ")
		fmt.Scanln(&inputNomor)
		nomorBaru = 0
		fmt.Sscan(inputNomor, &nomorBaru) // fmt.Sscan itu untuk mengekstrak angka dari string menjadi integer tanpa perlu pakai library strconv tambahan
		if nomorBaru <= 0 {
			fmt.Println("     ❌ Oops! Nomor meja harus berupa angka integer lebih dari 0.\n")
		} else {
			//Sequential Search
			var i int
			var sudahAda bool = false
			for i = 0; i < *n && sudahAda == false; i++ {
				if meja[i].NomorMeja == nomorBaru {
					sudahAda = true
				}
			}
			if sudahAda == true {
				fmt.Printf("     ❌ Oops! Meja Nomor %d sudah terdaftar!\n\n", nomorBaru)
			} else {
				nomorValid = true
			}
		}
	}
	var kapasitasValid bool = false
	for kapasitasValid == false {
		var inputKap string
		fmt.Print("   ⬩ Kapasitas (2-10) : ")
		fmt.Scanln(&inputKap)
		kapasitasBaru = 0
		fmt.Sscan(inputKap, &kapasitasBaru)
		if kapasitasBaru >= 2 && kapasitasBaru <= 10 {
			kapasitasValid = true
		} else {
			fmt.Println("     ❌ Kapasitas tidak valid! Kapasitas meja hanya sebanyak 2 sampai 10.\n")
		}
	}
	var statusValid bool = false
	for statusValid == false {
		fmt.Println("   ⬩ Status Meja:")
		fmt.Println("     1. Tersedia")
		fmt.Println("     2. Tidak Tersedia")
		var pilihanStatus string
		fmt.Print("     Pilihan (1/2)    : ")
		fmt.Scanln(&pilihanStatus)
		if pilihanStatus == "1" {
			statusBaru = "Tersedia"
			statusValid = true
		} else if pilihanStatus == "2" {
			statusBaru = "Tidak Tersedia"
			statusValid = true
		} else {
			fmt.Println("     ❌ Pilihan tidak valid. Silakan ketik angka 1 atau 2.\n")
		}
	}
	meja[*n].NomorMeja = nomorBaru
	meja[*n].Kapasitas = kapasitasBaru
	meja[*n].Status = statusBaru
	*n++
	fmt.Printf("\n   ✅ Berhasil! Meja nomor %d berhasil ditambahkan!\n", nomorBaru)
}
func dashboardMenu(meja *tabMeja, nMeja *int) { //menggunakan parameter pointer (*) agar bisa mengubah data array asli,
	var dashboardBerjalan bool = true
	var pilihan string
	for dashboardBerjalan {
		clearScreen()
		fmt.Println("╭────────────────────────────────────────────────╮")
		fmt.Println("│               🗐 DASHBOARD MEJA                 │")
		fmt.Println("├┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
		sortMejaByKapasitas(meja, *nMeja)
		tampilkanMeja(meja, *nMeja)
		fmt.Println("\n┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
		fmt.Println("   𝟏 ⟢ 🔍  Cari Kapasitas Kursi ")
		fmt.Println("   𝟐 ⟢ 🔍  Cari Nomor Meja ")
		fmt.Println("   𝟑 ⟢ ✏️   Ubah Data Meja (Kapasitas/Status)")
		fmt.Println("   𝟒 ⟢ 🪓  Hapus Data Meja")
		fmt.Println("   𝟎 ⟢ ↩   Kembali ke Menu Sebelumnya")
		fmt.Println("┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
		fmt.Print(" ☕ Aksi yang dipilih? ⬩➤ ")
		fmt.Scanln(&pilihan)
		if pilihan == "1" {
			clearScreen()
			fmt.Println("\n   ✧ ˚ · . 🔍 PENCARIAN SEQUENTIAL (KAPASITAS) . · ˚ ✧")
			fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
			cariKapasitasSequential(meja, *nMeja)
			fmt.Print("\nTekan Enter untuk kembali ke Dashboard...")
			tungguEnter()
		} else if pilihan == "2" {
			clearScreen()
			fmt.Println("\n   ✧ ˚ · . 🔍 PENCARIAN BINARY (NOMOR MEJA) . · ˚ ✧")
			fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
			menuCariNomMeja(meja, *nMeja)
			fmt.Print("\n Tekan Enter untuk kembali ke Dashboard...")
			tungguEnter()
		} else if pilihan == "3" {
			clearScreen()
			fmt.Println("\n   ✧ ˚ · . ✏️  UBAH DATA MEJA . · ˚ ✧")
			fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
			ubahDataMeja(meja, *nMeja)
			fmt.Print("\n   Tekan Enter untuk kembali ke Dashboard...")
			tungguEnter()
		} else if pilihan == "4" {
			clearScreen()
			fmt.Println("\n            ✧ ˚ · . 🪓 HAPUS DATA MEJA . · ˚ ✧")
			fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
			hapusDataMeja(meja, nMeja)
			fmt.Print("\nTekan Enter untuk kembali ke Dashboard...")
			tungguEnter()
		} else if pilihan == "0" || pilihan == " " {
			dashboardBerjalan = false
		} else {
			fmt.Println("\n ❌ Pilihan salah, ketik angka 0 sampai 4 yaa.")
			fmt.Print(" Tekan Enter untuk mengulang...")
			tungguEnter()
		}
	}
}

//untuk mengurutkan meja berdasarkan Kapasitas (Insertion Sort - Ascending)
func sortMejaByKapasitas(meja *tabMeja, n int) {
	var i, j int
	var temp Meja
	for i = 1; i < n; i++ {
		temp = meja[i]
		j = i - 1
		for j >= 0 && meja[j].Kapasitas > temp.Kapasitas {
			meja[j+1] = meja[j]
			j--
		}
		meja[j+1] = temp
	}
}

// untuk Cari Kapasitas menggunakan Sequential Search
func cariKapasitasSequential(meja *tabMeja, n int) {
	if n == 0 {
		fmt.Println("   📭 Belum ada data meja.")
		return
	}
	var targetValid bool = false
	var target int
	for targetValid == false {
		var inputTarget string
		fmt.Print("   ⬩ Cari meja kapasitas minimal (orang): ")
		fmt.Scanln(&inputTarget)
		target = 0
		fmt.Sscan(inputTarget, &target)
		if target <= 0 {
			fmt.Println("     ❌ Input tidak valid! Masukkan angka bulat di atas 0.\n")
		} else {
			targetValid = true
		}
	}
	var i int
	var jumlahKetemu int = 0
	for i = 0; i < n; i++ {
		if meja[i].Kapasitas >= target {
			if jumlahKetemu == 0 {
				fmt.Println("\n   ╭──────────────────────────────────────────────────╮")
				fmt.Println("   │  No. Meja  │  Kapasitas  │        Status         │")
				fmt.Println("   ├┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
			}
			fmt.Printf("   │ %-10d │ %-11d │ %-21s │\n", meja[i].NomorMeja, meja[i].Kapasitas, meja[i].Status)
			jumlahKetemu++
		}
	}
	if jumlahKetemu > 0 {
		fmt.Println("   ╰──────────────────────────────────────────────────╯")
		fmt.Printf("   ✅ Ditemukan %d meja yang sesuai.\n", jumlahKetemu)
	} else {
		fmt.Printf("\n   ❌ Tidak ada meja dengan kapasitas >= %d orang.\n", target)
	}
}
func sortMejaByNomor(meja *tabMeja, n int) {
	var i, j, idxMin int
	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if meja[j].NomorMeja < meja[idxMin].NomorMeja {
				idxMin = j
			}
		}
		if idxMin != i {
			var temp Meja = meja[i]
			meja[i] = meja[idxMin]
			meja[idxMin] = temp
		}
	}
}
func tampilkanMeja(meja *tabMeja, n int) {
	if n == 0 {
		fmt.Println("   📭 (Belum ada data meja) ")
		return
	}
	fmt.Println("│ No. Meja │ Kapasitas │         Status          │")
	fmt.Println("├┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
	var i int
	for i = 0; i < n; i++ {
		fmt.Printf("│ %-8d │ %-9d │ %-23s │\n", meja[i].NomorMeja, meja[i].Kapasitas, meja[i].Status)
	}
	fmt.Println("╰────────────────────────────────────────────────╯")
	fmt.Printf("  Total meja: %d\n", n)
}
func menuCariNomMeja(meja *tabMeja, n int) {
	if n == 0 {
		fmt.Println("   📭 Belum ada data meja.")
		return
	}
	var mencariLagi bool = true
	var pilihan string
	for mencariLagi {
		clearScreen()
		fmt.Println("\n   ✧ ˚ · . 🔍 PENCARIAN BINARY (NOMOR MEJA) . · ˚ ✧")
		fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
		var target int
		var targetValid bool = false
		for targetValid == false {
			var inputTarget string
			fmt.Print("   ⬩ Masukkan Nomor Meja yang dicari: ")
			fmt.Scanln(&inputTarget)
			target = 0
			fmt.Sscan(inputTarget, &target)
			if target <= 0 {
				fmt.Println("     ❌ Input tidak valid! Masukkan angka bulat di atas 0.\n")
			} else {
				targetValid = true
			}
		}
		sortMejaByNomor(meja, n)
		var idx int = cariNomMejaBinary(meja, n, target)
		if idx != -1 {
			fmt.Println("\n   ✅ Meja ditemukan! ")
			fmt.Println("   ╭────────────────────────────────────────────────╮")
			fmt.Printf("   │ %-12s │ %-13s │ %-15s │\n", "No. Meja", "Kapasitas", "Status")
			fmt.Println("   ├┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
			fmt.Printf("   │ %-12d │ %-13d │ %-15s │\n", meja[idx].NomorMeja, meja[idx].Kapasitas, meja[idx].Status)
			fmt.Println("   ╰────────────────────────────────────────────────╯")
		} else {
			fmt.Printf("\n   ❌ Oops! Meja nomor %d tidak ditemukan.\n", target)
		}
		fmt.Print("\n   ⬩ Ingin mencari nomor meja lain? (Y/N): ")
		fmt.Scanln(&pilihan)
		if pilihan != "Y" && pilihan != "y" {
			mencariLagi = false
		}
	}
}

//untuk Cari No. Meja menggunakan Binary Search
func cariNomMejaBinary(meja *tabMeja, n int, target int) int {
	var kiri int = 0
	var kanan int = n - 1
	var tengah int
	var hasil int = -1
	var ketemu bool = false
	for kiri <= kanan && ketemu == false {
		tengah = (kiri + kanan) / 2
		if meja[tengah].NomorMeja == target {
			hasil = tengah
			ketemu = true
		} else if meja[tengah].NomorMeja < target {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return hasil
}

//untuk Ubah Data Meja (edit kapasitas/status)
func ubahDataMeja(meja *tabMeja, n int) {
	if n == 0 {
		fmt.Println("   📭 Belum ada data meja untuk diubah.")
		return
	}
	var targetValid bool = false
	var target int
	for targetValid == false {
		var inputTarget string
		fmt.Print("   ⬩ Nomor Meja yang akan diubah: ")
		fmt.Scanln(&inputTarget)
		target = 0
		fmt.Sscan(inputTarget, &target)
		if target <= 0 {
			fmt.Println("     ❌ Input tidak valid! Masukkan angka bulat di atas 0.\n")
		} else {
			targetValid = true
		}
	}
	sortMejaByNomor(meja, n)
	var idx int = cariNomMejaBinary(meja, n, target)
	if idx == -1 {
		fmt.Printf("     ❌ Oops! Meja nomor %d tidak ditemukan.\n", target)
		return
	}
	fmt.Println("\n   ╭───────────────────────────────────────────────────────╮")
	fmt.Printf("   │  Data Lama ⬩ Meja %-2d │ Kapasitas: %-2d │ %-14s │\n", meja[idx].NomorMeja, meja[idx].Kapasitas, meja[idx].Status)
	fmt.Println("   ╰───────────────────────────────────────────────────────╯")
	fmt.Println("\n   ⬩ Pilih Yang Ingin Diubah: ")
	fmt.Println("     1. Kapasitas saja")
	fmt.Println("     2. Status saja")
	fmt.Println("     3. Kapasitas dan Status")
	fmt.Println("     0. Batal")
	var pilihan string
	fmt.Print("     Pilihan (0-3): ")
	fmt.Scanln(&pilihan)
	if pilihan == "0" {
		fmt.Println("\n   🚫 Perubahan dibatalkan.")
		return
	}
	if pilihan != "1" && pilihan != "2" && pilihan != "3" {
		fmt.Println("\n   ❌ Pilihan tidak valid, perubahan dibatalkan.")
		return
	}
	fmt.Println()
	if pilihan == "1" || pilihan == "3" {
		var kapValid bool = false
		for kapValid == false {
			var inputKap string
			fmt.Printf("   ⬩ Kapasitas baru (sekarang %d): ", meja[idx].Kapasitas)
			fmt.Scanln(&inputKap)

			var kapBaru int = 0
			fmt.Sscan(inputKap, &kapBaru)
			if kapBaru >= 2 && kapBaru <= 10 {
				meja[idx].Kapasitas = kapBaru
				kapValid = true
			} else {
				fmt.Println("     ❌ Kapasitas tidak valid! Kapasitas meja hanya sebanyak 2 sampai 10.\n")
			}
		}
	}
	if pilihan == "2" || pilihan == "3" {
		var statusValid bool = false
		for statusValid == false {
			fmt.Println("   ⬩ Status baru: ")
			fmt.Println("     1. Tersedia")
			fmt.Println("     2. Tidak Tersedia")

			var pilihanStatus string
			fmt.Print("     Pilihan (1/2): ")
			fmt.Scanln(&pilihanStatus)

			if pilihanStatus == "1" {
				meja[idx].Status = "Tersedia"
				statusValid = true
			} else if pilihanStatus == "2" {
				meja[idx].Status = "Tidak Tersedia"
				statusValid = true
			} else {
				fmt.Println("     ❌ Pilihan tidak valid. Silakan ketik angka 1 atau 2.\n")
			}
		}
	}
	fmt.Printf("\n   ✅ Berhasil! Meja nomor %d berhasil diperbarui.\n", target)
	fmt.Println("   ╭───────────────────────────────────────────────────────╮")
	fmt.Printf("   │  Data Baru ⬩ Meja %-2d │ Kapasitas: %-2d │ %-14s │\n", meja[idx].NomorMeja, meja[idx].Kapasitas, meja[idx].Status)
	fmt.Println("   ╰───────────────────────────────────────────────────────╯")
}

//untuk Hapus Data Meja
func hapusDataMeja(meja *tabMeja, n *int) {
	if *n == 0 {
		fmt.Println("   📭 Belum ada data meja untuk dihapus.")
		return
	}
	var targetValid bool = false
	var target int
	for targetValid == false {
		var inputTarget string
		fmt.Print("   ⬩ Nomor Meja yang akan dihapus: ")
		fmt.Scanln(&inputTarget)
		target = 0
		fmt.Sscan(inputTarget, &target)
		if target <= 0 {
			fmt.Println("     ❌ Input tidak valid! Masukkan angka bulat di atas 0.\n")
		} else {
			targetValid = true
		}
	}
	var i int
	var idxHapus int = -1
	var ketemu bool = false
	for i = 0; i < *n && ketemu == false; i++ {
		if meja[i].NomorMeja == target {
			idxHapus = i
			ketemu = true
		}
	}
	if idxHapus == -1 {
		fmt.Printf("     ❌ Oops! Meja nomor %d tidak ditemukan.\n", target)
		return
	}
	fmt.Println("\n   ╭───────────────────────────────────────────────────────╮")
	fmt.Printf("   │  Dihapus   ⬩ Meja %-2d │ Kapasitas: %-2d │ %-14s │\n", meja[idxHapus].NomorMeja, meja[idxHapus].Kapasitas, meja[idxHapus].Status)
	fmt.Println("   ╰───────────────────────────────────────────────────────╯")
	var konfirmasi string
	fmt.Print("   ⬩ Yakin ingin menghapus meja ini? (Y/N): ")
	fmt.Scanln(&konfirmasi)
	if konfirmasi != "Y" && konfirmasi != "y" {
		fmt.Println("\n   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
		fmt.Println("          🚫 Proses dibatalkan. Data meja tetap aman!")
		fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
		return
	}
	for i = idxHapus; i < *n-1; i++ {
		meja[i] = meja[i+1]
	}
	meja[*n-1] = Meja{}
	*n--
	fmt.Println("\n   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
	fmt.Printf("      ✅ Berhasil! Meja %d dihapus. Total meja saat ini: %d\n", target, *n)
	fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
}

//case 2:
// Prosedur untuk menampilkan tabel pelanggan beserta info reservasi jika ada
func tampilkanPelanggan(pelanggan *tabPelanggan, nPelanggan int, reservasi *tabReservasi, nReservasi int) {
	if nPelanggan == 0 {
		fmt.Println("   📭 Belum ada data pelanggan yang terdaftar.")
		return
	}
	fmt.Println("\n   ✧ ˚ · . ≔  DAFTAR PELANGGAN . · ˚ ✧")
	fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
	fmt.Println("   ╭────────────────────────────────────────────────────────────────────────────────────────╮")
	fmt.Printf("   │ %-5s │ %-20s │ %-15s │ %-9s │ %-25s │\n", "ID", "Nama Pelanggan", "No. HP", "No. Meja", "Waktu Reservasi")
	fmt.Println("   ├┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
	var i int
	for i = 0; i < nPelanggan; i++ {
		var noMeja int = -1
		var waktu string = "-"
		var j int = 0
		var ketemu bool = false
		for j < nReservasi && ketemu == false { // Logika Sequential Search
			if reservasi[j].IDPelanggan == pelanggan[i].IDPelanggan {
				noMeja = reservasi[j].NomorMeja
				waktu = fmt.Sprintf("%s %d:00 WIB", reservasi[j].Tanggal, reservasi[j].Waktu)
				ketemu = true
			}
			j++
		}
		var strMeja string = "-"
		if noMeja != -1 {
			strMeja = fmt.Sprintf("%d", noMeja)
			//Jika mejanya ketemu, angka meja tersebut (misal 4) akan diubah (dikonversi) dari tipe int menjadi tipe string menggunakan perintah fmt.Sprintf. String "-" tadi akan ditimpa menjadi "4".
		}
		fmt.Printf("   │ %-5d │ %-20s │ %-15s │ %-9s │ %-25s │\n", pelanggan[i].IDPelanggan, pelanggan[i].Nama, pelanggan[i].Kontak, strMeja, waktu)
	}
	fmt.Println("   ╰────────────────────────────────────────────────────────────────────────────────────────╯")
}

// Prosedur untuk mengubah nama atau kontak pelanggan
func ubahDataPelanggan(pelanggan *tabPelanggan, n int) {
	if n == 0 {
		fmt.Println("   📭 Belum ada data pelanggan untuk diubah.")
		return
	}
	var targetValid bool = false
	var targetID int
	for targetValid == false {
		var inputTarget string
		fmt.Print("   ⬩ Masukkan ID Pelanggan yang akan diubah: ")
		fmt.Scanln(&inputTarget)
		targetID = 0
		fmt.Sscan(inputTarget, &targetID)
		if targetID <= 0 {
			fmt.Println("     ❌ Input tidak valid! Masukkan angka ID bulat di atas 0.\n")
		} else {
			targetValid = true
		}
	}
	var idx int = -1
	var i int = 0
	var ketemu bool = false
	for i < n && ketemu == false {
		if pelanggan[i].IDPelanggan == targetID {
			idx = i
			ketemu = true
		}
		i++
	}
	if idx == -1 {
		fmt.Printf("     ❌ Oops! Pelanggan dengan ID %d tidak ditemukan.\n", targetID)
		return
	}
	fmt.Println("\n   ╭────────────────────────────────────────────────╮")
	fmt.Printf("   │  Data Lama : ID %-3d │ %-7s │ %-14s │\n", pelanggan[idx].IDPelanggan, pelanggan[idx].Nama, pelanggan[idx].Kontak)
	fmt.Println("   ╰────────────────────────────────────────────────╯")
	fmt.Println("\n   ⬩ Pilih data yang ingin diubah: ")
	fmt.Println("     1. Nama saja")
	fmt.Println("     2. No. HP saja")
	fmt.Println("     3. Nama dan No. HP")
	fmt.Println("     0. Batal")
	var pilihan string
	fmt.Print("     Pilihan (0-3): ")
	fmt.Scanln(&pilihan)
	if pilihan == "0" {
		fmt.Println("\n   🚫 Perubahan dibatalkan.")
		return
	}
	if pilihan != "1" && pilihan != "2" && pilihan != "3" {
		fmt.Println("\n   ❌ Pilihan tidak valid, perubahan dibatalkan.")
		return
	}
	fmt.Println()
	if pilihan == "1" || pilihan == "3" {
		fmt.Printf("   ⬩ Masukkan Nama Baru (sekarang %s): ", pelanggan[idx].Nama)
		fmt.Scanln(&pelanggan[idx].Nama)
	}
	if pilihan == "2" || pilihan == "3" {
		var kontakValid bool = false
		for kontakValid == false {
			fmt.Printf("   ⬩ Masukkan No. HP Baru (sekarang %s): ", pelanggan[idx].Kontak)
			var inputHP string
			fmt.Scanln(&inputHP)
			var semuaAngka bool = true
			for _, karakter := range inputHP {
				// menggunakan range loop, Kak, yaitu perulangan bawaan Go yang sangat efisien untuk membedah string
				if karakter < '0' || karakter > '9' {
					semuaAngka = false
				}
			}
			if semuaAngka == true && inputHP != "" {
				pelanggan[idx].Kontak = inputHP
				kontakValid = true
			} else {
				fmt.Println("     ❌ Oops! No. HP tidak valid. Tolong masukkan angka saja ya.\n")
			}
		}
	}
	fmt.Println("\n   ✅ Berhasil! Data pelanggan berhasil diperbarui.")
	fmt.Println("   ╭────────────────────────────────────────────────╮")
	fmt.Printf("   │  Data Baru : ID %-3d │ %-7s │ %-14s │\n", pelanggan[idx].IDPelanggan, pelanggan[idx].Nama, pelanggan[idx].Kontak)
	fmt.Println("   ╰────────────────────────────────────────────────╯")
}

// Prosedur untuk menghapus data pelanggan dari array
func hapusDataPelanggan(pelanggan *tabPelanggan, n *int) {
	if *n == 0 {
		fmt.Println("   📭 Belum ada data pelanggan untuk dihapus.")
		return
	}
	var targetValid bool = false
	var targetID int
	for targetValid == false {
		var inputTarget string
		fmt.Print("   ⬩ Masukkan ID Pelanggan yang akan dihapus: ")
		fmt.Scanln(&inputTarget)
		targetID = 0
		fmt.Sscan(inputTarget, &targetID)
		if targetID <= 0 {
			fmt.Println("     ❌ Input tidak valid! Masukkan angka ID bulat di atas 0.\n")
		} else {
			targetValid = true
		}
	}
	var idx int = -1
	var i int = 0
	var ketemu bool = false
	for i < *n && ketemu == false {
		if pelanggan[i].IDPelanggan == targetID {
			idx = i
			ketemu = true
		}
		i++
	}
	if idx == -1 {
		fmt.Printf("     ❌ Oops! Pelanggan dengan ID %d tidak ditemukan.\n", targetID)
		return
	}
	fmt.Println("\n   ╭────────────────────────────────────────────────────╮")
	fmt.Printf("   │  Dihapus   : ID %-3d │ %-7s │ %-18s │\n", pelanggan[idx].IDPelanggan, pelanggan[idx].Nama, pelanggan[idx].Kontak)
	fmt.Println("   ╰────────────────────────────────────────────────────╯")
	var konfirmasi string
	fmt.Print("   ⬩ Yakin ingin menghapus data pelanggan ini? (Y/N): ")
	fmt.Scanln(&konfirmasi)
	if konfirmasi != "Y" && konfirmasi != "y" {
		fmt.Println("\n   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
		fmt.Println("      🚫 Proses dibatalkan. Data pelanggan tetap aman!")
		fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
		return
	}
	for i = idx; i < *n-1; i++ {
		pelanggan[i] = pelanggan[i+1]
	}
	pelanggan[*n-1] = Pelanggan{}
	*n--
	fmt.Println("\n   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
	fmt.Printf("   ✅ Berhasil! Data pelanggan dengan ID %d telah dihapus.\n", targetID)
	fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
}

//case 3:
// Prosedur untuk melakukan reservasi pelanggan
func buatReservasi(meja *tabMeja, nMeja *int, pelanggan *tabPelanggan, nPelanggan *int, reservasi *tabReservasi, nReservasi *int) {
	var pilihanPelanggan, tempNama, tempKontak string
	var idPelangganAktif int
	var statusPelangganBaru bool = false
	fmt.Println("\n   ✧ ˚ · . ✚🗎 BUAT RESERVASI BARU . · ˚ ✧")
	fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
	fmt.Println("   ⬩ Status Pelanggan:")
	fmt.Println("     1. Pelanggan Lama (Sudah terdaftar)")
	fmt.Println("     2. Pelanggan Baru")
	fmt.Print("     Pilih (1/2): ")
	fmt.Scanln(&pilihanPelanggan)
	if pilihanPelanggan == "2" {
		clearScreen()
		statusPelangganBaru = true
		fmt.Println("\n   ╭────────────────────────────────────────╮")
		fmt.Println("   │      Input Data Pelanggan Baru         │")
		fmt.Println("   ╰────────────────────────────────────────╯")
		fmt.Print("   ⬩ Nama Pelanggan  : ")
		fmt.Scanln(&tempNama)
		var kontakValid bool = false
		for kontakValid == false {
			fmt.Print("   ⬩ Kontak (No. HP) : ")
			tempKontak = ""
			fmt.Scanln(&tempKontak)
			var semuaAngka bool = true
			for _, karakter := range tempKontak {
				if karakter < '0' || karakter > '9' {
					semuaAngka = false
				}
			}
			if semuaAngka == true && tempKontak != "" {
				kontakValid = true
			} else {
				fmt.Println("     ❌ Oops! No. HP tidak valid. Tolong masukkan murni angka saja ya.\n")
			}
		}

		idPelangganAktif = *nPelanggan + 1
	} else if pilihanPelanggan == "1" {
		clearScreen()
		fmt.Println("\n   ╭────────────────────────────────────────────╮")
		fmt.Println("   │            Cari Pelanggan Lama             │")
		fmt.Println("   ╰────────────────────────────────────────────╯")
		var idValid bool = false
		for idValid == false {
			var inputID string
			fmt.Print("   ⬩ Masukkan ID Pelanggan: ")
			fmt.Scanln(&inputID)
			idPelangganAktif = 0
			fmt.Sscan(inputID, &idPelangganAktif)
			if idPelangganAktif <= 0 {
				fmt.Println("     ❌ Input tidak valid! Masukkan angka ID bulat di atas 0.\n")
			} else {
				idValid = true
			}
		}
		var cekPelanggan int = cariPelangganLama(pelanggan, *nPelanggan, idPelangganAktif)
		if cekPelanggan == -1 {
			fmt.Println("   🚫 Reservasi dibatalkan.")
			return
		}
	} else {
		clearScreen()
		fmt.Println("\n   ❌ Pilihan tidak valid. Reservasi dibatalkan.")
		return
	}
	var tempTanggal string
	var jumlahOrang, durasi, tempWaktu int
	var hari, bulan, tahun int
	fmt.Println("\n   ╭─────────────────────────────────────────────╮")
	fmt.Println("   │               Detail Reservasi              │")
	fmt.Println("   ╰─────────────────────────────────────────────╯")
	var tanggalValid bool = false
	for tanggalValid == false {
		fmt.Println("   ⬩ Masukkan Tanggal Reservasi:")
		var inBulan string
		fmt.Print("     Bulan (1-12) : ")
		fmt.Scanln(&inBulan)
		bulan = 0
		fmt.Sscan(inBulan, &bulan)
		if bulan < 1 || bulan > 12 {
			fmt.Println("     ❌ Bulan tidak valid! Masukkan angka 1 sampai 12.\n")
			continue // ini untuk menghentikan baris di bawahnya dan langsung ngulang loop dari atas
		}
		var batasHari int = 31
		if bulan == 2 {
			batasHari = 29
		}
		var inHari string
		fmt.Printf("     Hari (1-%d)  : ", batasHari)
		fmt.Scanln(&inHari)
		hari = 0
		fmt.Sscan(inHari, &hari)
		tahun = 2026
		if hari >= 1 && hari <= batasHari {
			tanggalValid = true
		} else {
			if bulan == 2 {
				fmt.Println("     ❌ Data tidak valid! Khusus bulan Februari, batas hari hanya sampai 29.\n")
			} else {
				fmt.Println("     ❌ Data tidak valid! Masukkan format hari yang benar.\n")
			}
		}
	}
	tempTanggal = fmt.Sprintf("%02d-%02d-%04d", hari, bulan, tahun)
	var jamValid bool = false
	for jamValid == false {
		var inWaktu string
		fmt.Println("   Notes: Restoran operasional pukul 10:00 - 22:00")
		fmt.Print("   ⬩ Waktu (Jam bulat, cth: 12) : ")
		fmt.Scanln(&inWaktu)
		tempWaktu = 0
		fmt.Sscan(inWaktu, &tempWaktu)
		if tempWaktu >= 10 && tempWaktu <= 21 {
			jamValid = true
		} else {
			fmt.Println("     ❌ Restoran operasional pukul 10:00 - 22:00. Mohon pilih jam angka 10 sampai 21.\n")
		}
	}
	var kapValid bool = false
	for kapValid == false {
		var inOrang string
		fmt.Print("   ⬩ Kapasitas (Orang)          : ")
		fmt.Scanln(&inOrang)
		jumlahOrang = 0
		fmt.Sscan(inOrang, &jumlahOrang)
		if jumlahOrang >= 1 && jumlahOrang <= 10 {
			kapValid = true
		} else {
			fmt.Println("     ❌ Input tidak valid! Kapasitas meja minimal 1, maksimal 10.\n")
		}
	}
	var durasiValid bool = false
	for durasiValid == false {
		var inDurasi string
		fmt.Print("   ⬩ Durasi (Jam, 0 = tentatif) : ")
		fmt.Scanln(&inDurasi)
		durasi = -1
		fmt.Sscan(inDurasi, &durasi)
		if durasi < 0 {
			fmt.Println("     ❌ Input tidak valid! Masukkan angka saja.\n")
			continue
		}
		if durasi == 0 {
			if tempWaktu+2 <= 22 {
				durasi = 2 // Kalau waktu masih panjang, default 2 jam
			} else {
				durasi = 22 - tempWaktu // Kalau mepet tutup, jadi kayak menyesesuaikan sisa jamnya
			}
		}
		if tempWaktu+durasi <= 22 {
			durasiValid = true
		} else {
			var maksimalDurasi int = 22 - tempWaktu
			fmt.Printf("     ❌ Melebihi jam tutup! Dari jam %d:00, durasi maksimal hanya %d jam.\n\n", tempWaktu, maksimalDurasi)
		}
	}
	fmt.Println("\n   🔍 Sedang mencari meja yang tersedia dan tidak bentrok...")
	var mejaKetemu int = -1
	var i int = 0
	var ketemu bool = false
	for i < *nMeja && ketemu == false {
		if meja[i].Kapasitas >= jumlahOrang && meja[i].Status == "Tersedia" {
			var bentrok bool = false
			var j int = 0
			for j < *nReservasi && bentrok == false {
				if reservasi[j].NomorMeja == meja[i].NomorMeja && reservasi[j].Tanggal == tempTanggal {
					var mulaiBaru int = tempWaktu
					var selesaiBaru int = tempWaktu + durasi
					var mulaiLama int = reservasi[j].Waktu
					var selesaiLama int = reservasi[j].Waktu + reservasi[j].Durasi
					if mulaiBaru < selesaiLama && selesaiBaru > mulaiLama {
						bentrok = true
					}
				}
				j++
			}
			if bentrok == false {
				mejaKetemu = meja[i].NomorMeja
				ketemu = true
			}
		}
		i++
	}
	if ketemu == true {
		fmt.Printf("   ✅ Yeay! Meja Nomor %d tersedia dan jadwalnya kosong!\n", mejaKetemu)
		fmt.Println("\n   ╭───────────────────────────────────────────────────────╮")
		fmt.Printf("   │  Booking ⬩ Meja %-2d │ Tgl: %-10s │ Jam: %02d:00 WIB │\n", mejaKetemu, tempTanggal, tempWaktu)
		fmt.Println("   ╰───────────────────────────────────────────────────────╯")
		var konfirmasi string
		fmt.Print("   ⬩ Apakah Anda ingin menyimpan reservasi ini? (Y/N): ")
		fmt.Scanln(&konfirmasi)
		if konfirmasi == "Y" || konfirmasi == "y" {
			if statusPelangganBaru == true {
				pelanggan[*nPelanggan].IDPelanggan = idPelangganAktif
				pelanggan[*nPelanggan].Nama = tempNama
				pelanggan[*nPelanggan].Kontak = tempKontak
				*nPelanggan++
			}
			reservasi[*nReservasi].IDReservasi = 100 + *nReservasi + 1
			reservasi[*nReservasi].IDPelanggan = idPelangganAktif
			reservasi[*nReservasi].NomorMeja = mejaKetemu
			reservasi[*nReservasi].Tanggal = tempTanggal
			reservasi[*nReservasi].Waktu = tempWaktu
			reservasi[*nReservasi].Durasi = durasi
			*nReservasi++
			fmt.Println("\n   🎉 Reservasi berhasil disimpan!")
		} else {
			fmt.Println("\n   🚫 Reservasi dibatalkan.")
		}
	} else {
		fmt.Println("\n   ❌ Maaf, tidak ada meja yang kapasitasnya cukup atau sedang tersedia.")
		return
	}
}

//func buat menampilkan seluruh jadwal reservasi
func tampilkanJadwalReservasi(reservasi *tabReservasi, n int) {
	if n == 0 {
		fmt.Println("   📭 Belum ada jadwal reservasi yang terdaftar.")
		return
	}
	fmt.Println("\n   ✧ ˚ · . 🗁  DAFTAR JADWAL RESERVASI . · ˚ ✧")
	fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
	fmt.Println("   ╭──────────────────────────────────────────────────────────────────────────────╮")
	fmt.Printf("   │ %-12s │ %-12s │ %-9s │ %-12s │ %-7s │ %-9s │\n", "ID Reservasi", "ID Pelanggan", "No. Meja", "Tanggal", "Jam", "Durasi")
	fmt.Println("   ├┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┤")
	var i int
	for i = 0; i < n; i++ {
		var jamFormat string = fmt.Sprintf("%d:00", reservasi[i].Waktu)
		var durasiFormat string = fmt.Sprintf("%d Jam", reservasi[i].Durasi)
		fmt.Printf("   │ %-12d │ %-12d │ %-9d │ %-12s │ %-7s │ %-9s │\n",
			reservasi[i].IDReservasi, reservasi[i].IDPelanggan, reservasi[i].NomorMeja, reservasi[i].Tanggal, jamFormat, durasiFormat)
	}
	fmt.Println("   ╰──────────────────────────────────────────────────────────────────────────────╯")
}

// Mengurutkan jadwal berdasarkan ID (Selection Sort - Ascending)
func sortReservasiByID(reservasi *tabReservasi, n int) {
	var i, j, idxMin int
	var temp Reservasi
	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if reservasi[j].IDReservasi < reservasi[idxMin].IDReservasi {
				idxMin = j
			}
		}
		if idxMin != i {
			temp = reservasi[i]
			reservasi[i] = reservasi[idxMin]
			reservasi[idxMin] = temp
		}
	}
}

// Mengurutkan jadwal berdasarkan Tanggal & Waktu (Insertion Sort - Ascending)
func sortReservasiByTanggal(reservasi *tabReservasi, n int) {
	var i, j int
	var temp Reservasi
	for i = 1; i < n; i++ {
		temp = reservasi[i]
		j = i - 1
		var tTemp string = temp.Tanggal[6:10] + temp.Tanggal[3:5] + temp.Tanggal[0:2]
		var geser bool = false
		for j >= 0 && geser == false {
			var tJ string = reservasi[j].Tanggal[6:10] + reservasi[j].Tanggal[3:5] + reservasi[j].Tanggal[0:2]
			if tJ > tTemp {
				reservasi[j+1] = reservasi[j]
				j--
			} else if tJ == tTemp && reservasi[j].Waktu > temp.Waktu {
				reservasi[j+1] = reservasi[j]
				j--
			} else {
				geser = true
			}
		}
		reservasi[j+1] = temp
	}
}

// Fungsi khusus untuk mencari dan mengonfirmasi data pelanggan lama
func cariPelangganLama(pelanggan *tabPelanggan, n int, targetID int) int {
	var p int = 0
	var idx int = -1
	var ketemu bool = false
	for p < n && ketemu == false {
		if pelanggan[p].IDPelanggan == targetID {
			idx = p
			ketemu = true
		}
		p++
	}
	if ketemu == true {
		fmt.Println("\n   ✅ ID Ditemukan!")
		fmt.Println("   ╭─────────────────────────────────────────────╮")
		fmt.Printf("   │  Profil ⬩ ID %-3d │ %-7s │ %-14s │\n", pelanggan[idx].IDPelanggan, pelanggan[idx].Nama, pelanggan[idx].Kontak)
		fmt.Println("   ╰─────────────────────────────────────────────╯")
		var konfirmasi string
		fmt.Print("   ⬩ Apakah benar ini pelanggan yang dimaksud? (Y/N): ")
		fmt.Scanln(&konfirmasi)
		if konfirmasi == "Y" || konfirmasi == "y" {
			return idx
		} else {
			fmt.Println("   🚫 Proses dibatalkan (Bukan pelanggan yang dimaksud).")
			return -1
		}
	}
	fmt.Println("\n   ❌ Oops! ID Pelanggan tidak terdaftar di sistem.")
	return -1
}

//case 4:
// Menghitung dan menampilkan jumlah reservasi per hari
func statistikHarian(reservasi *tabReservasi, n int) {
	if n == 0 {
		fmt.Println("   📭 Belum ada riwayat reservasi untuk dihitung.")
		return
	}
	fmt.Println("\n   ✧ ˚ · . 〽 STATISTIK RESERVASI HARIAN . · ˚ ✧")
	fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
	var tanggalSelesai [1000]string
	var nSelesai int = 0
	fmt.Println("   ╭───────────────────────────────────────────╮")
	fmt.Printf("   │ %-14s │ %-24s │\n", "Tanggal", "Total Reservasi")
	fmt.Println("   ├┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤")
	var i int
	for i = 0; i < n; i++ {
		var tglAktif string = reservasi[i].Tanggal
		var sudahDihitung bool = false
		var j int = 0
		for j < nSelesai && sudahDihitung == false {
			if tanggalSelesai[j] == tglAktif {
				sudahDihitung = true
			}
			j++
		}
		if sudahDihitung == false {
			var totalHariIni int = 0
			var k int
			for k = 0; k < n; k++ {
				if reservasi[k].Tanggal == tglAktif {
					totalHariIni++
				}
			}
			var strJumlah string = fmt.Sprintf("%d Reservasi", totalHariIni)
			fmt.Printf("   │ %-14s │ %-24s │\n", tglAktif, strJumlah)
			tanggalSelesai[nSelesai] = tglAktif
			nSelesai++
		}
	}
	fmt.Println("   ╰───────────────────────────────────────────╯")
}

// Menghitung meja mana yang paling sering di-booking (Modus)
func mejaTerfavorit(reservasi *tabReservasi, n int) {
	if n == 0 {
		fmt.Println("   📭 Belum ada riwayat reservasi untuk dianalisis.")
		return
	}
	var maxCount int = 0
	var mejaFav int = -1
	var i int
	for i = 0; i < n; i++ {
		var mejaAktif int = reservasi[i].NomorMeja
		var count int = 0
		var j int
		for j = 0; j < n; j++ {
			if reservasi[j].NomorMeja == mejaAktif {
				count++
			}
		}
		if count > maxCount {
			maxCount = count
			mejaFav = mejaAktif
		}
	}
	fmt.Println("\n     ✧ ˚ · . 𓊯  MEJA TERFAVORIT . · ˚ ✧")
	fmt.Println("   ┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈")
	fmt.Println("   ╭────────────────────────────────────╮")
	fmt.Printf("   │  🏆 Juara 1   ⬩ Meja Nomor %-7d │\n", mejaFav)
	var strCount string = fmt.Sprintf("%d kali", maxCount)
	// untuk menjaga presisi layout tabel ASCII, jadi tabelnya tidak akan acak-acakan walaupun jumlah huruf di stringnya beda-beda
	fmt.Printf("   │  📊 Total     ⬩ Dipesan %-10s │\n", strCount)
	fmt.Println("   ╰────────────────────────────────────╯")
}
