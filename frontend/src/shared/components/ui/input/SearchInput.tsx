import { mergeProps, onCleanup, Show } from 'solid-js';
import { Search, X } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface SearchInputProps {
  value: string;
  placeholder?: string;
  debounceMs?: number;
  onSearch: (q: string) => void;
  class?: string;
}

export function SearchInput(rawProps: SearchInputProps) {
  const props = mergeProps({ placeholder: 'Cari...', debounceMs: 300 }, rawProps);
  let timer: ReturnType<typeof setTimeout> | undefined;

  const handleInput = (val: string) => {
    clearTimeout(timer);
    timer = setTimeout(() => props.onSearch(val), props.debounceMs);
  };

  onCleanup(() => clearTimeout(timer));

  return (
    <div
      class={cn(
        'flex items-center h-11 md:h-10 px-3.5 rounded-full md:rounded-xl border border-matcha-200 bg-white/90 focus-within:ring-2 focus-within:ring-matcha-500 min-w-0',
        props.class
      )}
    >
      <Search class="w-4 h-4 text-[#5F6F62] mr-2 shrink-0" />
      <input
        type="search"
        value={props.value}
        onInput={(e) => handleInput(e.currentTarget.value)}
        onKeyDown={(e) => {
          if (e.key === 'Enter') {
            clearTimeout(timer);
            props.onSearch(e.currentTarget.value);
          }
        }}
        placeholder={props.placeholder}
        class="w-full min-w-0 bg-transparent text-base md:text-sm text-[#131B14] focus:outline-none"
      />
      <Show when={props.value}>
        <button
          type="button"
          aria-label="Hapus pencarian"
          onClick={() => {
            clearTimeout(timer);
            props.onSearch('');
          }}
          class="ml-1 p-1 text-[#5F6F62] shrink-0 inline-flex items-center justify-center"
        >
          <X class="w-4 h-4" />
        </button>
      </Show>
    </div>
  );
}
