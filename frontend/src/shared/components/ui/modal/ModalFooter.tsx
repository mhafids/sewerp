import { type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function ModalFooter(props: { class?: string; children: JSX.Element }) {
  return (
    <div
      class={cn(
        'px-3.5 py-2.5 border-t border-matcha-100 flex flex-wrap items-center justify-end gap-2',
        props.class
      )}
    >
      {props.children}
    </div>
  );
}
