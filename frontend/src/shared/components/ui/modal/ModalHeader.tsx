import { X } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface ModalHeaderProps {
  title: string;
  onClose: () => void;
  class?: string;
}

export function ModalHeader(props: ModalHeaderProps) {
  return (
    <div class={cn('border-b border-matcha-100 px-3.5 py-2.5', props.class)}>
      <div class="w-12 h-1.5 bg-slate-300 rounded-full mx-auto my-2 sm:hidden" />
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-base sm:text-lg font-bold text-[#131B14] truncate min-w-0">{props.title}</h2>
        <button
          type="button"
          aria-label="Tutup"
          onClick={props.onClose}
          class="p-2 rounded-lg text-[#435246] hover:bg-matcha-50 shrink-0 inline-flex items-center justify-center"
        >
          <X class="w-5 h-5" />
        </button>
      </div>
    </div>
  );
}
