import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { processMockupFile, processReceiptImageFile, revokeMockupUrl } from '@/shared/utils/imageToWebp';

function fakeSize(file: File, size: number): File {
  Object.defineProperty(file, 'size', { value: size, configurable: true });
  return file;
}

describe('image mockup processing', () => {
  beforeEach(() => {
    vi.stubGlobal('URL', {
      ...URL,
      createObjectURL: vi.fn(() => 'blob:mock-url'),
      revokeObjectURL: vi.fn(),
    });
    vi.stubGlobal('createImageBitmap', vi.fn().mockRejectedValue(new Error('decode unavailable in jsdom')));
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('preserves PDF mockups, object URL, and size; revokes only blob URLs', async () => {
    const pdf = new File(['%PDF-1.4'], 'desain.pdf', { type: 'application/pdf' });
    const result = await processMockupFile(pdf);
    expect(result.mime_type).toBe('application/pdf');
    expect(result.file_name).toBe('desain.pdf');
    expect(result.file).toBe(pdf);
    expect(result.url).toBe('blob:mock-url');

    revokeMockupUrl('blob:mock-url');
    revokeMockupUrl('https://example.test/file.png');
    revokeMockupUrl(null);
    revokeMockupUrl(undefined);
    expect(URL.revokeObjectURL).toHaveBeenCalledTimes(1);
    expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:mock-url');
  });

  it('converts image mockups to webp filename/type even if canvas conversion fails', async () => {
    const png = new File(['fake-image'], 'kaos.png', { type: 'image/png' });
    const result = await processMockupFile(png);
    expect(result.mime_type).toBe('image/webp');
    expect(result.file_name).toBe('kaos.webp');
    expect(result.file.type).toBe('image/webp');
    expect(result.url).toBe('blob:mock-url');
  });

  it('rejects invalid mockup file types and oversized files', async () => {
    await expect(
      processMockupFile(new File(['x'], 'script.exe', { type: 'application/octet-stream' }))
    ).rejects.toThrow('Format mockup harus berupa gambar');

    await expect(
      processMockupFile(fakeSize(new File(['x'], 'big.png', { type: 'image/png' }), 10 * 1024 * 1024 + 1))
    ).rejects.toThrow('Ukuran file mockup maksimal 10 MB.');
  });

  it('accepts receipt images as webp but rejects PDFs, non-images, and oversized files', async () => {
    const receipt = await processReceiptImageFile(new File(['img'], 'resi.jpg', { type: 'image/jpeg' }));
    expect(receipt.mime_type).toBe('image/webp');
    expect(receipt.file_name).toBe('resi.webp');

    await expect(processReceiptImageFile(new File(['%PDF'], 'resi.pdf', { type: 'application/pdf' }))).rejects.toThrow(
      'Bukti resi harus berupa file gambar'
    );
    await expect(processReceiptImageFile(new File(['txt'], 'resi.txt', { type: 'text/plain' }))).rejects.toThrow(
      'Bukti resi harus berupa file gambar'
    );
    await expect(
      processReceiptImageFile(fakeSize(new File(['x'], 'big.jpg', { type: 'image/jpeg' }), 11 * 1024 * 1024))
    ).rejects.toThrow('Ukuran foto bukti resi maksimal 10 MB.');
  });
});
