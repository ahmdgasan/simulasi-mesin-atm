# Simulasi Mesin ATM

Tugas proyek mata kuliah Berpikir Komputasional dan Pengenalan Pemrograman.

Kelompok 15: Rafi Alifiansyah dan Ahmad Ghassan

Program ini meniru mesin ATM sederhana di terminal. Ditulis dengan bahasa Go dan hanya memakai library `fmt`.

## Fitur

- Login dengan PIN, maksimal 3 kali percobaan
- Cek saldo
- Setor tunai dan tarik tunai dengan pilihan nominal
- Struk di akhir sesi: total transaksi, total setor, total tarik, rata-rata per transaksi, dan saldo akhir

## Cara menjalankan

Pastikan Go sudah terpasang, lalu jalankan:

```
go run ATM.go
```

PIN: `1234`. Saldo awal: Rp 500000.

## Penanganan input yang salah

- PIN salah 3 kali: akses diblokir.
- Pilihan di luar menu, berisi huruf, atau memakai spasi: ditolak dan diminta ulang.
- Salah input 5 kali berturut-turut: sesi diakhiri.
- Tarik tunai melebihi saldo: ditolak dan saldo tidak berubah.
