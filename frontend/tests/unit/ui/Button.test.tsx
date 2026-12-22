import { describe, it, expect } from 'vitest';
import { render, screen } from '@solidjs/testing-library';
import { Button } from '@/shared/components/ui/Button';

describe('Button iconOnlyOnMobile', () => {
  it('menyembunyikan label di mobile dan tetap punya aria-label', () => {
    render(() => (
      <Button iconOnlyOnMobile aria-label="Hapus pelanggan Budi" leftIcon={<span>icon</span>}>
        Delete
      </Button>
    ));

    const btn = screen.getByRole('button', { name: 'Hapus pelanggan Budi' });
    expect(btn).toHaveAttribute('aria-label', 'Hapus pelanggan Budi');
    const label = screen.getByText('Delete');
    expect(label.className).toContain('max-md:hidden');
    expect(btn.className).toContain('max-md:!w-12');
  });

  it('tanpa iconOnlyOnMobile label tetap tampil normal', () => {
    render(() => <Button>Simpan</Button>);
    const label = screen.getByText('Simpan');
    expect(label.className).not.toContain('max-md:hidden');
  });
});
