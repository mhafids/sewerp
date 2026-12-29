import { createSignal, onCleanup, Show, untrack } from 'solid-js';
import { AdaptiveSheetModal } from '@/shared/components/ui/Modal';
import { Button } from '@/shared/components/ui/Button';

export interface CameraBarcodeScannerRef {
  startCamera: () => Promise<void>;
  stopCamera: () => void;
}

export interface CameraBarcodeScannerModalProps {
  isOpen: boolean;
  title?: string;
  onClose: () => void;
  onScan: (code: string) => void;
  ref?: (r: CameraBarcodeScannerRef) => void;
}

export function CameraBarcodeScannerModal(props: CameraBarcodeScannerModalProps) {
  const [manualCode, setManualCode] = createSignal('');
  const [error, setError] = createSignal<string | null>(null);
  const [cameraStatus, setCameraStatus] = createSignal<string>('Preview Kamera Belakang');
  let stream: MediaStream | null = null;
  let videoRef: HTMLVideoElement | undefined;

  const stopCamera = () => {
    stream?.getTracks().forEach((t) => t.stop());
    stream = null;
  };

  const startCamera = async () => {
    try {
      if (!navigator.mediaDevices?.getUserMedia) {
        setCameraStatus('Kamera tidak tersedia — gunakan input manual');
        return;
      }
      stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' } });
      if (videoRef) {
        videoRef.srcObject = stream;
      }
      setCameraStatus('Kamera Aktif');
    } catch {
      setCameraStatus('Izin kamera ditolak — gunakan input manual');
    }
  };

  untrack(() => props.ref?.({ startCamera, stopCamera }));
  onCleanup(stopCamera);

  const submitCode = () => {
    const clean = manualCode().trim().toUpperCase();
    if (!/^[0-9A-Z]{10}$/.test(clean)) {
      setError('Kode Perintah Kerja harus 10 karakter (0-9, A-Z)');
      return;
    }
    setError(null);
    stopCamera();
    props.onScan(clean);
  };

  return (
    <AdaptiveSheetModal
      isOpen={props.isOpen}
      onClose={() => {
        stopCamera();
        props.onClose();
      }}
      title={props.title ?? 'Scan Barcode Perintah Kerja'}
    >
      <div class="space-y-4">
        <div class="relative aspect-video rounded-xl bg-slate-900 flex items-center justify-center text-white text-xs overflow-hidden">
          <video ref={videoRef} autoplay playsinline muted class="w-full h-full object-cover" />
          <span class="absolute inset-0 flex items-center justify-center pointer-events-none">{cameraStatus()}</span>
        </div>
        <input
          type="text"
          value={manualCode()}
          onInput={(e) => setManualCode(e.currentTarget.value.toUpperCase())}
          onKeyDown={(e) => e.key === 'Enter' && submitCode()}
          placeholder="Contoh: 1ZTI8TUUYR"
          class="w-full h-12 px-4 rounded-xl border border-matcha-200 font-mono text-base uppercase tracking-wider focus:outline-none focus:ring-2 focus:ring-matcha-500"
        />
        <Show when={error()}>
          <p class="text-xs font-medium text-rose-600">{error()}</p>
        </Show>
        <Button variant="primary" size="floor" fullWidth onClick={submitCode}>
          Cari Perintah Kerja
        </Button>
      </div>
    </AdaptiveSheetModal>
  );
}
