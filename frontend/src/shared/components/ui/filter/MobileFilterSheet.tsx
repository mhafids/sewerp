import { createEffect, For, onCleanup, Show, type JSX } from 'solid-js';
import { X, RotateCcw, SlidersHorizontal } from 'lucide-solid';
import { Button } from '@/shared/components/ui/Button';

export interface MobileFilterSheetProps {
  isOpen: boolean;
  onClose: () => void;
  title?: string;
  activeCount?: number;
  onReset?: () => void;
  children: JSX.Element;
}

export function MobileFilterSheet(props: MobileFilterSheetProps) {
  createEffect(() => {
    if (typeof document === 'undefined') return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && props.isOpen) props.onClose();
    };
    document.addEventListener('keydown', onKey);
    onCleanup(() => document.removeEventListener('keydown', onKey));
  });

  createEffect(() => {
    if (typeof document === 'undefined') return;
    document.body.style.overflow = props.isOpen ? 'hidden' : '';
    onCleanup(() => {
      document.body.style.overflow = '';
    });
  });

  return (
    <Show when={props.isOpen}>
      <div class="fixed inset-0 z-50 md:hidden" role="dialog" aria-modal="true" aria-label={props.title ?? 'Filter'}>
        <div class="absolute inset-0 bg-slate-900/40" onClick={() => props.onClose()} />
        <div class="absolute inset-x-0 bottom-0 max-h-[86vh] flex flex-col rounded-t-3xl bg-white shadow-2xl animate-in slide-in-from-bottom">
          <div class="flex items-center justify-between px-4 py-3 border-b border-slate-100">
            <div class="mx-auto absolute left-1/2 -translate-x-1/2 top-2 h-1 w-10 rounded-full bg-slate-200" />
            <h2 class="text-base font-bold text-[#131B14] flex items-center gap-2">
              {props.title ?? 'Filter'}
              <Show when={(props.activeCount ?? 0) > 0}>
                <span class="text-[11px] font-semibold text-matcha-700 bg-matcha-100 rounded-full px-2 py-0.5">
                  {props.activeCount}
                </span>
              </Show>
            </h2>
            <button
              type="button"
              aria-label="Tutup filter"
              onClick={() => props.onClose()}
              class="w-9 h-9 rounded-full flex items-center justify-center text-slate-500 hover:bg-slate-100"
            >
              <X class="w-5 h-5" />
            </button>
          </div>

          <div class="flex-1 overflow-y-auto px-4 py-4 space-y-5 pb-24">{props.children}</div>

          <div class="absolute inset-x-0 bottom-0 bg-white border-t border-slate-100 px-4 py-3 pb-[calc(0.75rem+env(safe-area-inset-bottom))] flex items-center gap-2">
            <Button
              variant="outline"
              size="md"
              class="flex-1"
              leftIcon={<RotateCcw class="w-4 h-4" />}
              onClick={() => props.onReset?.()}
            >
              Reset
            </Button>
            <Button variant="primary" size="md" class="flex-[1.4]" onClick={props.onClose}>
              Terapkan
            </Button>
          </div>
        </div>
      </div>
    </Show>
  );
}

export interface FilterChip {
  label: string;
  onRemove: () => void;
}

export function FilterChipList(props: { chips: FilterChip[]; onClearAll?: () => void }) {
  return (
    <Show when={props.chips.length > 0}>
      <div class="flex items-center gap-1.5 overflow-x-auto pb-1 -mx-1 px-1 scrollbar-none md:hidden">
        <For each={props.chips}>
          {(chip) => (
            <button
              type="button"
              onClick={() => chip.onRemove()}
              class="inline-flex items-center gap-1 shrink-0 h-8 px-2.5 rounded-full border border-matcha-200 bg-matcha-50 text-[11px] font-semibold text-matcha-800"
            >
              <span class="max-w-[160px] truncate">{chip.label}</span>
              <X class="w-3 h-3" />
            </button>
          )}
        </For>
        <Show when={props.chips.length > 1 && props.onClearAll}>
          <button
            type="button"
            onClick={() => props.onClearAll?.()}
            class="shrink-0 h-8 px-2 text-[11px] font-semibold text-slate-500 underline"
          >
            Hapus semua
          </button>
        </Show>
      </div>
    </Show>
  );
}

export function MobileFilterButton(props: { count: number; onClick: () => void }) {
  const label = () => (props.count > 0 ? `Filter (${props.count} aktif)` : 'Filter');
  return (
    <button
      type="button"
      onClick={() => props.onClick()}
      aria-label={label()}
      title="Filter"
      class="relative inline-flex items-center justify-center w-12 h-12 rounded-xl border border-matcha-200 bg-white text-[#435246] active:bg-matcha-50"
    >
      <SlidersHorizontal class="w-[18px] h-[18px]" />
      <Show when={props.count > 0}>
        <span
          aria-hidden="true"
          class="absolute -top-1 -right-1 min-w-5 h-5 px-1 rounded-full bg-matcha-600 text-white text-[10px] font-bold inline-flex items-center justify-center ring-2 ring-white"
        >
          {props.count}
        </span>
      </Show>
    </button>
  );
}

export function FilterSection(props: { title: string; children: JSX.Element }) {
  return (
    <section class="space-y-2.5">
      <h3 class="text-xs font-bold uppercase tracking-wider text-[#5F6F62]">{props.title}</h3>
      {props.children}
    </section>
  );
}
