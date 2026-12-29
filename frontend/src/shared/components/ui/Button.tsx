import { mergeProps, splitProps, Show, type JSX } from 'solid-js';
import { Loader2 } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface ButtonProps extends JSX.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger' | 'success' | undefined;
  size?: 'floor' | 'md' | 'sm' | undefined;
  loading?: boolean | undefined;
  fullWidth?: boolean | undefined;
  leftIcon?: JSX.Element | undefined;
  rightIcon?: JSX.Element | undefined;
  unstyled?: boolean | undefined;
  /**
   * Di viewport mobile (<md) teks label disembunyikan dan tombol menjadi persegi 48px
   * berisi ikon saja. Wajib menyertakan `aria-label` deskriptif agar tetap jelas bagi
   * pembaca layar (dan untuk menghindari tombol ikon tanpa makna).
   */
  iconOnlyOnMobile?: boolean | undefined;
  classNames?:
    | { root?: string | undefined; icon?: string | undefined; label?: string | undefined; spinner?: string | undefined }
    | undefined;
}

type ButtonAccessibilityProps =
  | { iconOnlyOnMobile: true; 'aria-label': string }
  | { iconOnlyOnMobile?: false | undefined; 'aria-label'?: string | undefined };

export type ButtonComponentProps = ButtonProps & ButtonAccessibilityProps;

const VARIANT_CLS = {
  primary: 'bg-matcha-600 hover:bg-matcha-700 text-white shadow-acrylic-sm',
  secondary: 'bg-sakura-500 hover:bg-sakura-600 text-white',
  outline: 'border border-matcha-200 bg-white/80 text-matcha-700 hover:bg-matcha-50',
  ghost: 'text-[#435246] hover:bg-matcha-50',
  danger: 'bg-rose-600 hover:bg-rose-700 text-white',
  success: 'bg-emerald-600 hover:bg-emerald-700 text-white',
} as const;

const SIZE_CLS = {
  floor: 'min-h-[48px] h-12 px-5 rounded-xl text-base font-semibold',
  md: 'h-11 md:h-10 px-4 rounded-xl md:rounded-lg text-sm font-semibold',
  sm: 'h-8 px-3 rounded-lg text-xs font-medium',
} as const;

export function Button(rawProps: ButtonComponentProps) {
  const props = mergeProps(
    { variant: 'primary' as const, size: 'md' as const, loading: false, type: 'button' as const },
    rawProps
  );
  const [local, rest] = splitProps(props, [
    'variant',
    'size',
    'loading',
    'fullWidth',
    'leftIcon',
    'rightIcon',
    'unstyled',
    'class',
    'classNames',
    'children',
    'disabled',
    'iconOnlyOnMobile',
  ]);

  return (
    <button
      {...rest}
      disabled={local.disabled || local.loading}
      aria-busy={local.loading ? 'true' : undefined}
      class={
        local.unstyled
          ? local.class
          : cn(
              'inline-flex items-center justify-center gap-2 min-w-0 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-matcha-500 disabled:opacity-50 disabled:pointer-events-none select-none',
              VARIANT_CLS[local.variant],
              SIZE_CLS[local.size],
              local.iconOnlyOnMobile &&
                'max-md:!w-12 max-md:!h-12 max-md:!px-0 max-md:!gap-0 [&_svg]:max-md:!w-[18px] [&_svg]:max-md:!h-[18px]',
              local.fullWidth && 'w-full',
              local.class,
              local.classNames?.root
            )
      }
    >
      <Show
        when={local.loading}
        fallback={
          <Show when={local.leftIcon}>
            <span class={cn('shrink-0 inline-flex items-center justify-center', local.classNames?.icon)}>
              {local.leftIcon}
            </span>
          </Show>
        }
      >
        <span class="shrink-0 inline-flex items-center justify-center">
          <Loader2 class={cn('w-4 h-4 animate-spin', local.classNames?.spinner)} />
        </span>
      </Show>
      <span class={cn('truncate', local.iconOnlyOnMobile && 'max-md:hidden', local.classNames?.label)}>
        {local.children}
      </span>
      <Show when={!local.loading && local.rightIcon}>
        <span class={cn('shrink-0 inline-flex items-center justify-center', local.classNames?.icon)}>
          {local.rightIcon}
        </span>
      </Show>
    </button>
  );
}
