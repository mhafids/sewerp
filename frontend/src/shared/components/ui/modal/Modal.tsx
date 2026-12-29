import { mergeProps, createEffect, onCleanup, Show, type JSX } from 'solid-js';
import { ModalHeader } from './ModalHeader';
import { cn } from '@/shared/utils/cn';

const SIZES = {
  sm: 'sm:max-w-sm',
  md: 'sm:max-w-lg',
  lg: 'sm:max-w-2xl',
  xl: 'sm:max-w-4xl',
  '2xl': 'sm:max-w-6xl',
} as const;

// Track open modal stack so Escape only closes the topmost modal (TS-XCOMP-NEG-02)
const openModalStack: symbol[] = [];

export interface ModalRef {
  open: () => void;
  close: () => void;
}

export interface AdaptiveSheetModalProps {
  isOpen: boolean;
  onClose: () => void;
  title?: string;
  description?: string;
  size?: keyof typeof SIZES;
  class?: string;
  children: JSX.Element;
}

export function AdaptiveSheetModal(rawProps: AdaptiveSheetModalProps) {
  const props = mergeProps({ size: 'md' as const }, rawProps);
  const modalToken = Symbol('modal');

  createEffect(() => {
    if (!props.isOpen) return;
    openModalStack.push(modalToken);
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && openModalStack[openModalStack.length - 1] === modalToken) {
        e.stopPropagation();
        props.onClose();
      }
    };
    document.addEventListener('keydown', onKeyDown);
    onCleanup(() => {
      const idx = openModalStack.lastIndexOf(modalToken);
      if (idx !== -1) openModalStack.splice(idx, 1);
      document.removeEventListener('keydown', onKeyDown);
    });
  });

  return (
    <Show when={props.isOpen}>
      <div
        class="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/40 p-0 sm:p-4"
        onClick={(e) => {
          if (e.target === e.currentTarget) {
            e.stopPropagation();
            props.onClose();
          }
        }}
      >
        <div
          role="dialog"
          aria-modal="true"
          class={cn(
            'w-full acrylic-overlay rounded-t-3xl sm:rounded-2xl max-h-[90dvh] sm:max-h-[85vh] flex flex-col overflow-hidden shadow-acrylic-lg',
            SIZES[props.size],
            props.class
          )}
        >
          <Show when={props.title || props.description}>
            <ModalHeader title={props.title ?? ''} description={props.description} onClose={props.onClose} />
          </Show>
          <div class="p-3 sm:p-3.5 overflow-y-auto flex-1 min-w-0">{props.children}</div>
        </div>
      </div>
    </Show>
  );
}
