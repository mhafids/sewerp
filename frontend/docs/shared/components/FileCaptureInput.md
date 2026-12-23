# FileCaptureInput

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
- **Target**: `src/shared/components/ui/FileCaptureInput.tsx`
- **Fungsi**: Input foto bukti cacat QC / bukti transfer / serah terima dengan kamera HP (`capture="environment"`) + kompresi client-side `< 1MB`.

## 2. Rule & Kontrak
- **MUST**: Label tombol kamera di QC mendukung teks `"Ambil Foto via Kamera HP"` untuk kontrak E2E `e2e-04`.
- **MUST**: Resize gambar ke maksimal `1200px` sebelum upload.

## 3. Design Specification
- Tombol `min-h-[48px] w-full rounded-xl border-2 border-dashed border-matcha-200 bg-matcha-50/50`.

## 4. Customizability Architecture
- `label`, `accept`, `capture`, `maxSizeKb`, `onCapture`, `onRemove`.

## 5. API Reference
| Prop | Type | Default | Required | Description |
| :--- | :--- | :--- | :--- | :--- |
| `label` | `string` | `'Ambil Foto via Kamera HP'` | No | Label tombol |
| `capture` | `'environment' \| 'user'` | `'environment'` | No | Mode kamera |
| `onCapture` | `(file: File, previewUrl: string) => void` | — | Yes | Callback file siap upload |

## 6. Implementation Walkthrough
```tsx
import { mergeProps, createSignal, Show } from 'solid-js';
import { Camera } from 'lucide-solid';

export function FileCaptureInput(rawProps: { label?: string; capture?: 'environment' | 'user'; onCapture: (file: File, previewUrl: string) => void }) {
  const props = mergeProps({ label: 'Ambil Foto via Kamera HP', capture: 'environment' as const }, rawProps);
  const [preview, setPreview] = createSignal<string | null>(null);
  let inputRef!: HTMLInputElement;

  const handleFile = (e: Event & { currentTarget: HTMLInputElement }) => {
    const file = e.currentTarget.files?.[0];
    if (!file) return;
    const url = URL.createObjectURL(file);
    setPreview(url);
    props.onCapture(file, url);
  };

  return (
    <div class="space-y-2">
      <input ref={inputRef} type="file" accept="image/*" capture={props.capture} class="hidden" onChange={handleFile} />
      <button type="button" onClick={() => inputRef.click()} class="w-full min-h-[48px] px-4 rounded-xl border-2 border-dashed border-matcha-200 bg-matcha-50/60 text-matcha-800 font-semibold text-sm flex items-center justify-center gap-2">
        <Camera class="w-4 h-4" />
        <span>{props.label}</span>
      </button>
      <Show when={preview()}>
        <img src={preview()!} alt="Preview bukti" class="w-24 h-24 object-cover rounded-xl border border-matcha-200" />
      </Show>
    </div>
  );
}
```

## 7. Consumption Walkthrough
```tsx
<FileCaptureInput onCapture={(file) => setDefectPhoto(file)} />
```

## 8. Test Scenarios — UX, Tata Letak & Accessibility

| Scenario ID | Tipe | Kategori | Viewport & Precondition | Langkah / Trigger (When) | Hasil yang Diharapkan (Then) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `TS-FIL-POS-01` | Positive | UX | `360x800` | Klik `"Ambil Foto via Kamera HP"` dan pilih gambar | Preview thumbnail `w-24 h-24` muncul dan `onCapture` terpanggil. |
| `TS-FIL-NEG-01` | Negative | UX | User membatalkan dialog file | Tutup file picker tanpa memilih file | Tidak crash; state preview sebelumnya tidak rusak. |
