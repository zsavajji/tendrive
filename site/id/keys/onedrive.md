# OneDrive

Anda mendaftarkan aplikasi di Microsoft Azure (Microsoft Entra ID) dengan akun Microsoft. Mendaftarkan aplikasi itu
gratis, tetapi Microsoft meminta akun Azure terlebih dulu.

| | |
| --- | --- |
| **Di mana** | [portal.azure.com](https://portal.azure.com/), **App registrations** |
| **Waktu** | sekitar 15 menit, lebih lama pada kali pertama jika Anda memerlukan akun Azure |
| **URL pengalihan** | `http://localhost:53682/`, platform **Web** |
| **Anda mendapat** | Application (client) ID seperti `1a2b3c4d-…` (36 karakter), dan Value rahasia sepanjang sekitar 40 karakter |

## 1. Akun Azure

Buka [portal.azure.com](https://portal.azure.com/) dan masuk dengan akun Microsoft Anda (yang dipakai OneDrive Anda
paling mudah). Jika portal terbuka, lanjut ke langkah 2.

Jika diminta mendaftar, buat [akun Azure gratis](https://azure.microsoft.com/free/) dengan akun Microsoft yang sama.
Microsoft memverifikasi Anda dengan nomor telepon, alamat, dan kartu kredit; pendaftaran aplikasi gratis dan tidak
ada yang ditagih untuknya.

## 2. Daftarkan aplikasi

1. Di bilah pencarian portal ketik `App registrations` lalu buka (atau langsung buka
   [App registrations](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade)).
2. Ketuk **New registration**.
3. **Name:** `Tendrive`.
4. **Supported account types:** *Accounts in any organizational directory (Any Microsoft Entra ID tenant -
   Multitenant) and personal Microsoft accounts (e.g. Skype, Xbox)*. Inilah pilihan yang membuat OneDrive pribadi
   bisa masuk; kalimatnya mungkin sedikit berbeda, tetapi pilihannya adalah yang menyebut *personal Microsoft
   accounts* (akun Microsoft pribadi).
5. **Redirect URI:** di kotak pertama pilih **Web**; di kotak kedua ketik `http://localhost:53682/`. Ketik, jangan
   tempel, agar tidak ada spasi yang ikut.
6. Ketuk **Register**.

**Overview** aplikasi terbuka. Salin **Application (client) ID**: itulah Client ID. (Bukan *Directory (tenant) ID*
atau *Object ID* di bawahnya.)

## 3. Buat client secret

1. Di menu kiri aplikasi buka **Certificates & secrets** (sertifikat dan rahasia), tab **Client secrets**, lalu ketuk
   **New client secret**.
2. **Description:** `Tendrive`. **Expires:** yang terlama yang ditawarkan (24 bulan). Ketuk **Add**.
3. Baris baru memiliki **Value** dan **Secret ID**. Salin **Value** sekarang: itulah Client secret, dan portal
   menyembunyikannya begitu Anda meninggalkan halaman.

::: warning Value, bukan Secret ID
Keduanya mirip. Secret ID yang salah: proses masuk lalu gagal dengan `AADSTS7000215`.
:::

## 4. Beri akses ke berkas Anda

1. Di menu kiri buka **API permissions** dan ketuk **Add a permission**.
2. Pilih **Microsoft Graph**, lalu **Delegated permissions**.
3. Pakai kotak pencarian untuk menemukan dan mencentang masing-masing izin berikut:
   `Files.Read`, `Files.ReadWrite`, `Files.Read.All`, `Files.ReadWrite.All`, `Sites.Read.All`, `offline_access`,
   `User.Read` (sudah ada di aplikasi baru).
4. Ketuk **Add permissions**. Daftar menampilkan semuanya dengan tipe *Delegated*.

## 5. Di Tendrive

1. Geser ke bawah, **Pengaturan → Kunci OAuth → OneDrive**. Tempel Client ID dan Value dari secret, **Simpan**.
2. **Tambah layanan → OneDrive**. File Manager menolak sumber yang namanya diawali "OneDrive", jadi Tendrive
   menyarankan `MyOneDrive`. Ketuk **Tambah**.
3. Masuk dengan akun Microsoft Anda. Microsoft mencantumkan apa yang diminta *Tendrive*, dengan aplikasi Anda
   ditandai *unverified* (belum diverifikasi): ini aplikasi Anda sendiri. Ketuk **Accept**.
4. Halaman bertuliskan **Signed in**. Kembali ke Tendrive.

## Menjaganya tetap berfungsi

Secret kedaluwarsa setelah jangka waktu yang Anda pilih (paling lama 24 bulan). Saat itu terjadi, proses masuk gagal
dengan `AADSTS7000222`. Buat secret baru (langkah 3), simpan di Tendrive, dan pilih **Masuk lagi** pada setiap akun
OneDrive.

## Pemecahan masalah

| Yang Anda lihat | Yang harus dilakukan |
| --- | --- |
| `AADSTS7000215` (invalid client secret) | Anda menyalin Secret ID, atau hanya sebagian dari Value. Buat secret baru dan salin **Value**-nya. |
| `AADSTS50011` (redirect URI mismatch) | Di **Authentication**, platform **Web** harus berisi persis `http://localhost:53682/`. |
| `AADSTS700025` (public client) | URL pengalihan ditambahkan di *Mobile and desktop applications*. Hapus dari sana dan tambahkan di **Web**, atau hapus secret di Tendrive dan simpan hanya Client ID. |
| `userAudience` atau *not enabled for consumers*, atau `AADSTS50020` | Tipe akun yang didukung tidak mencakup akun pribadi. Buat pendaftaran baru dengan pilihan di langkah 2.4. |
| *Need admin approval* | Akun kantor atau sekolah yang organisasinya memblokir aplikasi belum terverifikasi. Minta administratornya menyetujui aplikasi, atau daftarkan di direktori organisasi itu sendiri. |
| `AADSTS7000222` (secret kedaluwarsa) | Lihat *Menjaganya tetap berfungsi* di atas. |
