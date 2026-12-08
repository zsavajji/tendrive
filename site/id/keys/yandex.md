# Yandex Disk

Anda mendaftarkan aplikasi di Yandex OAuth dengan akun Yandex Anda. Gratis dan tidak perlu ditinjau.

| | |
| --- | --- |
| **Di mana** | [oauth.yandex.com](https://oauth.yandex.com/) |
| **Waktu** | sekitar 5 menit |
| **URL pengalihan** | `http://127.0.0.1:53682/` |
| **Anda mendapat** | ClientID, 32 karakter. (Client secret di sebelahnya tidak diperlukan.) |

## 1. Buat aplikasi

1. Buka [oauth.yandex.com/client/new](https://oauth.yandex.com/client/new) dan masuk dengan akun Yandex tempat
   Disk Anda berada.
2. **Service name:** `Tendrive`. (Ikon bersifat opsional.)
3. **Platforms:** centang **Web services**. Di **Redirect URI** ketik `http://127.0.0.1:53682/`. (Jangan pakai
   *URL for debugging* yang disarankan.)
4. **Data access:** cari **Yandex.Disk REST API** dan centang:
   - **Read all of Yandex Disk** (`cloud_api:disk.read`)
   - **Write anywhere on Yandex Disk** (`cloud_api:disk.write`)
   - **Access information about Yandex Disk** (`cloud_api:disk.info`)

   Jangan hanya *Access to app folder*: Tendrive lalu hanya melihat satu folder.
5. **Email for communication:** alamat Anda.
6. Ketuk **Create app**.

## 2. Kunci

Halaman aplikasi menampilkan **ClientID** (Client ID) dan **Client secret**. Tendrive hanya membutuhkan ClientID:
aplikasi masuk dengan PKCE, yang tidak memerlukan secret. Anda bisa kembali ke
[oauth.yandex.com](https://oauth.yandex.com/) untuk melihatnya lagi.

## 3. Di Tendrive

1. Geser ke bawah, **Pengaturan → Kunci OAuth → Yandex Disk**. Tempel ClientID di **Client ID**, biarkan
   **Client secret** kosong, lalu ketuk **Simpan**.
2. **Tambah layanan → Yandex Disk → Tambah**.
3. Masuk ke Yandex. Ia menampilkan nama aplikasi Anda dan akses yang diminta: ketuk **Allow**.
4. Halaman bertuliskan **Signed in**. Kembali ke Tendrive.

## Pemecahan masalah

| Yang Anda lihat | Yang harus dilakukan |
| --- | --- |
| `redirect_uri does not match` atau *invalid redirect_uri* | Ubah aplikasi di [oauth.yandex.com](https://oauth.yandex.com/): **Redirect URI** harus persis `http://127.0.0.1:53682/`. |
| `invalid_client` | ClientID salah tempel, atau secret yang tersimpan tidak cocok dengannya. Ketuk **Hapus**, lalu simpan ClientID saja, disalin lagi dari halaman aplikasi. (Kolom secret yang kosong mempertahankan secret yang sudah tersimpan.) |
| Setiap folder menjawab *403 Forbidden* | Hanya *Access to app folder* yang dicentang. Ubah aplikasi, centang ketiga izin di langkah 1.4, lalu **Masuk lagi**. |
