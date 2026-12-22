import { mergeProps, createSignal, Show } from 'solid-js';
import { Camera, X } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface FileCaptureInputProps {
  label?: string;
  accept?: string;
  capture?: 'environment' | 'user';
  maxSizeKb?: number;
  onCapture: (file: File, previewUrl: string) => void;
  onRemove?: () => void;
  class?: string;
}

async function resizeImageIfNeeded(file: File, maxDim = 1200, maxSizeKb = 1024): Promise<File> {
  if (!file.type.startsWith('image/') || file.size <= maxSizeKb * 1024) {
    return file;
  }
  try {
    const bitmap = await createImageBitmap(file);
    const scale = Math.min(1, maxDim / Math.max(bitmap.width, bitmap.height));
    const canvas = document.createElement('canvas');
    canvas.width = Math.round(bitmap.width * scale);
    canvas.height = Math.round(bitmap.height * scale);
    const ctx = canvas.getContext('2d');
    if (!ctx) return file;
    ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.85));
    if (!blob) return file;
    return new File([blob], file.name.replace(/\.[^.]+$/, '.jpg'), { type: 'image/jpeg' });
  } catch {
    return file;
  }
}

export function FileCaptureInput(rawProps: FileCaptureInputProps) {
  const props = mergeProps(
    { label: 'Ambil Foto via Kamera HP', accept: 'image/*', capture: 'environment' as const, maxSizeKb: 1024 },
    rawProps
  );
  const [preview, setPreview] = createSignal<string | null>(null);
  let inputRef!: HTMLInputElement;

  const handleFile = async (e: Event & { currentTarget: HTMLInputElement }) => {
    const file = e.currentTarget.files?.[0];
    if (!file) return;
    const processed = await resizeImageIfNeeded(file, 1200, props.maxSizeKb);
    const url = URL.createObjectURL(processed);
    setPreview(url);
    props.onCapture(processed, url);
  };

  const handleRemove = () => {
    setPreview(null);
    if (inputRef) inputRef.value = '';
    props.onRemove?.();
  };

  return (
    <div class={cn('space-y-2 min-w-0', props.class)}>
      <input
        ref={inputRef}
        type="file"
        accept={props.accept}
        capture={props.capture}
        class="hidden"
        onChange={handleFile}
      />
      <button
        type="button"
        onClick={() => inputRef.click()}
        class="w-full min-h-[48px] px-4 rounded-xl border-2 border-dashed border-matcha-200 bg-matcha-50/60 text-matcha-800 font-semibold text-sm flex items-center justify-center gap-2 hover:bg-matcha-100/60 transition-colors"
      >
        <Camera class="w-4 h-4 shrink-0" />
        <span class="truncate">{props.label}</span>
      </button>
      <Show when={preview()}>
        <div class="relative inline-block">
          <img
            src={preview()!}
            alt="Preview bukti"
            class="w-24 h-24 object-cover rounded-xl border border-matcha-200"
          />
          <button
            type="button"
            aria-label="Hapus foto"
            onClick={handleRemove}
            class="absolute -top-2 -right-2 w-6 h-6 rounded-full bg-rose-600 text-white flex items-center justify-center shadow"
          >
            <X class="w-3.5 h-3.5" />
          </button>
        </div>
      </Show>
    </div>
  );
}
