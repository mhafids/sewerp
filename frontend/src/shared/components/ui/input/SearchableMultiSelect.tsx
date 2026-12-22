import { createMemo, createSignal, For, onCleanup, onMount, Show } from 'solid-js';
import { Check, ChevronDown, Search, X } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';
import type { SearchableSelectOption } from './SearchableSelect';

export interface SearchableMultiSelectProps {
  label?: string;
  values: string[];
  options: SearchableSelectOption[];
  placeholder?: string;
  searchPlaceholder?: string;
  emptyText?: string;
  onChange: (values: string[]) => void;
  class?: string;
  ariaLabel?: string;
}

export function SearchableMultiSelect(props: SearchableMultiSelectProps) {
  const [open, setOpen] = createSignal(false);
  const [query, setQuery] = createSignal('');
  let rootRef: HTMLDivElement | undefined;
  let searchRef: HTMLInputElement | undefined;

  const selectedSet = createMemo(() => new Set(props.values));

  const filteredOptions = createMemo(() => {
    const q = query().trim().toLowerCase();
    if (!q) return props.options;
    return props.options.filter(
      (opt) =>
        opt.label.toLowerCase().includes(q) ||
        (opt.sublabel && opt.sublabel.toLowerCase().includes(q))
    );
  });

  const triggerLabel = createMemo(() => {
    const count = props.values.length;
    if (count === 0) return props.placeholder ?? 'Semua';
    if (count === 1) {
      const found = props.options.find((o) => o.value === props.values[0]);
      return found ? found.label : '1 dipilih';
    }
    return `${count} dipilih`;
  });

  onMount(() => {
    const onDocClick = (e: MouseEvent) => {
      if (open() && rootRef && !rootRef.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && open()) {
        setOpen(false);
      }
    };
    document.addEventListener('click', onDocClick);
    document.addEventListener('keydown', onKeyDown);
    onCleanup(() => {
      document.removeEventListener('click', onDocClick);
      document.removeEventListener('keydown', onKeyDown);
    });
  });

  const toggleValue = (val: string) => {
    const current = props.values;
    const next = current.includes(val)
      ? current.filter((v) => v !== val)
      : [...current, val];
    props.onChange(next);
  };

  return (
    <div ref={rootRef} class={cn('relative min-w-0', props.class)}>
      <Show when={props.label}>
        <label class="block text-sm font-medium text-[#435246] mb-1.5">{props.label}</label>
      </Show>

      <button
        type="button"
        aria-label={props.ariaLabel ?? props.label ?? 'Filter pilihan ganda'}
        aria-expanded={open()}
        onClick={() => {
          const next = !open();
          setOpen(next);
          if (next) queueMicrotask(() => searchRef?.focus());
        }}
        class="w-full h-11 md:h-10 px-3 rounded-xl md:rounded-lg border border-matcha-200 bg-white/90 text-left text-sm flex items-center justify-between gap-2 focus:outline-none focus:ring-2 focus:ring-matcha-500"
      >
        <span
          class={cn(
            'truncate',
            props.values.length > 0 ? 'text-[#131B14] font-medium' : 'text-[#435246]'
          )}
        >
          {triggerLabel()}
        </span>
        <div class="flex items-center gap-1 shrink-0">
          <Show when={props.values.length > 0}>
            <span class="px-1.5 py-0.5 rounded-full text-[11px] font-semibold bg-matcha-100 text-matcha-800 tabular-nums">
              {props.values.length}
            </span>
          </Show>
          <ChevronDown
            class={cn('w-4 h-4 text-[#5F6F62] transition-transform', open() && 'rotate-180')}
          />
        </div>
      </button>

      <Show when={open()}>
        <div class="absolute z-40 left-0 mt-1 w-72 max-w-[90vw] acrylic-overlay rounded-xl border border-matcha-200 shadow-acrylic-lg overflow-hidden">
          <div class="p-2 border-b border-matcha-100 bg-white/70 space-y-1.5">
            <div class="flex items-center gap-2 px-2.5 h-8 rounded-lg border border-matcha-200 bg-white">
              <Search class="w-3.5 h-3.5 text-[#5F6F62] shrink-0" />
              <input
                ref={searchRef}
                type="text"
                value={query()}
                onInput={(e) => setQuery(e.currentTarget.value)}
                placeholder={props.searchPlaceholder ?? 'Cari...'}
                class="w-full min-w-0 bg-transparent text-xs text-[#131B14] focus:outline-none"
              />
              <Show when={query()}>
                <button
                  type="button"
                  aria-label="Hapus pencarian"
                  onClick={() => setQuery('')}
                  class="text-[#5F6F62]"
                >
                  <X class="w-3.5 h-3.5" />
                </button>
              </Show>
            </div>
            <Show when={props.values.length > 0}>
              <div class="flex items-center justify-between px-1 text-[11px] text-[#5F6F62]">
                <span>{props.values.length} terpilih</span>
                <button
                  type="button"
                  onClick={() => props.onChange([])}
                  class="text-matcha-700 font-semibold hover:underline"
                >
                  Reset Pilihan
                </button>
              </div>
            </Show>
          </div>

          <div class="max-h-60 overflow-y-auto p-1.5 space-y-0.5">
            <Show
              when={filteredOptions().length > 0}
              fallback={
                <div class="py-4 text-center text-xs text-[#5F6F62]">
                  {props.emptyText ?? 'Tidak ada pilihan tersedia'}
                </div>
              }
            >
              <For each={filteredOptions()}>
                {(opt) => {
                  const checked = () => selectedSet().has(opt.value);
                  return (
                    <button
                      type="button"
                      onClick={() => toggleValue(opt.value)}
                      class={cn(
                        'w-full px-2.5 py-2 rounded-lg text-left text-xs flex items-center gap-2.5 transition-colors',
                        checked()
                          ? 'bg-matcha-100/80 text-matcha-900 font-semibold'
                          : 'text-[#131B14] hover:bg-matcha-50'
                      )}
                    >
                      <span
                        class={cn(
                          'w-4 h-4 rounded border flex items-center justify-center shrink-0',
                          checked()
                            ? 'bg-matcha-600 border-matcha-600 text-white'
                            : 'border-matcha-300 bg-white'
                        )}
                      >
                        <Show when={checked()}>
                          <Check class="w-3 h-3" />
                        </Show>
                      </span>
                      <div class="min-w-0 flex-1">
                        <div class="truncate">{opt.label}</div>
                        <Show when={opt.sublabel}>
                          <div class="text-[11px] text-[#5F6F62] truncate">{opt.sublabel}</div>
                        </Show>
                      </div>
                    </button>
                  );
                }}
              </For>
            </Show>
          </div>
        </div>
      </Show>
    </div>
  );
}
