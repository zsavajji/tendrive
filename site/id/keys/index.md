# Kunci Anda sendiri

Google Drive, OneDrive, Dropbox, Box, dan Yandex Disk masuk lewat OAuth: Anda menyetujui akses di browser, lalu layanan
menyerahkan token kepada aplikasi yang memintanya. Setiap layanan ingin tahu aplikasi mana yang meminta, jadi
aplikasi perlu pendaftaran yang terdiri dari **Client ID** dan, untuk sebagian besar layanan, **Client secret**.

Client ID selalu diperlukan. Secret tidak diperlukan untuk Dropbox dan Yandex Disk: Tendrive masuk ke keduanya dengan
PKCE, kode sekali pakai yang dibuat untuk setiap proses masuk dan tidak memerlukan secret. Biarkan **Client secret**
kosong untuk keduanya. Google Drive, OneDrive, dan Box masih memerlukannya.

Tendrive tidak membawa pendaftaran bersama: kunci yang tertanam di aplikasi bisa diambil dan disalahgunakan, lalu
layanan akan memblokirnya untuk semua orang. Karena itu Anda membuat kunci sendiri, sekali untuk tiap layanan. Gratis,
hanya milik Anda, dan pemakaian orang lain tidak bisa memperlambatnya atau membuatnya diblokir.

MEGA, WebDAV, FTP, SFTP, SMB, dan S3 tidak perlu kunci: semuanya masuk dengan nama pengguna dan kata sandi sendiri, atau
berkas kunci.

## Sebelum mulai

- **Waktu:** 5 sampai 15 menit untuk tiap layanan, sekali saja.
- **Akun** yang akan Anda pakai dengan Tendrive (akun Google, Microsoft, Dropbox, Box, atau Yandex Anda).
- **Sebuah browser.** Komputer paling nyaman, tetapi browser di ponsel juga bisa.
- **Tempat menyimpan nilai-nilai itu** sampai semuanya masuk ke Tendrive: beberapa konsol hanya menampilkan secret satu
  kali.

## Langkah-langkahnya, untuk setiap layanan

1. **Daftarkan aplikasi** di layanan, mengikuti halamannya:
   [Google Drive](./drive) · [OneDrive](./onedrive) · [Dropbox](./dropbox) · [Box](./box) · [Yandex Disk](./yandex).
2. **Daftarkan URL pengalihan** yang diberikan halaman itu. Tendrive menampilkan URL yang sama di halaman layanan, di
   **Pengaturan → Kunci OAuth**. URL itu harus cocok persis: `http`, bukan `https`; `localhost` atau `127.0.0.1`
   sesuai yang diberikan; port `53682`; garis miring di akhir.
3. **Masukkan kunci ke Tendrive.** Geser ke bawah dari atas layar, buka **Pengaturan → Kunci OAuth** dan ketuk
   layanannya. Tempel Client ID, dan Client secret jika layanan memerlukannya, lalu ketuk **Simpan**. Baris di atas
   sekarang bertuliskan **Kunci Anda**.
4. **Tambahkan akun.** Di layar utama pilih **Tambah layanan**, lalu layanannya. Formulir bertuliskan
   **Memakai kunci Anda sendiri**. Ketuk **Tambah**. Browser membuka halaman masuk layanan: masuklah dan izinkan
   akses. Saat halaman bertuliskan **Signed in**, kembali ke Tendrive. Akun muncul di daftar dan di File Manager.

Jika Anda menambah layanan yang belum punya kunci, formulir sendiri meminta Client ID dan Client secret: isi
(secret hanya jika layanan memerlukannya) lalu ketuk **Tambah**. Tendrive menyimpannya sebagai kunci layanan,
seolah-olah Anda menyimpannya di **Pengaturan → Kunci OAuth**.

## Memindahkan kunci ke ponsel

Client ID panjangnya 15 sampai 80 karakter; tidak ada yang mau mengetiknya. Pilih salah satu cara:

- **Lakukan semuanya di ponsel.** Buka konsol di browser ponsel, tekan dan tahan pada nilainya, pilih
  **Salin**, pindah ke Tendrive, tekan dan tahan di kolomnya lalu pilih **Tempel**.
- **Dari komputer.** Kirim nilai-nilai itu ke diri sendiri (e-mail, catatan yang tersinkron, pesan) dan salin dari
  sana di ponsel. Hapus pesan itu setelahnya: secret adalah kata sandi.

## Mengganti atau menghapus kunci

Kunci di **Pengaturan → Kunci OAuth** adalah kunci yang dipakai setiap akun baru dari layanan itu. Simpan kunci baru
di sana, lalu buka setiap akun yang memakainya dan pilih **Masuk lagi**: akun beralih ke kunci baru. **Hapus**
membuang kunci; akun tetap berfungsi, tetapi **Masuk lagi** berikutnya memerlukan kunci.

## Kunci untuk satu akun saja

Sebuah akun juga dapat memiliki kunci sendiri, misalnya akun Google kedua (setiap akun Google memerlukan
aplikasinya sendiri). Saat menambahkan akun, aktifkan **Pakai kunci yang berbeda untuk akun ini** lalu isi **Client ID khusus akun ini**
dan **Client secret khusus akun ini**;
pada akun yang sudah ada, pakai **Ubah**, lalu **Masuk lagi**. **Detail**-nya bertuliskan **Kunci milik akun ini**.
Kosongkan Client ID itu untuk kembali ke kunci di Pengaturan.

## Saat proses masuk gagal

Tendrive menampilkan **Gagal masuk** dengan petunjuk dan pesan dari layanan itu sendiri. Halaman setiap layanan punya
daftarnya sendiri; penyebab yang paling umum:

| Pesan menyebut | Artinya |
| --- | --- |
| `redirect_uri_mismatch`, `AADSTS50011`, `invalid redirect_uri` | URL pengalihan yang terdaftar di layanan berbeda dari yang ditampilkan Tendrive. Periksa `http`, host, port, dan garis miring di akhir. |
| `invalid_client`, `unauthorized_client` | Client ID atau secret salah, atau milik layanan lain. Tempel keduanya lagi. |
| `access_denied` | Akses ditolak di browser. Masuk lagi dan izinkan. |
| `code has expired` | Proses masuk terlalu lama. Mulai lagi dan selesaikan dalam beberapa menit. |
