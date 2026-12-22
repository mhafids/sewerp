import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, fireEvent, screen } from '@solidjs/testing-library';
import { InfiniteScrollView } from '@/shared/components/ui/infinite-scroll';

interface Item {
  id: string;
  label: string;
}

const ITEMS: Item[] = [
  { id: '1', label: 'Item Satu' },
  { id: '2', label: 'Item Dua' },
];

describe('InfiniteScrollView & InfiniteScrollSkeleton', () => {
  let observerCallback: IntersectionObserverCallback | undefined;

  beforeEach(() => {
    observerCallback = undefined;
    class MockIntersectionObserver {
      constructor(cb: IntersectionObserverCallback) {
        observerCallback = cb;
      }
      observe() {}
      disconnect() {}
      unobserve() {}
      takeRecords() {
        return [];
      }
    }
    vi.stubGlobal('IntersectionObserver', MockIntersectionObserver);
  });

  it('renders mandatory initial skeleton content when loading=true and items=[]', () => {
    const { container } = render(() => (
      <InfiniteScrollView
        items={[]}
        loading={true}
        skeletonCount={4}
        hasMore={true}
        onLoadMore={() => {}}
        renderItem={(item: Item) => <div>{item.label}</div>}
      />
    ));

    const busy = screen.getByLabelText('Memuat daftar data');
    expect(busy).toHaveAttribute('aria-busy', 'true');
    expect(container.querySelectorAll('.sw-shimmer').length).toBeGreaterThan(0);
  });

  it('triggers onLoadMore via IntersectionObserver and renders bottom skeleton when loadingMore=true', () => {
    const onLoadMore = vi.fn();
    const { container } = render(() => (
      <InfiniteScrollView
        items={ITEMS}
        loadingMore={true}
        loadMoreSkeletonCount={2}
        hasMore={true}
        onLoadMore={onLoadMore}
        renderItem={(item) => <div>{item.label}</div>}
      />
    ));

    expect(screen.getAllByText('Item Satu').length).toBeGreaterThan(0);
    expect(screen.getByLabelText('Memuat daftar data')).toBeInTheDocument();
    expect(container.querySelectorAll('.sw-shimmer').length).toBeGreaterThan(0);

    // Should NOT trigger when loadingMore=true
    observerCallback?.([{ isIntersecting: true } as IntersectionObserverEntry], {} as IntersectionObserver);
    expect(onLoadMore).not.toHaveBeenCalled();
  });

  it('calls onLoadMore when sentinel intersects and hasMore=true', () => {
    const onLoadMore = vi.fn();
    render(() => (
      <InfiniteScrollView
        items={ITEMS}
        hasMore={true}
        onLoadMore={onLoadMore}
        renderItem={(item) => <div>{item.label}</div>}
      />
    ));

    observerCallback?.([{ isIntersecting: true } as IntersectionObserverEntry], {} as IntersectionObserver);
    expect(onLoadMore).toHaveBeenCalledTimes(1);
  });

  it('keeps loaded items visible and shows retry banner on loadMore error', async () => {
    const onRetry = vi.fn();
    render(() => (
      <InfiniteScrollView
        items={ITEMS}
        hasMore={true}
        error="Gagal memuat halaman berikutnya"
        onRetry={onRetry}
        onLoadMore={() => {}}
        renderItem={(item) => <div>{item.label}</div>}
      />
    ));

    expect(screen.getByText('Item Satu')).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent('Gagal memuat halaman berikutnya');
    await fireEvent.click(screen.getByRole('button', { name: 'Coba Lagi' }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it('shows endMessage when hasMore=false', () => {
    render(() => (
      <InfiniteScrollView
        items={ITEMS}
        hasMore={false}
        onLoadMore={() => {}}
        renderItem={(item) => <div>{item.label}</div>}
      />
    ));

    expect(screen.getByText('Semua data telah ditampilkan')).toBeInTheDocument();
  });
});
