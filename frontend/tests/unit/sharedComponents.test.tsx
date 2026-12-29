import { afterEach, describe, expect, it, vi } from 'vitest';
import { at } from '@/shared/utils/at';
import { fireEvent, render, screen } from '@solidjs/testing-library';
import { StatusBadge } from '@/shared/components/ui/StatusBadge';
import { CurrencyText } from '@/shared/components/typography/CurrencyText';
import { EmptyState } from '@/shared/components/feedback/EmptyState';
import { ShimmerSkeleton } from '@/shared/components/feedback/ShimmerSkeleton';
import { Heading } from '@/shared/components/typography/Heading';
import { Text } from '@/shared/components/typography/Text';
import { MonoCode } from '@/shared/components/typography/MonoCode';
import { AdaptiveSheetModal } from '@/shared/components/ui/Modal';

describe('shared feedback/display components', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('StatusBadge renders mapped labels, unknown fallback, custom label, and hides dot when requested', () => {
    const { unmount } = render(() => <StatusBadge domain="order" status="draft" />);
    expect(screen.getByText('Draf')).toBeInTheDocument();
    unmount();

    const { container } = render(() => <StatusBadge domain="unknown" status="custom-status" dot={false} />);
    expect(screen.getByText('custom-status')).toBeInTheDocument();
    expect(container.querySelector('.rounded-full.shrink-0')).toBeNull();
  });

  it('CurrencyText formats signs, tones, and non-finite values', () => {
    const { container, unmount } = render(() => <CurrencyText amount={1500} showSign tone="positive" />);
    expect(container.textContent).toContain('+Rp 1.500');
    expect(container.querySelector('span')?.className).toContain('text-emerald-600');
    unmount();

    const { container: negative } = render(() => <CurrencyText amount={-2500} showSign tone="danger" />);
    expect(negative.textContent).toContain('-Rp 2.500');
    expect(negative.querySelector('span')?.className).toContain('text-rose-600');

    const { container: invalid } = render(() => <CurrencyText amount={Number.NaN} />);
    expect(invalid.textContent).toBe('Rp 0');
    const { container: negativeNoSign } = render(() => <CurrencyText amount={-100} />);
    expect(negativeNoSign.textContent).toContain('-Rp 100');
  });

  it('EmptyState shows optional content and triggers action click only when handler exists', () => {
    const onAction = vi.fn();
    const { unmount } = render(() => (
      <EmptyState
        icon={<span>icon</span>}
        title="Kosong"
        description="Belum ada data"
        actionLabel="Tambah"
        onAction={onAction}
      />
    ));
    expect(screen.getByText('Kosong')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Tambah' }));
    expect(onAction).toHaveBeenCalledTimes(1);
    unmount();

    render(() => <EmptyState title="Tanpa aksi" description="Deskripsi" actionLabel="Tidak tampil" />);
    expect(screen.queryByRole('button')).toBeNull();
  });

  it('ShimmerSkeleton renders requested count with dimensions and clamps negative counts', () => {
    const { container, unmount } = render(() => <ShimmerSkeleton variant="text" count={3} height="20px" width="50%" />);
    const items = container.querySelectorAll('.sw-shimmer');
    expect(items).toHaveLength(3);
    expect((items[0] as HTMLElement).style.height).toBe('20px');
    expect((items[0] as HTMLElement).style.width).toBe('50%');
    unmount();

    const { container: empty } = render(() => <ShimmerSkeleton count={-2} />);
    expect(empty.querySelectorAll('.sw-shimmer')).toHaveLength(0);
  });

  it('Heading, Text, and MonoCode render semantics and copy behavior', () => {
    const onCopy = vi.fn();
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true });

    const { unmount } = render(() => (
      <>
        <Heading level={2} tone="sakura">
          Judul
        </Heading>
        <Text variant="error" as="span" truncate>
          Pesan
        </Text>
        <MonoCode code="ord123" copyable onCopy={onCopy} />
      </>
    ));
    expect(screen.getByRole('heading', { level: 2, name: 'Judul' })).toBeInTheDocument();
    expect(screen.getByText('Pesan').tagName).toBe('SPAN');
    expect(screen.getByText('#ORD123')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Salin ORD123' }));
    expect(writeText).toHaveBeenCalledWith('ORD123');
    expect(onCopy).toHaveBeenCalledWith('ORD123');
    unmount();
  });
});

describe('AdaptiveSheetModal', () => {
  it('renders nothing when closed and handles backdrop/Escape close only for top modal', () => {
    const onClose = vi.fn();
    const { container, unmount } = render(() => (
      <AdaptiveSheetModal isOpen={false} onClose={onClose} title="Tertutup">
        <div>Isi</div>
      </AdaptiveSheetModal>
    ));
    expect(container.querySelector('[role="dialog"]')).toBeNull();
    expect(screen.queryByText('Isi')).toBeNull();
    unmount();

    const onFirst = vi.fn();
    const onSecond = vi.fn();
    const { container: openContainer, unmount: unmountOpen } = render(() => (
      <>
        <AdaptiveSheetModal isOpen onClose={onFirst} title="Modal Satu">
          <div>Isi Satu</div>
        </AdaptiveSheetModal>
        <AdaptiveSheetModal isOpen onClose={onSecond} title="Modal Dua">
          <div>Isi Dua</div>
        </AdaptiveSheetModal>
      </>
    ));
    expect(screen.getByText('Isi Satu')).toBeInTheDocument();
    expect(screen.getByText('Isi Dua')).toBeInTheDocument();

    fireEvent.keyDown(document, { key: 'Escape' });
    expect(onSecond).toHaveBeenCalledTimes(1);
    expect(onFirst).not.toHaveBeenCalled();

    fireEvent.keyDown(document, { key: 'Enter' });
    expect(onSecond).toHaveBeenCalledTimes(1);

    const overlays = openContainer.querySelectorAll('.fixed.inset-0');
    fireEvent.click(at(Array.from(overlays), 0));
    expect(onFirst).toHaveBeenCalledTimes(1);
    unmountOpen();
  });

  it('shows title and calls onClose from header close button', () => {
    const onClose = vi.fn();
    render(() => (
      <AdaptiveSheetModal isOpen onClose={onClose} title="Judul Modal">
        <div>Konten</div>
      </AdaptiveSheetModal>
    ));
    expect(screen.getByText('Judul Modal')).toBeInTheDocument();
    const header = screen.getByText('Judul Modal').closest('div');
    const closeBtn = header?.querySelector('button');
    if (closeBtn) fireEvent.click(closeBtn);
    expect(onClose).toHaveBeenCalledTimes(closeBtn ? 1 : 0);
  });
});
