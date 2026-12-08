# Dropbox

Anda mendaftarkan aplikasi di Dropbox App Console dengan akun Dropbox Anda. Gratis dan tidak perlu ditinjau untuk
pemakaian sendiri.

| | |
| --- | --- |
| **Di mana** | [dropbox.com/developers/apps](https://www.dropbox.com/developers/apps) |
| **Waktu** | sekitar 5 menit |
| **URL pengalihan** | `http://localhost:53682/` |
| **Allow public clients** | Allow |
| **Anda mendapat** | App key, 15 karakter. (App secret di sebelahnya tidak diperlukan.) |

## 1. Buat aplikasi

1. Buka [dropbox.com/developers/apps/create](https://www.dropbox.com/developers/apps/create) dan masuk dengan akun
   Dropbox Anda.
2. **Choose an API:** **Scoped access** (di beberapa versi halaman tertulis *Dropbox API*).
3. **Choose the type of access you need:** **Full Dropbox**. (*App folder* hanya akan menampilkan satu folder ke
   Tendrive.)
4. **Name your app:** nama dipakai bersama oleh seluruh Dropbox, jadi buat milik Anda: `Tendrive-namaanda`. Jika sudah
   dipakai, tambahkan sesuatu.
5. Centang persetujuan jika diminta dan ketuk **Create app**. Halaman aplikasi terbuka di tab **Settings**.

## 2. Izin

Buka tab **Permissions** dan centang:

- `account_info.read`
- `files.metadata.write`
- `files.content.write`
- `files.content.read`
- `sharing.write`

Dropbox ikut mencentang `files.metadata.read` dan `sharing.read`. Ketuk **Submit** di bawah.

::: warning Sebelum masuk
Dropbox memberikan izin yang tercentang pada saat Anda masuk. Jika Anda mengubahnya kemudian, pilih
**Masuk lagi** pada akun di Tendrive.
:::

## 3. URL pengalihan, klien publik, dan kunci

1. Kembali ke tab **Settings**, cari **OAuth 2 → Redirect URIs**. Ketik `http://localhost:53682/` dan ketuk **Add**.
   URL itu muncul di daftar di atas kolom.
2. Di bagian **OAuth 2** yang sama, atur **Allow public clients** ke **Allow**. Tendrive masuk dengan PKCE, yang
   dikendalikan sakelar ini: dengan **Disallow**, Dropbox menolak proses masuk.
3. Di tab yang sama, **App key** adalah Client ID: satu-satunya nilai yang dibutuhkan Tendrive. **App secret** di
   bawahnya boleh dibiarkan: dengan PKCE, proses masuk tidak memerlukannya.

## 4. Di Tendrive

1. Geser ke bawah, **Pengaturan → Kunci OAuth → Dropbox**. Tempel App key di **Client ID**, biarkan **Client secret**
   kosong, lalu ketuk **Simpan**.
2. **Tambah layanan → Dropbox**. File Manager menolak sumber yang namanya diawali "Dropbox", jadi Tendrive
   menyarankan `MyDropbox`. Ketuk **Tambah**.
3. Masuk ke Dropbox. Ia menampilkan nama aplikasi Anda dan apa yang diminta: ketuk **Allow**.
4. Halaman bertuliskan **Signed in**. Kembali ke Tendrive.

## Perlu diketahui

Aplikasi baru berstatus *development*, yang mengizinkan pemilik dan hingga 500 pengguna: Anda satu-satunya. Tidak ada
yang kedaluwarsa; Anda tidak perlu mengajukan ke production.

## Pemecahan masalah

| Yang Anda lihat | Yang harus dilakukan |
| --- | --- |
| `Invalid redirect_uri` | Daftar Redirect URIs harus berisi persis `http://localhost:53682/`, dengan `http`, `localhost`, dan garis miring di akhir. |
| Dropbox menolak proses masuk padahal daftar Redirect URIs sudah benar | **OAuth 2 → Allow public clients** harus **Allow** (langkah 3). Ubah, lalu **Masuk lagi**. |
| `invalid_client` atau *Invalid client_id* | App key salah tempel. Salin lagi dari **Settings**. Jika Anda juga menyimpan App secret, itu bisa jadi masalahnya: ketuk **Hapus**, lalu simpan App key saja. (Kolom secret yang kosong mempertahankan secret yang sudah tersimpan.) |
| Akun bekerja tetapi unggahan atau penggantian nama gagal dengan `missing_scope` | Ada izin yang belum dicentang atau belum dikirim. Centang daftar di langkah 2, **Submit**, lalu **Masuk lagi**. |
| Akun hanya menampilkan satu folder | Aplikasi dibuat dengan akses *App folder*. Buat aplikasi baru dengan **Full Dropbox**. |
