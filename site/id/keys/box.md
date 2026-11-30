# Box

Anda mendaftarkan aplikasi di Box Developer Console dengan akun Box Anda. Gratis.

| | |
| --- | --- |
| **Di mana** | [app.box.com/developers/console](https://app.box.com/developers/console) |
| **Waktu** | sekitar 5 menit |
| **URL pengalihan** | `http://127.0.0.1:53682/` |
| **Anda mendapat** | Client ID dan Client Secret, masing-masing 32 karakter |

## 1. Buat aplikasi

1. Buka [Developer Console](https://app.box.com/developers/console) dan masuk dengan akun Box Anda. Kunjungan pertama
   mungkin meminta Anda menyetujui ketentuan pengembang.
2. Ketuk **Create New App** (atau **New App**, atau **My Apps → Create New App**, tergantung versi konsolnya).
3. Tipe aplikasi: **Custom App** (di konsol yang lebih baru disebut **User**).
4. **App name:** `Tendrive`. Jika diminta **Purpose**, pilih **Automation**. **Next**.
5. **Authentication method:** **User Authentication (OAuth 2.0)**. Bukan *Server Authentication* (JWT atau Client
   Credentials): keduanya tidak memberi sesi masuk yang tahan lama, dan pilihan ini tidak bisa diubah nanti.
6. Ketuk **Create App**. Aplikasi terbuka di tab **Configuration**.

## 2. Konfigurasikan

Di tab **Configuration**:

1. **OAuth 2.0 Credentials:** **Client ID** sudah ditampilkan; untuk **Client Secret** ketuk **Fetch Client Secret**
   (atau tombol salin di sebelahnya). Simpan keduanya.
2. **OAuth 2.0 Redirect URI:** `http://127.0.0.1:53682/`. `http` biasa diperbolehkan untuk alamat ini; pertahankan
   garis miring di akhir, dan hanya sisakan satu URI ini.
3. **Application Scopes:** centang **Read all files and folders stored in Box** dan
   **Write all files and folders stored in Box**.
4. Ketuk **Save Changes** di kanan atas.

## 3. Di Tendrive

1. Geser ke bawah, **Pengaturan → Kunci OAuth → Box**. Tempel Client ID dan Client Secret, **Simpan**.
2. **Tambah layanan → Box**. File Manager menolak sumber yang namanya diawali "Box", jadi Tendrive menyarankan
   `MyBox`. Ketuk **Tambah**.
3. Masuk ke Box. Ia meminta Anda **Grant access to Box**: ketuk itu.
4. Halaman bertuliskan **Signed in**. Kembali ke Tendrive.

## Pemecahan masalah

| Yang Anda lihat | Yang harus dilakukan |
| --- | --- |
| `redirect_uri_mismatch` atau `insecure_redirect_uri` | Redirect URI harus persis `http://127.0.0.1:53682/`: bukan `https`, bukan `localhost`. Perbaiki dan **Save Changes**. |
| `redirect_uri_missing` | Lebih dari satu redirect URI dikonfigurasi. Sisakan hanya `http://127.0.0.1:53682/`. |
| `invalid_client` | Client ID atau secret salah tempel. Salin lagi dari **Configuration**. |
| *This app is not authorized by your enterprise* | Akun Box bisnis yang administratornya membatasi aplikasi. Minta mereka mengaktifkannya di Admin Console. |
| Unggahan gagal dengan kesalahan izin | **Write all files and folders** belum dicentang atau belum disimpan. Centang, **Save Changes**, lalu **Masuk lagi**. |
