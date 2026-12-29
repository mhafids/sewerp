import { Show } from 'solid-js';
import { AlertTriangle, RefreshCw } from 'lucide-solid';
import { Button } from '@/shared/components/ui/Button';
import { cn } from '@/shared/utils/cn';
import type { DataTableClassNames } from './types';
import { resolveErrorMessage } from './utils';

export interface DataTableErrorStateProps {
  error: unknown;
  onRetry?: (() => void) | undefined;
  lastFailedFetch?: (() => Promise<void>) | undefined;
  classNames?: DataTableClassNames | undefined;
}

export function DataTableErrorState(props: DataTableErrorStateProps) {
  const message = () => resolveErrorMessage(props.error);

  return (
    <div
      role="alert"
      class={cn(
        'acrylic-tint-sakura rounded-2xl p-6 text-center flex flex-col items-center gap-3',
        props.classNames?.error
      )}
    >
      <AlertTriangle class="w-6 h-6 text-sakura-600" />
      <div class="space-y-1">
        <p class="text-sm font-semibold text-[#131B14]">{message().title}</p>
        <Show when={message().detail}>
          <p class="text-xs text-[#435246]">{message().detail}</p>
        </Show>
      </div>
      <Show when={props.onRetry || props.lastFailedFetch}>
        <Button
          variant="outline"
          size="sm"
          leftIcon={<RefreshCw class="w-3.5 h-3.5" />}
          onClick={() => {
            if (props.lastFailedFetch) {
              void props.lastFailedFetch();
            } else {
              props.onRetry?.();
            }
          }}
        >
          Coba Lagi
        </Button>
      </Show>
    </div>
  );
}
