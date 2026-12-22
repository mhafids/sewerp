# Auth & RBAC Guards (`guards/`)

## Daftar Isi
- [ProtectedRoute](./ProtectedRoute.md) — Auth guard -> `/login` redirect
- [RoleGuard](./RoleGuard.md) — Role-union guard -> `/403` atau custom `fallback`

## Global Guard Rules
1. **NEVER** simpan token di `localStorage` (gunakan `session.store.ts` in-memory).
2. **MUST** tampilkan `"Akses Ditolak (403)"` pada rute `/403` atau saat non-owner mengakses `/users`.
