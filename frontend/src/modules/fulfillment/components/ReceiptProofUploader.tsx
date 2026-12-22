import { createSignal, For, onCleanup, Show } from 'solid-js';
import { Camera, Eye, Image as ImageIcon, Loader2, Upload, X } from 'lucide-solid';
import {
  createUploadShipmentReceiptMutation,
  type ShipmentReceiptPhoto,
} from '@/shared/APIs';
import { toast } from '@/shared/components';
import { processReceiptImageFile, revokeMockupUrl } from '@/shared/utils/imageToWebp';

export interface ReceiptProofUploaderProps {
  photos: ShipmentReceiptPhoto[];
  onChange: (next: ShipmentReceiptPhoto[]) => void;
  maxPhotos?: number;
  required?: boolean;
  label?: string;
  onPreview?: (photo: ShipmentReceiptPhoto) => void;
}

export function ReceiptProofUploader(props: ReceiptProofUploaderProps) {
  const maxPhotos = () => props.maxPhotos ?? 5;
  const uploadMutation = createUploadShipmentReceiptMutation();
  const [uploading, setUploading] = createSignal(false);
  const createdBlobUrls = new Set<string>();

  onCleanup(() => {
    for (const url of createdBlobUrls) {
      revokeMockupUrl(url);
    }
    createdBlobUrls.clear();
  });

  const handleFiles = async (fileList: FileList | null) => {
    if (!fileList || fileList.length === 0) return;

    const remainingSlots = maxPhotos() - props.photos.length;
    if (remainingSlots <= 0) {
      toast.error(`Maksimal ${maxPhotos()} foto bukti resi per pengiriman.`);
      return;
    }

    const incoming = Array.from(fileList);
    if (incoming.length > remainingSlots) {
      toast.error(
        `Sisa slot hanya ${remainingSlots} foto (maksimal ${maxPhotos()} foto). Hanya ${remainingSlots} foto pertama yang diproses.`
      );
    }

    const toProcess = incoming.slice(0, remainingSlots);
    setUploading(true);
    const added: ShipmentReceiptPhoto[] = [];

    try {
      for (const file of toProcess) {
        try {
          const processed = await processReceiptImageFile(file);
          const uploaded = await uploadMutation.mutateAsync(processed.file);
          if (processed.url.startsWith('blob:')) {
            revokeMockupUrl(processed.url);
          }
          if (uploaded.url.startsWith('blob:')) {
            createdBlobUrls.add(uploaded.url);
          }
          added.push(uploaded);
        } catch (err) {
          toast.error(err instanceof Error ? err.message : `Gagal memproses ${file.name}.`);
        }
      }

      if (added.length > 0) {
        props.onChange([...props.photos, ...added]);
        toast.success(`${added.length} foto bukti resi berhasil diunggah.`);
      }
    } finally {
      setUploading(false);
    }
  };

  const handleRemove = (index: number) => {
    const target = props.photos[index];
    if (target?.url && createdBlobUrls.has(target.url)) {
      revokeMockupUrl(target.url);
      createdBlobUrls.delete(target.url);
    }
    props.onChange(props.photos.filter((_, i) => i !== index));
  };

  return (
    <div class="space-y-2.5">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <span class="text-xs font-medium text-slate-700">
          {props.label ?? `Foto Bukti Resi${props.required ? ' *' : ''} (Maks. ${maxPhotos()} foto)`}
        </span>
        <span class="text-[11px] font-mono text-slate-500">
          {props.photos.length} / {maxPhotos()} foto
        </span>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <label
          class={`inline-flex items-center gap-1.5 px-3 h-9 rounded-lg border text-xs font-semibold transition ${
            props.photos.length >= maxPhotos() || uploading()
              ? 'border-slate-200 bg-slate-100 text-slate-400 cursor-not-allowed'
              : 'border-matcha-200 bg-white text-matcha-800 hover:bg-matcha-50 cursor-pointer'
          }`}
        >
          <Show
            when={!uploading()}
            fallback={<Loader2 class="w-3.5 h-3.5 animate-spin" />}
          >
            <Upload class="w-3.5 h-3.5" />
          </Show>
          <span>{uploading() ? 'Mengunggah...' : 'Pilih Foto (Galeri)'}</span>
          <input
            type="file"
            accept="image/*"
            multiple
            disabled={props.photos.length >= maxPhotos() || uploading()}
            class="hidden"
            onChange={(e) => {
              const files = e.currentTarget.files;
              void handleFiles(files);
              e.currentTarget.value = '';
            }}
          />
        </label>

        <label
          class={`inline-flex items-center gap-1.5 px-3 h-9 rounded-lg border text-xs font-semibold transition sm:hidden ${
            props.photos.length >= maxPhotos() || uploading()
              ? 'border-slate-200 bg-slate-100 text-slate-400 cursor-not-allowed'
              : 'border-matcha-200 bg-matcha-50/60 text-matcha-800 hover:bg-matcha-100 cursor-pointer'
          }`}
        >
          <Camera class="w-3.5 h-3.5" />
          <span>Kamera</span>
          <input
            type="file"
            accept="image/*"
            capture="environment"
            disabled={props.photos.length >= maxPhotos() || uploading()}
            class="hidden"
            onChange={(e) => {
              const files = e.currentTarget.files;
              void handleFiles(files);
              e.currentTarget.value = '';
            }}
          />
        </label>
      </div>

      <Show
        when={props.photos.length > 0}
        fallback={
          <div class="rounded-xl border border-dashed border-slate-200 bg-slate-50/70 px-3 py-3 text-xs text-slate-500 flex items-center gap-2">
            <ImageIcon class="w-4 h-4 text-slate-400 shrink-0" />
            <span>
              {props.required
                ? 'Belum ada foto bukti resi. Unggah minimal 1 foto resi pengiriman (format gambar, otomatis dikonversi ke WEBP).'
                : 'Belum ada foto bukti resi (opsional, maksimal 5 foto).'}
            </span>
          </div>
        }
      >
        <div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
          <For each={props.photos}>
            {(photo, idx) => (
              <div class="group relative rounded-xl border border-slate-200 bg-white overflow-hidden">
                <button
                  type="button"
                  onClick={() => props.onPreview?.(photo)}
                  class="block w-full aspect-square bg-slate-100 overflow-hidden focus:outline-none"
                  title={`Lihat ${photo.file_name}`}
                >
                  <img
                    src={photo.url}
                    alt={photo.file_name}
                    class="w-full h-full object-cover group-hover:scale-105 transition-transform"
                  />
                </button>
                <div class="px-1.5 py-1 flex items-center justify-between gap-1 bg-white border-t border-slate-100">
                  <span class="text-[10px] text-slate-600 truncate" title={photo.file_name}>
                    {photo.file_name}
                  </span>
                  <button
                    type="button"
                    onClick={() => props.onPreview?.(photo)}
                    class="p-0.5 text-slate-500 hover:text-matcha-700"
                    aria-label={`Preview ${photo.file_name}`}
                  >
                    <Eye class="w-3 h-3" />
                  </button>
                </div>
                <button
                  type="button"
                  onClick={() => handleRemove(idx())}
                  aria-label={`Hapus foto ${photo.file_name}`}
                  class="absolute top-1.5 right-1.5 w-6 h-6 rounded-full bg-rose-600/90 hover:bg-rose-700 text-white flex items-center justify-center shadow"
                >
                  <X class="w-3.5 h-3.5" />
                </button>
              </div>
            )}
          </For>
        </div>
      </Show>
    </div>
  );
}
