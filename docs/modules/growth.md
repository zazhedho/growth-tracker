# Catatan Tumbuh

Dashboard untuk dua orang tua yang berbagi catatan tumbuh kembang anak. Setiap orang memakai akunnya sendiri. Satu akun dapat bergabung dengan beberapa keluarga dan setiap keluarga dapat menyimpan beberapa profil anak.

Dashboard Next.js ada di `frontend/`. `src/app` berisi layout dan halaman, `src/components` berisi UI,
`src/hooks` mengelola sesi, `src/services` menangani HTTP, dan `public` menyimpan tabel WHO.
Next.js meneruskan permintaan `/api/*` ke Go melalui `BACKEND_URL`.

## Cara mulai

1. Jalankan Go dengan PostgreSQL (`make run`). Jalankan `npm ci` dan `npm run dev` di `frontend/`, lalu buka `http://localhost:3000`.
2. Daftarkan akun pertama dan pilih **Buat keluarga**. Tambahkan profil anak.
3. Dari **Undang anggota**, buat tautan. Bagikan secara pribadi ke orang tua kedua. Tautan berlaku 72 jam dan hanya bisa dipakai sekali.
4. Buka tautan di browser atau profil browser lain. Daftar atau masuk dengan akun kedua lalu pilih **Terima undangan**.
5. Kedua akun dapat mencatat dan mengoreksi pengukuran serta mengisi checklist perkembangan. Riwayat pengukuran menyimpan akun pembuat dan pengubah terakhir.

## Modul backend

| Modul | Tanggung jawab |
| --- | --- |
| `family` | Keluarga, keanggotaan, dan undangan |
| `child` | Profil anak dan pencarian anak sesuai keanggotaan |
| `measurement` | Riwayat, pencatatan, dan koreksi pengukuran |
| `milestone` | Checklist perkembangan dan status pengamatan |

Setiap modul punya handler, service, repository, dan pendaftaran rute sendiri. Wiring modul `child`
membuat service untuk profil dan pencarian anak. Registry utama memasok service yang sama ke
`measurement` dan `milestone` sebelum rute didaftarkan. Query catatan membatasi akses berdasarkan
keanggotaan keluarga. Pengaturan zona waktu tersedia di router utama.

## API

Dapatkan Bearer token dari `POST /api/user/login` untuk rute yang membutuhkan autentikasi. `GET /api/growth/settings` bersifat publik. Akun yang tidak tergabung dalam keluarga memperoleh 404 untuk data keluarga tersebut. Token undangan disimpan sebagai hash, lalu dikonsumsi dalam transaksi yang sama dengan penambahan anggota.

| Metode dan rute | Input | Respons sukses |
| --- | --- | --- |
| `GET /api/growth/settings` | — | 200, zona waktu aplikasi |
| `GET /api/families` | — | 200, daftar keluarga beserta peran akun |
| `POST /api/families` | `name` | 201, keluarga dengan peran `owner` |
| `POST /api/families/:family_id/invitations` | — | 201, `token` dan `expires_at` untuk pemilik |
| `POST /api/family-invitations/accept` | `token` | 200, `family_id` |
| `GET /api/families/:family_id/children` | — | 200, daftar anak |
| `POST /api/families/:family_id/children` | `name`, `birth_date`, `sex` (`F` atau `M`) | 201, profil anak |
| `GET /api/children/:child_id/measurements` | — | 200, riwayat dari tanggal terlama |
| `POST /api/children/:child_id/measurements` | `measured_on` dan minimal satu dari `weight_kg`, `length_cm`, `head_cm` | 201, pengukuran |
| `PUT /api/children/:child_id/measurements/:measurement_id` | Sama seperti saat membuat. Nilai yang kosong dikosongkan. | 200, pengukuran yang dikoreksi |
| `GET /api/children/:child_id/milestones` | — | 200, checklist dan status tersimpan |
| `PUT /api/children/:child_id/milestones/:milestone_id` | `status` (`seen`, `not_seen`, atau `unobserved`) | 204 |

Kirim input tanggal sebagai `YYYY-MM-DD`. Tanggal ukur harus pada atau setelah kelahiran dan sampai hari ini.

## Sumber rujukan

- [WHO Weight-for-age](https://www.who.int/tools/child-growth-standards/standards/weight-for-age), [Length/height-for-age](https://www.who.int/tools/child-growth-standards/standards/length-height-for-age), dan [Head circumference-for-age](https://www.who.int/tools/child-growth-standards/standards/head-circumference-for-age). Grafik mengambil titik bulanan usia 0–24 bulan dari kolom SD2neg, SD0 dan SD2 tabel WHO untuk perempuan dan laki-laki. Ukur panjang badan berbaring untuk perbandingan dengan kurva panjang. Hasil ukur setelah rentang grafik tetap ada di riwayat.
- [Buku KIA 2024](https://kesprimkom.kemkes.go.id/konten/146/143/0/buku-kesehatan-ibu-dan-anak-kia). Checklist mengambil contoh pengamatan dari penanda perkembangan Buku KIA. Gunakan catatan di dashboard sebagai bahan diskusi saat konsultasi.

## Tes integrasi

Arahkan `GROWTH_TRACKER_TEST_DATABASE_URL` ke database PostgreSQL pengujian, lalu jalankan `make test`. Tes membuat skema sementara dan mencakup daftar keluarga, akun kedua, undangan sekali pakai, isolasi antar keluarga, koreksi pengukuran, dan checklist bersama.

Di `frontend/`, jalankan `npm test` untuk tes tanggal/usia dan `npm run build` untuk memeriksa build Next.js.
