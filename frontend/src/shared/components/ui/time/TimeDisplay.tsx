import { cn } from '@/shared/utils/cn';

export interface TimeDisplayProps {
  isoDate: string;
  mode?: 'date' | 'datetime' | 'deadline';
  class?: string;
}

export function TimeDisplay(props: TimeDisplayProps) {
  const d = () => new Date(props.isoDate);
  const diffDays = () => Math.ceil((d().getTime() - Date.now()) / 86400000);

  return (
    <span
      class={cn(
        'font-mono tabular-nums text-xs',
        props.mode === 'deadline' && diffDays() < 0
          ? 'text-rose-600 font-semibold'
          : props.mode === 'deadline' && diffDays() <= 3
            ? 'text-amber-700 font-semibold'
            : 'text-[#435246]',
        props.class
      )}
    >
      {props.mode === 'deadline'
        ? diffDays() < 0
          ? `Terlambat ${Math.abs(diffDays())} Hari`
          : `Sisa ${diffDays()} Hari`
        : props.mode === 'datetime'
          ? d().toLocaleString('id-ID', { dateStyle: 'short', timeStyle: 'short' })
          : d().toLocaleDateString('id-ID')}
    </span>
  );
}
