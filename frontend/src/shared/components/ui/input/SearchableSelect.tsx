import { createMemo, createSignal, For, onCleanup, onMount, Show } from 'solid-js';
import { Check, ChevronDown, Search, X } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface SearchableSelectOption {
  value: string;
  label: string;
  sublabel?: string;
  badge?: string;
  disabled?: boolean;
}

export interface SearchableSelectProps {
  label?: string;
  value: string;
  options: SearchableSelectOption[];
  placeholder?: string;
  searchPlaceholder?: string;
  emptyText?: string;
  error?: string;
  disabled?: boolean;
  loading?: boolean;
  onChange: (value: string) => void;
  onSearchChange?: (q: string) => void;
  onBlur?: () => void;
  clearable?: boolean;
  class?: string;
  ariaLabel?: string;
}

export function SearchableSelect(props: SearchableSelectProps) {
  const [open, setOpen] = createSignal(false);
  const [query, setQuery] = createSignal('');
  let rootRef: HTMLDivElement | undefined;
  let searchRef: HTMLInputElement | undefined;

  const selectedOption = createMemo(() =>
    props.options.find((opt) => opt.value === props.value)
  );

  const filteredOptions = createMemo(() => {
    if (props.onSearchChange) return props.options;
    const q = query().trim().toLowerCase();
    if (!q) return props.options;
    return props.options.filter(
      (opt) =>
        opt.label.toLowerCase().includes(q) ||
        (opt.sublabel && opt.sublabel.toLowerCase().includes(q))
    );
  });

  const closeDropdown = () => {
    if (open()) {
      setOpen(false);
      props.onBlur?.();
    }
  };

  onMount(() => {
    const onDocClick = (e: MouseEvent) => {
      if (open() && rootRef && !rootRef.contains(e.target as Node)) {
        closeDropdown();
      }
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && open()) {
        closeDropdown();
      }
    };
    document.addEventListener('click', onDocClick);
    document.addEventListener('keydown', onKeyDown);
    onCleanup(() => {
      document.removeEventListener('click', onDocClick);
      document.removeEventListener('keydown', onKeyDown);
    });
  });

  const handleToggle = () => {
    if (props.disabled) return;
    const next = !open();
    setOpen(next);
    if (next) {
      queueMicrotask(() => searchRef?.focus());
    } else {
      props.onBlur?.();
    }
  };

  const handleSearchInput = (val: string) => {
    setQuery(val);
    props.onSearchChange?.(val);
  };

  return (
    <div ref={rootRef} class={cn('relative space-y-1.5 min-w-0', props.class)}>
      <Show when={props.label}>
        <label class="block text-sm font-medium text-[#435246]">{props.label}</label>
      </Show>

      <button
        type="button"
        disabled={props.disabled}
        aria-label={props.ariaLabel ?? props.label ?? 'Pilih opsi'}
        aria-expanded={open()}
        aria-invalid={props.error ? 'true' : undefined}
        onClick={handleToggle}
        class={cn(
          'w-full h-12 md:h-10 px-3.5 rounded-xl md:rounded-lg border bg-white/90 text-left text-base md:text-sm flex items-center justify-between gap-2 focus:outline-none focus:ring-2 focus:ring-matcha-500 disabled:opacity-50',
          props.error ? 'border-rose-500' : 'border-matcha-200'
        )}
      >
        <span class={cn('truncate', selectedOption() ? 'text-[#131B14]' : 'text-[#5F6F62]')}>
          {selectedOption()
            ? selectedOption()!.label
            : props.placeholder ?? 'Pilih...'}
        </span>
        <div class="flex items-center gap-1 shrink-0">
          <Show when={props.clearable && props.value}>
            <span
              role="button"
              tabIndex={-1}
              aria-label="Hapus pilihan"
              onClick={(e) => {
                e.stopPropagation();
                props.onChange('');
              }}
              class="p-0.5 rounded hover:bg-matcha-100 text-[#5F6F62]"
            >
              <X class="w-3.5 h-3.5" />
            </span>
          </Show>
          <ChevronDown
            class={cn(
              'w-4 h-4 text-[#5F6F62] transition-transform',
              open() && 'rotate-180'
            )}
          />
        </div>
      </button>

      <Show when={open()}>
        <div class="absolute z-40 left-0 right-0 mt-1 acrylic-overlay rounded-xl border border-matcha-200 shadow-acrylic-lg overflow-hidden">
          <div class="p-2 border-b border-matcha-100 bg-white/70">
            <div class="flex items-center gap-2 px-2.5 h-9 rounded-lg border border-matcha-200 bg-white">
              <Search class="w-3.5 h-3.5 text-[#5F6F62] shrink-0" />
              <input
                ref={searchRef}
                type="text"
                value={query()}
                onInput={(e) => handleSearchInput(e.currentTarget.value)}
                placeholder={props.searchPlaceholder ?? 'Cari nama...'}
                class="w-full min-w-0 bg-transparent text-sm text-[#131B14] focus:outline-none"
              />
              <Show when={query()}>
                <button
                  type="button"
                  aria-label="Bersihkan pencarian"
                  onClick={() => handleSearchInput('')}
                  class="text-[#5F6F62] hover:text-[#131B14]"
                >
                  <X class="w-3.5 h-3.5" />
                </button>
              </Show>
            </div>
          </div>

          <div class="max-h-60 overflow-y-auto p-1.5 space-y-0.5">
            <Show
              when={!props.loading}
              fallback={
                <div class="py-4 text-center text-xs text-[#5F6F62]">Memuat data...</div>
              }
            >
              <Show
                when={filteredOptions().length > 0}
                fallback={
                  <div class="py-4 text-center text-xs text-[#5F6F62]">
                    {props.emptyText ?? 'Data tidak ditemukan'}
                  </div>
                }
              >
                <For each={filteredOptions()}>
                  {(opt) => {
                    const isSelected = () => opt.value === props.value;
                    return (
                      <button
                        type="button"
                        disabled={opt.disabled}
                        onClick={() => {
                          props.onChange(opt.value);
                          setOpen(false);
                          props.onBlur?.();
                        }}
                        class={cn(
                          'w-full px-2.5 py-2 rounded-lg text-left text-sm flex items-center justify-between gap-2 transition-colors disabled:opacity-45 disabled:pointer-events-none',
                          isSelected()
                            ? 'bg-matcha-100 text-matcha-900 font-semibold'
                            : 'text-[#131B14] hover:bg-matcha-50'
                        )}
                      >
                        <div class="min-w-0 flex-1">
                          <div class="truncate">{opt.label}</div>
                          <Show when={opt.sublabel}>
                            <div class="text-xs text-[#5F6F62] truncate">{opt.sublabel}</div>
                          </Show>
                        </div>
                        <div class="flex items-center gap-1.5 shrink-0">
                          <Show when={opt.badge}>
                            <span class="px-2 py-0.5 rounded-full text-[11px] font-semibold bg-matcha-50 text-matcha-800 ring-1 ring-matcha-200">
                              {opt.badge}
                            </span>
                          </Show>
                          <Show when={isSelected()}>
                            <Check class="w-4 h-4 text-matcha-700" />
                          </Show>
                        </div>
                      </button>
                    );
                  }}
                </For>
              </Show>
            </Show>
          </div>
        </div>
      </Show>

      <Show when={props.error}>
        <p class="text-xs font-medium text-rose-600">{props.error}</p>
      </Show>
    </div>
  );
}
