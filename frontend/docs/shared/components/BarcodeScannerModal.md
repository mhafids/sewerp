# BarcodeScannerModal

## Daftar Isi
- [1. Overview & File Target](#1-overview--file-target)
- [2. Rule & Kontrak](#2-rule--kontrak)
- [3. Design Specification](#3-design-specification)
- [4. Customizability Architecture](#4-customizability-architecture)
- [5. API Reference](#5-api-reference)
- [6. Implementation Walkthrough](#6-implementation-walkthrough)
- [7. Consumption Walkthrough](#7-consumption-walkthrough)
- [8. Test Scenarios — UX, Tata Letak & Accessibility](#8-test-scenarios--ux-tata-letak--accessibility)

---

## 1. Overview & File Target
- **Target**: `src/shared/components/scanner/CameraBarcodeScannerModal.tsx`
- **Fungsi**: Pemindai barcode SPK/Order 10-karakter Base-36 via kamera belakang (`BarcodeDetector`), input manual, maupun USB/Bluetooth barcode gun (`Enter`).

## 2. Rule & Kontrak
- **MUST**: Matikan stream kamera (`track.stop()`) saat modal ditutup (`onCleanup` / `onClose`).
- **MUST**: Validasi format 10-karakter Base-36 uppercase (`/^[0-9A-Z]{10}$/`).

## 3. Design Specification
- Dibungkus `AdaptiveSheetModal` (`z-50`), area preview kamera `aspect-video rounded-xl bg-black`, input manual `text-base font-mono uppercase tracking-wider`.

## 4. Customizability Architecture
- `isOpen`, `onScan`, `onClose`, `title`, `ref` methods (`startCamera()`, `stopCamera()`).

## 5. API Reference
| Prop / Method | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `isOpen` | `boolean` | — | Status buka modal |
| `onScan` | `(code: string) => void` | — | Callback saat kode valid terbaca |
| `onClose` | `() => void` | — | Callback tutup |
| `ref.startCamera()` | `() => Promise<void>` | — | Mulai kamera manual |
| `ref.stopCamera()` | `() => void` | — | Hentikan kamera |

## 6. Implementation Walkthrough
```tsx
import { createSignal, onCleanup } from 'solid-js';
import { AdaptiveSheetModal } from '@/shared/components/ui/Modal';
import { Button } from '@/shared/components/ui/Button';

export function CameraBarcodeScannerModal(props: { isOpen: boolean; onClose: () => void; onScan: (code: string) => void }) {
  const [manualCode, setManualCode] = createSignal('');
  const [error, setError] = createSignal<string | null>(null);
  let stream: MediaStream | null = null;

  const stopCamera = () => {
    stream?.getTracks().forEach((t) => t.stop());
    stream = null;
  };
  onCleanup(stopCamera);

  const submitCode = () => {
    const clean = manualCode().trim().toUpperCase();
    if (!/^[0-9A-Z]{10}$/.test(clean)) return setError('Kode SPK harus 10 karakter (0-9, A-Z)');
    setError(null);
    props.onScan(clean);
  };

  return (
    <AdaptiveSheetModal isOpen={props.isOpen} onClose={() => { stopCamera(); props.onClose(); }} title="Scan Barcode SPK">
      <div class="space-y-4">
        <div class="aspect-video rounded-xl bg-slate-900 flex items-center justify-center text-white text-xs">Preview Kamera Belakang</div>
        <input
          type="text"
          value={manualCode()}
          onInput={(e) => setManualCode(e.currentTarget.value.toUpperCase())}
          onKeyDown={(e) => e.key === 'Enter' && submitCode()}
          placeholder="Contoh: 1ZTI8TUUYR"
          class="w-full h-12 px-4 rounded-xl border border-matcha-200 font-mono text-base uppercase tracking-wider"
        />
        {error() && <p class="text-xs text-rose-600">{error()}</p>}
        <Button variant="primary" size="floor" fullWidth onClick={submitCode}>Cari SPK</Button>
      </div>
    </AdaptiveSheetModal>
  );
}
```

## 7. Consumption Walkthrough
```tsx
<CameraBarcodeScannerModal isOpen={scanOpen()} onClose={() => setScanOpen(false)} onScan={(code) => navigate(`/production/my?spk=${code}`)} />
```

## 8. Test Scenarios — UX, Tata Letak & Accessibility

| Scenario ID | Tipe | Kategori | Viewport & Precondition | Langkah / Trigger (When) | Hasil yang Diharapkan (Then) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `TS-SCN-POS-01` | Positive | UX | `360x800`, modal terbuka | Ketik `1zti8tuuyr` lalu tekan `Enter` | Otomatis uppercase `1ZTI8TUUYR` dan memanggil `onScan('1ZTI8TUUYR')`. |
| `TS-SCN-NEG-01` | Negative | UX / Validasi | `360x800` | Input `123` lalu klik `Cari SPK` | Menampilkan error `"Kode SPK harus 10 karakter (0-9, A-Z)"`, `onScan` tidak dipanggil. |
