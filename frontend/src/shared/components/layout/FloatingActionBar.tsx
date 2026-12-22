import { type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function FloatingActionBar(props: { class?: string; children: JSX.Element }) {
  return (
    <div
      class={cn(
        'md:hidden fixed bottom-16 inset-x-0 z-20 h-16 px-4 acrylic-chrome border-t border-matcha-100 flex items-center gap-2',
        props.class
      )}
    >
      {props.children}
    </div>
  );
}
