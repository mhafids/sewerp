import { For, Show, createEffect, createMemo, createSignal, onCleanup, untrack } from 'solid-js';
import { A } from '@solidjs/router';
import { cn } from '@/shared/utils/cn';
import { resolveSidebarConfig, type SidebarNavInput } from '@/shared/constants';
import { useSiteSettings } from '@/shared/contexts/SiteSettingsContext';
import { SidebarIcon } from './SidebarIcon';

export interface MobileDrawerProps {
  isOpen: boolean;
  onClose: () => void;
  config?: SidebarNavInput | undefined;
  brandTitle?: string | undefined;
  userRoles?: string[] | undefined;
  showIcons?: boolean | undefined;
  class?: string | undefined;
  classNames?:
    | {
        backdrop?: string | undefined;
        dialog?: string | undefined;
        brand?: string | undefined;
        sectionTitle?: string | undefined;
        item?: string | undefined;
        activeItem?: string | undefined;
      }
    | undefined;
}

export function MobileDrawer(props: MobileDrawerProps) {
  const site = useSiteSettings();
  const resolved = createMemo(() =>
    resolveSidebarConfig(props.config, {
      target: 'mobile',
      userRoles: props.userRoles,
    })
  );

  const [rendered, setRendered] = createSignal(untrack(() => props.isOpen));
  const [visible, setVisible] = createSignal(untrack(() => props.isOpen));
  let closeTimer: ReturnType<typeof setTimeout> | undefined;

  createEffect(() => {
    clearTimeout(closeTimer);
    if (props.isOpen) {
      setRendered(true);
      requestAnimationFrame(() => {
        requestAnimationFrame(() => setVisible(true));
      });
    } else {
      setVisible(false);
      closeTimer = setTimeout(() => setRendered(false), 300);
    }
    onCleanup(() => clearTimeout(closeTimer));
  });

  createEffect(() => {
    if (!props.isOpen) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') props.onClose();
    };
    document.addEventListener('keydown', onKey);
    onCleanup(() => document.removeEventListener('keydown', onKey));
  });

  return (
    <Show when={rendered()}>
      <div
        class={cn(
          'fixed inset-0 z-50 bg-black/40 transition-opacity duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none',
          visible() ? 'opacity-100' : 'opacity-0',
          props.classNames?.backdrop
        )}
        onClick={(e) => {
          if (e.target === e.currentTarget) props.onClose();
        }}
      >
        <div
          role="dialog"
          aria-modal="true"
          class={cn(
            'fixed inset-y-0 left-0 w-72 max-w-[85vw] h-[100dvh] acrylic-overlay p-4 flex flex-col gap-1.5 shadow-acrylic-lg overflow-y-auto transition-transform duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none',
            visible() ? 'translate-x-0' : '-translate-x-full',
            props.class,
            props.classNames?.dialog
          )}
        >
          <div class={cn('pb-3 border-b border-matcha-100 flex items-center gap-2', props.classNames?.brand)}>
            <Show when={site.wideLogoUrl()}>
              {(url) => (
                <img
                  src={url()}
                  alt={props.brandTitle ?? resolved().mobileBrandTitle}
                  class="max-w-[180px] max-h-12 object-contain"
                />
              )}
            </Show>
            <Show when={!site.wideLogoUrl()}>
              <span class="font-bold text-lg text-matcha-900">{props.brandTitle ?? resolved().mobileBrandTitle}</span>
            </Show>
          </div>
          <For each={resolved().sections}>
            {(section) => (
              <div class="flex flex-col gap-1">
                <Show when={section.title}>
                  <div
                    class={cn(
                      'px-3 pt-2 pb-1 text-[11px] font-semibold uppercase tracking-wider text-[#5F6F62]',
                      props.classNames?.sectionTitle
                    )}
                  >
                    {section.title}
                  </div>
                </Show>
                <For each={section.items}>
                  {(item) => {
                    const label = () => item.mobileLabel ?? item.label;
                    return (
                      <Show
                        when={!item.disabled}
                        fallback={
                          <span
                            aria-disabled="true"
                            class={cn(
                              'h-11 px-3 rounded-xl flex items-center gap-3 text-sm font-medium text-[#131B14] opacity-50 pointer-events-none',
                              props.classNames?.item
                            )}
                          >
                            <Show when={props.showIcons !== false}>
                              <SidebarIcon name={item.icon} />
                            </Show>
                            <span class="truncate flex-1">{label()}</span>
                          </span>
                        }
                      >
                        <A
                          href={item.href}
                          end={item.end}
                          onClick={props.onClose}
                          activeClass={cn('bg-matcha-100 text-matcha-800 font-semibold', props.classNames?.activeItem)}
                          class={cn(
                            'h-11 px-3 rounded-xl flex items-center gap-3 text-sm font-medium text-[#131B14] hover:bg-matcha-50',
                            props.classNames?.item
                          )}
                        >
                          <Show when={props.showIcons !== false}>
                            <SidebarIcon name={item.icon} />
                          </Show>
                          <span class="truncate flex-1">{label()}</span>
                          <Show when={item.badge !== undefined}>
                            <span class="px-1.5 py-0.5 text-[10px] font-semibold rounded-full bg-matcha-100 text-matcha-800">
                              {item.badge}
                            </span>
                          </Show>
                        </A>
                      </Show>
                    );
                  }}
                </For>
              </div>
            )}
          </For>
        </div>
      </div>
    </Show>
  );
}
