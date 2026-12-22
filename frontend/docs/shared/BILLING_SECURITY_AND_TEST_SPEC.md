# Spesifikasi Validasi Strict, Keamanan & Test Matrix Backend Go (Billing, Sumopod QRIS & Payment Gateway)

Dokumen ini menjadi kontrak pasangan untuk validasi strict, enkripsi, dan skenario pengujian (Positive, Negative, Security) pada layanan Go Backend (`/api/v1/billing/*`).

## 1. Aturan Validasi Input Ketat (Go Struct & Handler)
1. **Tolak Unknown Fields (Anti Mass-Assignment)**:
   - Gunakan `dec := json.NewDecoder(r.Body); dec.DisallowUnknownFields()` pada seluruh endpoint `POST`/`PUT`/`PATCH` (`/payments`, `/payments/:id/void`, `/qris/payments`, `/payment-gateways/:id/status`).
2. **Validasi Pembayaran (`POST /api/v1/billing/payments`)**:
   - `order_id`: wajib ada, format UUID/ID valid, order berstatus selain `cancelled`.
   - `amount`: `int64 > 0`, divalidasi dalam transaksi DB (`SELECT ... FOR UPDATE` pada row order) agar `amount <= (total_amount - paid_amount)`.
   - `method`: enum ketat `manual_transfer | bank_transfer | cash | qris`.
   - Jika `method` adalah `manual_transfer` atau `bank_transfer`: `proof_asset_id` / `proof_file_path` **wajib ada** (tepat 1 foto), dan aset harus berstatus valid di `/api/v1/supporting/assets` dengan MIME `image/jpeg | image/png | image/webp` (validasi magic bytes di server).
   - `payment_date`: format `YYYY-MM-DD` valid.
3. **Validasi Sumopod QRIS (`POST /api/v1/billing/qris/payments`)**:
   - `X-Api-Key` Sumopod **hanya** disimpan di environment/secret manager server Go.
   - `payment_method_type_code`: hanya `QRIS` atau `QRIS_INSTANT`.
   - `currency`: wajib `IDR`; `amount`: `1000..10000000` dan `<= remaining`.
   - Jika `SUMOPOD_ENV=production` / `SUMOPOD_PROD_READY=true`, tolak startup/request bila `SUMOPOD_BASE_URL` masih mengarah ke `api-pay-sandbox.sumopod.com`.
   - Simpan `gross_amount`, `gateway_fee`, `net_amount` terpisah di ledger.
4. **Enkripsi Server-Side (AES-256-GCM)**:
   - Enkripsi kolom sensitif (`payment_link_url`, `reference_number`, payload mentah webhook, dan kredensial gateway) menggunakan AES-256-GCM dengan kunci dari KMS/env.
5. **Kontrol Akses (RBAC) & Webhook**:
   - `POST /payments/:id/verify`, `POST /payments/:id/void`, `PATCH /payment-gateways/:id/status`: **wajib role `owner`** (`403 Forbidden` untuk role lain).
   - Webhook Sumopod: wajib verifikasi signature HMAC-SHA256 sebelum mengubah status `pending` -> `paid`/`verified`.

## 2. Backend Go Test Matrix (`go test ./...`)

| Kategori | Skenario | Ekspektasi |
| :--- | :--- | :--- |
| **Positive** | `POST /payments` metode `manual_transfer` + 1 `proof_asset_id` valid | `201 Created`, status `recorded` |
| **Positive** | `POST /qris/payments` (`QRIS` & `QRIS_INSTANT`) + `Idempotency-Key` | `201 Created`, `fee` & `net_amount` tercatat |
| **Positive** | `POST /payments/:id/verify` oleh `owner` | `200 OK`, `paid_amount` order bertambah |
| **Negative** | `POST /payments` metode `manual_transfer` tanpa foto bukti | `422 Unprocessable Entity` |
| **Negative** | `POST /payments` dengan `amount > remaining` atau `amount <= 0` | `422 Unprocessable Entity` |
| **Negative** | `POST /payments/:id/void` dengan `reason` < 5 karakter | `422 Unprocessable Entity` |
| **Negative** | `POST /qris/payments` saat `SUMOPOD_PROD_READY=true` tapi URL sandbox | `412 Precondition Failed` / `500` |
| **Security** | Payload mengandung field terlarang (`status: "verified"`, `verified_by_user_id`) | `400 Bad Request` (DisallowUnknownFields) |
| **Security** | `POST /payments/:id/verify` atau `void` oleh non-owner (`admin`/`production_staff`) | `403 Forbidden` |
| **Security** | Race condition 2 request bayar bersamaan melebihi `remaining` | Request ke-2 ditolak `422`/`409` (DB row lock) |
| **Security** | Webhook Sumopod dengan signature HMAC invalid | `401 Unauthorized` |
| **Security** | Upload file non-gambar (`.html`/`.exe` dengan header palsu) | `422 Unprocessable Entity` (magic-bytes check) |
