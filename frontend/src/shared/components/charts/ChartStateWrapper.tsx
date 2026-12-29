import { Show, type JSX } from 'solid-js';
import { BarChart3 } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';
import { ShimmerSkeleton } from '@/shared/components/feedback/ShimmerSkeleton';
import { EmptyState } from '@/shared/components/feedback/EmptyState';
import { Button } from '@/shared/components/ui/Button';

export interface ChartStateWrapperProps {
  title?: string | undefined;
  loading?: boolean | undefined;
  error?: string | boolean | undefined;
  empty?: boolean | undefined;
  emptyTitle?: string | undefined;
  emptyDescription?: string | undefined;
  onRetry?: (() => void) | undefined;
  variant?: 'card' | 'bare' | undefined;
  unstyled?: boolean | undefined;
  class?: string | undefined;
  headerClass?: string | undefined;
  children: JSX.Element;
}

export function ChartStateWrapper(props: ChartStateWrapperProps) {
  const isCard = () => props.variant !== 'bare' && !props.unstyled;

  return (
    <section class={cn(isCard() && 'acrylic-card rounded-2xl p-4 min-w-0', !isCard() && 'min-w-0', props.class)}>
      <Show when={props.title}>
        <h3 class={cn('text-sm font-semibold text-[#131B14] mb-3 truncate', props.headerClass)}>{props.title}</h3>
      </Show>

      <Show when={!props.loading} fallback={<ShimmerSkeleton variant="card" count={1} height="220px" />}>
        <Show
          when={!props.error}
          fallback={
            <div class="rounded-xl border border-rose-200 bg-rose-50/70 p-4 text-center space-y-2">
              <p class="text-sm font-medium text-rose-800">
                {typeof props.error === 'string' ? props.error : 'Gagal memuat data grafik'}
              </p>
              <Show when={props.onRetry}>
                <Button variant="outline" size="sm" onClick={props.onRetry}>
                  Coba Lagi
                </Button>
              </Show>
            </div>
          }
        >
          <Show
            when={!props.empty}
            fallback={
              <EmptyState
                icon={<BarChart3 class="w-5 h-5" />}
                title={props.emptyTitle ?? 'Belum Ada Data Grafik'}
                description={props.emptyDescription ?? 'Data akan tampil setelah transaksi tersedia.'}
              />
            }
          >
            {props.children}
          </Show>
        </Show>
      </Show>
    </section>
  );
}
