# Google Drive

Anda mendaftarkan aplikasi di konsol Google Cloud dengan akun Google Anda, dalam mode **Personal** dari Google:
aplikasi khusus untuk akun Anda sendiri. Gratis, Google tidak meninjaunya, dan sesi masuknya tidak kedaluwarsa.

| | |
| --- | --- |
| **Di mana** | [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal) (konsol Google Cloud) |
| **Waktu** | sekitar 5 menit |
| **URL pengalihan** | tidak ada untuk klien **Desktop app** (disarankan); `http://127.0.0.1:53682/` untuk klien **Web application** |
| **Anda mendapat** | Client ID yang berakhiran `.apps.googleusercontent.com`, dan Client secret yang diawali `GOCSPX-` |

::: info Satu aplikasi per akun Google
Aplikasi Personal hanya mengizinkan akun Google yang membuatnya; akun lain ditolak dengan `client_user_mismatch`.
Buatlah saat Anda masuk dengan akun yang Drive-nya ingin Anda pakai di Tendrive.
Untuk akun Google lain, lihat [Akun Google lainnya](#more-google-accounts).
:::

## 1. Buat aplikasi

1. Buka [console.cloud.google.com/auth/overview/personal](https://console.cloud.google.com/auth/overview/personal),
   halaman pengenalan Google untuk mode Personal, dan masuk dengan akun Google yang Drive-nya ingin Anda pakai di
   Tendrive. Setujui ketentuan jika ini kunjungan pertama Anda.
2. Isi yang diminta (nama aplikasi `Tendrive`, e-mail Anda) dan konfirmasi. Halaman itu membuat proyek, menyiapkan
   aplikasi, dan membuat klien OAuth sekaligus.
3. Salin **Client ID** dan **Client secret** yang ditampilkan, sekarang juga: Google menampilkan secret **hanya
   sekali ini** dan sesudahnya hanya menyimpan empat karakter terakhirnya.
4. Periksa jenis klien: buka [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients)
   dan baca kolom **Type**.
   - **Desktop app**: tidak ada yang perlu dilakukan lagi. Ini jenis yang sebaiknya dipilih: Google menerima
     pengalihan Tendrive tanpa perlu didaftarkan.
   - **Web application**: buka klien, di bawah **Authorized redirect URIs** ketuk **Add URI**, masukkan persis
     `http://127.0.0.1:53682/` (`http`, `127.0.0.1`, bukan `localhost`, dengan garis miring di akhir) lalu **Save**.
     Tanpa itu Google menolak proses masuk. Perubahan bisa butuh beberapa menit untuk berlaku.

   Jika Anda membuat klien sendiri dengan **Create client**: pilih **Desktop app** sebagai Application type.

## 2. Aktifkan Google Drive API

1. Buka [halaman Google Drive API](https://console.cloud.google.com/apis/library/drive.googleapis.com).
2. Pastikan proyek yang tertulis di bagian atas adalah proyek yang baru dibuat mode Personal (buka pemilih proyek
   untuk menggantinya).
3. Ketuk **Enable**. Halaman berubah menjadi detail API, dengan tombol **Disable API**: artinya sudah aktif.

## 3. Di Tendrive

1. Geser ke bawah, **Pengaturan → Kunci OAuth → Google Drive**. Tempel Client ID dan Client secret, **Simpan**.
2. **Tambah layanan → Google Drive → Tambah**. Browser membuka halaman masuk Google.
3. Pilih akun yang membuat aplikasi.
4. Google mencantumkan apa yang diminta Tendrive: izinkan akses ke berkas Google Drive Anda dan ketuk **Continue**.
5. Halaman bertuliskan **Signed in**. Kembali ke Tendrive: akun menampilkan **My Drive** dan **Shared with me**.

::: tip Secret hilang?
Buka [Google Auth Platform → Clients](https://console.cloud.google.com/auth/clients) di proyek aplikasi, buka klien,
ketuk **Add secret**, salin yang baru dan simpan di Tendrive. Lalu nonaktifkan dan hapus yang lama.
:::

## 4. Akun Google lainnya {#more-google-accounts}

Setiap akun Google memerlukan aplikasi Personal-nya sendiri, dan Tendrive dapat memberi setiap akun kunci miliknya
sendiri.

1. Di browser, masuk ke Google dengan akun **yang lain** (atau pakai jendela pribadi), lalu ulangi langkah 1 dan 2
   dengannya: Anda mendapat aplikasi kedua, di proyek kedua, dengan Client ID dan secret sendiri.
2. Di Tendrive, pilih **Tambah layanan → Google Drive**. Biarkan kunci di Pengaturan apa adanya: kunci itu milik akun
   pertama Anda.
3. Aktifkan **Pakai kunci yang berbeda untuk akun ini**, isi **Client ID khusus akun ini** dan
   **Client secret khusus akun ini** dengan nilai aplikasi kedua, lalu ketuk **Tambah**.
4. Masuk dengan akun kedua.

**Detail** akun itu kemudian bertuliskan **Kunci milik akun ini**. Untuk kembali ke kunci di Pengaturan, buka akun,
pilih **Ubah**, kosongkan Client ID akun ini, **Simpan**, lalu **Masuk lagi**.

## Pemecahan masalah

| Yang Anda lihat | Yang harus dilakukan |
| --- | --- |
| `client_user_mismatch` | Anda masuk dengan akun Google yang berbeda dari yang membuat aplikasi. Pilih akun itu saat masuk, atau beri akun ini kunci dari aplikasinya sendiri (langkah 4). |
| *Access blocked: … request is invalid*, `Error 400: redirect_uri_mismatch` | Klien itu bertipe Web application tanpa URL pengalihan Tendrive. Tambahkan `http://127.0.0.1:53682/` ke Authorized redirect URIs-nya (langkah 1.4), atau buat klien Desktop app dan tempel kuncinya di Tendrive. |
| `invalid_client` | Client ID atau secret salah tempel, atau secret sudah dihapus. Buat secret baru (tips di atas). |
| `Google Drive API has not been used in project … or it is disabled` | API belum aktif di proyek aplikasi. Lakukan langkah 2 dengan proyek itu terpilih. |
| Mode Personal tidak ditawarkan, atau halaman meminta organisasi | Akun tersebut milik organisasi Google Workspace yang administratornya membatasi aplikasi. Tanyakan kepada mereka, atau pakai akun Google pribadi. |
