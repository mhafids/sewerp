import { createEffect, createSignal, Show } from 'solid-js';
import { Download, ExternalLink, FileText, RotateCcw, ZoomIn, ZoomOut } from 'lucide-solid';
import { createAssetAccessLink } from '@/shared/APIs/price-lists/price-lists.api';
import { AdaptiveSheetModal } from './modal';
import { Button } from './Button';

export interface MockupPreviewTarget {
  asset_id?: string;
  file_name: string;
  mime_type: 'image/webp' | 'application/pdf';
  url: string;
}

export interface MockupPreviewModalProps {
  mockup: MockupPreviewTarget | null;
  onClose: () => void;
}

export function MockupPreviewModal(props: MockupPreviewModalProps) {
  const [zoom, setZoom] = createSignal(100);

  createEffect(() => {
    if (props.mockup) {
      setZoom(100);
    }
  });

  const handleZoomIn = () => setZoom((z) => Math.min(400, z + 25));
  const handleZoomOut = () => setZoom((z) => Math.max(50, z - 25));
  const handleResetZoom = () => setZoom(100);

  const handleDownload = async (item: MockupPreviewTarget) => {
    let dlUrl = item.url;
    if (item.asset_id) {
      try {
        const link = await createAssetAccessLink(item.asset_id, 'download');
        dlUrl = link.url;
      } catch {
        // fallback to existing URL
      }
    }
    const a = document.createElement('a');
    a.href = dlUrl;
    a.download = item.file_name;
    a.rel = 'noopener noreferrer';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
  };

  return (
    <AdaptiveSheetModal
      isOpen={Boolean(props.mockup)}
      onClose={props.onClose}
      title={props.mockup ? `Pratinjau Desain — ${props.mockup.file_name}` : 'Pratinjau Desain'}
      size="xl"
    >
      <Show when={props.mockup}>
        {(item) => (
          <div class="space-y-3">
            <Show
              when={item().mime_type === 'application/pdf'}
              fallback={
                <div class="space-y-3">
                  <div class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-matcha-100">
                    <div class="flex items-center gap-1.5">
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        aria-label="Perkecil gambar"
                        leftIcon={<ZoomOut class="w-3.5 h-3.5" />}
                        onClick={handleZoomOut}
                        disabled={zoom() <= 50}
                      >
                        Zoom Out
                      </Button>
                      <span class="px-2 text-xs font-mono font-semibold tabular-nums text-[#131B14]">
                        {zoom()}%
                      </span>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        aria-label="Perbesar gambar"
                        leftIcon={<ZoomIn class="w-3.5 h-3.5" />}
                        onClick={handleZoomIn}
                        disabled={zoom() >= 400}
                      >
                        Zoom In
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        aria-label="Reset zoom"
                        leftIcon={<RotateCcw class="w-3.5 h-3.5" />}
                        onClick={handleResetZoom}
                      >
                        Reset
                      </Button>
                    </div>
                    <div class="flex items-center gap-2">
                      <span class="text-xs text-[#5F6F62]">Format: WEBP • Gunakan scroll untuk menggeser</span>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        leftIcon={<Download class="w-3.5 h-3.5" />}
                        onClick={() => void handleDownload(item())}
                      >
                        Download
                      </Button>
                    </div>
                  </div>

                  <div
                    class="w-full h-[65vh] overflow-auto rounded-xl border border-matcha-200 bg-slate-900/5 flex items-center justify-center p-4"
                    onWheel={(e) => {
                      if (e.ctrlKey || e.metaKey) {
                        e.preventDefault();
                        if (e.deltaY < 0) handleZoomIn();
                        else handleZoomOut();
                      }
                    }}
                  >
                    <img
                      src={item().url}
                      alt={item().file_name}
                      style={{
                        transform: `scale(${zoom() / 100})`,
                        'transform-origin': 'center center',
                      }}
                      class="max-w-full max-h-full object-contain transition-transform duration-150 select-none"
                    />
                  </div>
                </div>
              }
            >
              <div class="space-y-3">
                <div class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-matcha-100">
                  <div class="flex items-center gap-2 text-xs text-[#435246]">
                    <FileText class="w-4 h-4 text-sakura-600" />
                    <span>Dokumen PDF — Gulir ke bawah untuk membaca halaman</span>
                  </div>
                  <div class="flex items-center gap-2">
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      leftIcon={<Download class="w-3.5 h-3.5" />}
                      onClick={() => void handleDownload(item())}
                    >
                      Download
                    </Button>
                    <a
                      href={item().url}
                      target="_blank"
                      rel="noopener noreferrer"
                      class="inline-flex items-center gap-1.5 px-3 h-8 rounded-lg border border-matcha-200 bg-white text-xs font-semibold text-matcha-700 hover:bg-matcha-50"
                    >
                      <ExternalLink class="w-3.5 h-3.5" />
                      Buka di Tab Baru
                    </a>
                  </div>
                </div>

                <div class="w-full h-[70vh] overflow-y-auto rounded-xl border border-matcha-200 bg-white">
                  <iframe
                    src={item().url}
                    title={item().file_name}
                    class="w-full h-full min-h-[65vh] border-0"
                  />
                </div>
              </div>
            </Show>
          </div>
        )}
      </Show>
    </AdaptiveSheetModal>
  );
}
