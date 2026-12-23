export interface ProcessedMockup {
  file_name: string;
  mime_type: 'image/webp' | 'application/pdf';
  url: string;
  size_bytes: number;
  file: File;
}

const MAX_MOCKUP_BYTES = 10 * 1024 * 1024; // 10 MB

export function revokeMockupUrl(url?: string | null): void {
  if (url && url.startsWith('blob:')) {
    try {
      URL.revokeObjectURL(url);
    } catch {
      // Ignore in non-browser/jsdom environments
    }
  }
}

async function convertImageToWebp(file: File): Promise<File> {
  const webpName = file.name.replace(/\.[^.]+$/, '') + '.webp';

  if (typeof document === 'undefined') {
    return new File([file], webpName, { type: 'image/webp' });
  }

  try {
    let width = 0;
    let height = 0;
    let source: CanvasImageSource | null = null;

    if (typeof createImageBitmap === 'function') {
      const bitmap = await createImageBitmap(file);
      width = bitmap.width;
      height = bitmap.height;
      source = bitmap;
    } else if (typeof Image !== 'undefined') {
      const dataUrl = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => resolve(String(reader.result ?? ''));
        reader.onerror = () => reject(new Error('Gagal membaca gambar'));
        reader.readAsDataURL(file);
      });
      const img = await new Promise<HTMLImageElement>((resolve, reject) => {
        const el = new Image();
        el.onload = () => resolve(el);
        el.onerror = () => reject(new Error('Gagal memuat gambar'));
        el.src = dataUrl;
      });
      width = img.naturalWidth || img.width || 800;
      height = img.naturalHeight || img.height || 600;
      source = img;
    }

    if (!source || width <= 0 || height <= 0) {
      return new File([file], webpName, { type: 'image/webp' });
    }

    const maxDim = 1600;
    const scale = Math.min(1, maxDim / Math.max(width, height));
    const canvas = document.createElement('canvas');
    canvas.width = Math.max(1, Math.round(width * scale));
    canvas.height = Math.max(1, Math.round(height * scale));
    const ctx = canvas.getContext('2d');
    if (!ctx) {
      return new File([file], webpName, { type: 'image/webp' });
    }

    ctx.drawImage(source, 0, 0, canvas.width, canvas.height);
    const blob = await new Promise<Blob | null>((resolve) =>
      canvas.toBlob(resolve, 'image/webp', 0.85)
    );

    if (!blob) {
      return new File([file], webpName, { type: 'image/webp' });
    }

    return new File([blob], webpName, { type: 'image/webp' });
  } catch {
    return new File([file], webpName, { type: 'image/webp' });
  }
}

/**
 * Validates and processes a mockup file:
 * - Images are converted in-browser to `image/webp`
 * - PDFs are preserved as `application/pdf`
 */
export async function processMockupFile(file: File): Promise<ProcessedMockup> {
  if (file.size > MAX_MOCKUP_BYTES) {
    throw new Error('Ukuran file mockup maksimal 10 MB.');
  }

  const isPdf = file.type === 'application/pdf' || file.name.toLowerCase().endsWith('.pdf');
  const isImage = file.type.startsWith('image/');

  if (!isPdf && !isImage) {
    throw new Error('Format mockup harus berupa gambar (PNG/JPG/WEBP) atau PDF.');
  }

  if (isPdf) {
    const url = URL.createObjectURL(file);
    return {
      file_name: file.name,
      mime_type: 'application/pdf',
      url,
      size_bytes: file.size,
      file,
    };
  }

  const webpFile = await convertImageToWebp(file);
  const url = URL.createObjectURL(webpFile);
  return {
    file_name: webpFile.name,
    mime_type: 'image/webp',
    url,
    size_bytes: webpFile.size,
    file: webpFile,
  };
}

export interface ProcessedReceiptImage {
  file_name: string;
  mime_type: 'image/webp';
  url: string;
  size_bytes: number;
  file: File;
}

/**
 * Validates and converts a receipt proof image to `image/webp`.
 * Only image files are accepted (no PDF).
 */
export async function processReceiptImageFile(file: File): Promise<ProcessedReceiptImage> {
  if (file.size > MAX_MOCKUP_BYTES) {
    throw new Error('Ukuran foto bukti resi maksimal 10 MB.');
  }
  if (!file.type.startsWith('image/')) {
    throw new Error('Bukti resi harus berupa file gambar (JPG, PNG, WEBP).');
  }
  const webpFile = await convertImageToWebp(file);
  const url = URL.createObjectURL(webpFile);
  return {
    file_name: webpFile.name,
    mime_type: 'image/webp',
    url,
    size_bytes: webpFile.size,
    file: webpFile,
  };
}
