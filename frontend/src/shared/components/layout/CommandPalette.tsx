import { Show, createEffect, onCleanup } from 'solid-js';

export interface CommandPaletteProps {
  isOpen: boolean;
  onClose: () => void;
}

export function CommandPalette(props: CommandPaletteProps) {
  let inputRef: HTMLInputElement | undefined;

  createEffect(() => {
    if (!props.isOpen) return;
    queueMicrotask(() => inputRef?.focus());
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') props.onClose();
    };
    document.addEventListener('keydown', onKey);
    onCleanup(() => document.removeEventListener('keydown', onKey));
  });

  return (
    <Show when={props.isOpen}>
      <div
        class="fixed inset-0 z-50 bg-black/40 flex items-start justify-center pt-20 p-4"
        onClick={(e) => {
          if (e.target === e.currentTarget) props.onClose();
        }}
      >
        <div
          role="dialog"
          aria-modal="true"
          aria-label="Command Palette"
          class="w-full max-w-lg acrylic-overlay rounded-2xl p-4 shadow-acrylic-lg"
        >
          <input
            ref={inputRef}
            type="text"
            placeholder="Ketik perintah atau halaman..."
            class="w-full h-11 px-3 rounded-xl border border-matcha-200 bg-white text-base md:text-sm focus:outline-none focus:ring-2 focus:ring-matcha-500"
          />
        </div>
      </div>
    </Show>
  );
}
