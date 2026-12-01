# Tendrive

Tendrive menempatkan penyimpanan cloud Anda di **File Manager** BlackBerry 10, di samping penyimpanan ponsel itu
sendiri: Google Drive, OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP, SMB, dan S3. Setiap akun adalah
sebuah folder yang Anda buka seperti folder lain. Folder didaftar saat Anda membukanya dan berkas diambil saat Anda
mengetuknya; apa yang Anda salin, ganti namanya, atau hapus dikembalikan ke layanan. Tidak ada yang dicerminkan di
ponsel, dan setiap aplikasi yang membuka berkas lewat File Manager dapat memakai cloud Anda.

::: warning Ponsel yang di-root
Tendrive memerlukan ponsel BlackBerry 10.3.3 yang **di-root**: menambahkan sumber ke File Manager menulis pengaturan
sistem yang hanya boleh ditulis oleh root. Ini proyek independen, tidak berafiliasi dengan Google, Microsoft,
Dropbox, Box, Yandex, MEGA, atau BlackBerry. Gunakan dengan risiko Anda sendiri.
:::

## Fungsinya

**Akun**
- Google Drive (My Drive dan Shared with me), OneDrive, Dropbox, Box, Yandex Disk, MEGA, WebDAV, FTP, SFTP
  (kata sandi atau kunci privat), SMB (berbagi Windows) dan penyimpanan yang kompatibel dengan S3.
- Masuk lewat browser yang Anda pilih di ponsel; halaman Tendrive memberi tahu kapan harus kembali.
- Ganti nama akun, ubah detail loginnya, urutkan ulang daftar, nyalakan dan matikan akun.
- Detail akun: koneksi, penyimpanan yang terpakai dan yang kosong, kunci server SFTP, cache File Manager.

**Di File Manager**
- Setiap akun adalah sebuah sumber, sesuai permintaan: tanpa sinkronisasi, tanpa salinan di ponsel.
- Kosongkan cache File Manager, untuk satu akun atau semuanya.
- Bagikan berkas ke sebuah akun dari aplikasi apa pun; pengunggahan terus berjalan setelah Anda menutup Tendrive.
- Batas transfer paralel (default 2) menjaga memori tetap terkendali.

**Keamanan**
- Berkas yang menyimpan akun Anda selalu terenkripsi.
- Frasa sandi opsional, tidak pernah disimpan: dengannya, tidak ada yang dapat dibaca dari penyimpanan ponsel.
- Kunci masuk Anda sendiri untuk setiap layanan, disimpan di berkas terenkripsi itu. Lihat
  [Penyiapan layanan](./keys/).
- Kunci server SFTP disematkan saat pertama kali Anda terhubung.

**Di BlackBerry 10**
- Mesin mulai saat boot, dan sumber Anda kembali dengan sendirinya setelah ponsel dimulai ulang.
- Pengaturan ada di menu yang muncul saat menggeser ke bawah.
- Inggris, Jerman, Prancis, Hindi, Indonesia, Italia, Polandia, Rusia, Ukraina, dan Vietnam.

## Cara kerjanya

Tendrive terdiri dari dua program dalam satu paket:

- **Mesin** (`tendrived`) berjalan di latar belakang, juga saat aplikasi ditutup. Ia berbicara dengan layanan Anda
  lewat [rclone](https://rclone.org) dan menyajikan setiap akun ke ponsel sendiri, di alamat yang hanya dapat
  dijangkau ponsel.
- **Aplikasi** adalah tempat Anda menambah dan mengelola akun. Ia mendaftarkan setiap akun ke layanan folder jaringan
  milik File Manager, dan begitulah cara File Manager menampilkannya.

### Dibangun di atas

- **[rclone](https://rclone.org)** ([kode sumber](https://github.com/rclone/rclone), lisensi MIT) adalah dasar
  mesin: semua layanan yang didukung Tendrive, proses masuk, dan folder jaringan yang disajikannya berasal dari
  rclone, dengan beberapa perubahan untuk BlackBerry 10 dan untuk File Manager.
- **[bb-fme](https://github.com/JBraddockm/bb-fme)** pertama kali mendokumentasikan cara menambahkan folder sebagai
  sumber di File Manager BlackBerry 10. Tendrive mendaftarkan akunnya dengan cara yang sama.

## Yang Anda perlukan

- Ponsel BlackBerry 10.3.3 yang di-root.
- Patch memori untuk layanan latar belakang (addon *headless-mem*), yang menaikkan batasnya dari 30 MB menjadi
  128 MB. Tendrive menawarkan untuk memasangnya dari halaman **Tentang**.
- Browser modern di ponsel untuk proses masuk: Google menolak browser bawaan ponsel.
- Untuk Google Drive, OneDrive, Dropbox, Box, dan Yandex Disk, kunci masuk Anda sendiri untuk setiap layanan:
  [Penyiapan layanan](./keys/) menunjukkan caranya, selangkah demi selangkah.

## Memulai

1. Pasang Tendrive dan buka. Jika halaman **Tentang** menawarkan patch memori, pasanglah.
2. Untuk layanan yang masuk dengan OAuth (Google Drive, OneDrive, Dropbox, Box, Yandex Disk), buat dulu kunci Anda:
   ikuti halamannya di [Penyiapan layanan](./keys/).
3. Pilih **Tambah layanan**, pilih layanannya, lalu masuk.
4. Buka File Manager: akunnya ada di sana, di samping penyimpanan ponsel.

File Manager punya aturan sendiri yang ditangani Tendrive untuk Anda. Nama sebuah sumber tidak boleh diawali OneDrive,
Dropbox, atau Box, jadi Tendrive menyarankan nama seperti `MyOneDrive`. File Manager mengurutkan sumber dengan
sendirinya. Dan ia hanya membaca daftar sumber saat layanan jaringannya mulai, jadi Tendrive menawarkan untuk memulai
ulang layanan itu setelah Anda menambah atau mengganti nama sebuah akun.
