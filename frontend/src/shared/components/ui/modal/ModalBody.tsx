import { type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export function ModalBody(props: { class?: string; children: JSX.Element }) {
  return <div class={cn('p-3.5 overflow-y-auto flex-1 min-w-0', props.class)}>{props.children}</div>;
}
