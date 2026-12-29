import { For, Show, createMemo, createSignal } from 'solid-js';
import { A } from '@solidjs/router';
import { Menu } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';
import { resolveSidebarConfig, type SidebarNavInput } from '@/shared/constants';
import { useSiteSettings } from '@/shared/contexts/SiteSettingsContext';
import { SidebarIcon } from './SidebarIcon';

export const SIDEBAR_COLLAPSED_STORAGE_KEY = 'sewerp-sidebar-collapsed';

export function readStoredSidebarCollapsed(storageKey = SIDEBAR_COLLAPSED_STORAGE_KEY, fallback = false): boolean {
  if (typeof window === 'undefined') return fallback;
  try {
    const stored = window.localStorage.getItem(storageKey);
    if (stored === 'true') return true;
    if (stored === 'false') return false;
  } catch {
    // Ignore storage access errors
  }
  return fallback;
}

export function writeStoredSidebarCollapsed(collapsed: boolean, storageKey = SIDEBAR_COLLAPSED_STORAGE_KEY): void {
  if (typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(storageKey, String(collapsed));
  } catch {
    // Ignore storage write errors
  }
}

export interface DesktopSidebarProps {
  class?: string | undefined;
  config?: SidebarNavInput | undefined;
  brandTitle?: string | undefined;
  userRoles?: string[] | undefined;
  collapsed?: boolean | undefined;
  defaultCollapsed?: boolean | undefined;
  collapseMode?: 'rail' | 'hidden' | undefined;
  onToggleCollapse?: ((collapsed: boolean) => void) | undefined;
  storageKey?: string | undefined;
  classNames?:
    | {
        root?: string | undefined;
        header?: string | undefined;
        brand?: string | undefined;
        toggleButton?: string | undefined;
        nav?: string | undefined;
        sectionTitle?: string | undefined;
        item?: string | undefined;
        activeItem?: string | undefined;
      }
    | undefined;
}

export function DesktopSidebar(props: DesktopSidebarProps) {
  const site = useSiteSettings();
  const storageKey = () => props.storageKey ?? SIDEBAR_COLLAPSED_STORAGE_KEY;
  const [internalCollapsed, setInternalCollapsed] = createSignal(
    readStoredSidebarCollapsed(storageKey(), props.defaultCollapsed ?? false)
  );

  const isCollapsed = () => (props.collapsed !== undefined ? props.collapsed : internalCollapsed());
  const collapseMode = () => props.collapseMode ?? 'rail';
  const isHiddenMode = () => collapseMode() === 'hidden';
  const isRailCollapsed = () => isCollapsed() && !isHiddenMode();

  const handleToggle = () => {
    const next = !isCollapsed();
    if (props.collapsed === undefined) {
      setInternalCollapsed(next);
      writeStoredSidebarCollapsed(next, storageKey());
    }
    props.onToggleCollapse?.(next);
  };

  const resolved = createMemo(() =>
    resolveSidebarConfig(props.config, {
      target: 'desktop',
      userRoles: props.userRoles,
    })
  );

  return (
    <aside
      aria-label="Navigasi Utama Desktop"
      aria-hidden={isHiddenMode() && isCollapsed() ? 'true' : undefined}
      data-collapsed={isCollapsed() ? 'true' : 'false'}
      data-collapse-mode={collapseMode()}
      class={cn(
        'hidden md:flex fixed inset-y-0 left-0 z-30 flex-col acrylic-chrome border-r border-matcha-100 h-[100dvh] overflow-y-auto overflow-x-hidden px-3 py-4 gap-1 transition-[width,transform,opacity] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none will-change-[width,transform] print:hidden',
        isHiddenMode()
          ? isCollapsed()
            ? 'w-60 -translate-x-full opacity-0 pointer-events-none'
            : 'w-60 translate-x-0 opacity-100'
          : isCollapsed()
            ? 'w-[72px]'
            : 'w-60',
        props.class,
        props.classNames?.root
      )}
    >
      <div
        class={cn(
          'flex items-center min-h-[40px] mb-3 transition-[padding] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]',
          isRailCollapsed() ? 'px-1.5 justify-between' : 'pl-3 pr-1 justify-between gap-2',
          props.classNames?.header
        )}
      >
        <Show when={isRailCollapsed() ? site.squareLogoUrl() : site.wideLogoUrl()}>
          {(url) => (
            <img
              src={url()}
              alt={props.brandTitle ?? resolved().brandTitle}
              class={
                isRailCollapsed() ? 'w-9 h-9 object-contain shrink-0' : 'max-w-[150px] max-h-10 object-contain shrink-0'
              }
            />
          )}
        </Show>
        <Show when={!(isRailCollapsed() ? site.squareLogoUrl() : site.wideLogoUrl())}>
          <span
            aria-hidden={isRailCollapsed() ? 'true' : undefined}
            class={cn(
              'font-bold text-lg text-matcha-900 truncate whitespace-nowrap overflow-hidden transition-[max-width,opacity,transform] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none',
              isRailCollapsed()
                ? 'max-w-0 opacity-0 -translate-x-2 pointer-events-none'
                : 'max-w-[160px] opacity-100 translate-x-0',
              props.classNames?.brand
            )}
          >
            {props.brandTitle ?? resolved().brandTitle}
          </span>
        </Show>
        <button
          type="button"
          aria-label={isCollapsed() ? 'Tampilkan Sidebar' : 'Sembunyikan Sidebar'}
          aria-expanded={!isCollapsed()}
          title={isCollapsed() ? 'Tampilkan Sidebar' : 'Sembunyikan Sidebar'}
          onClick={handleToggle}
          class={cn(
            'w-9 h-9 rounded-xl flex items-center justify-center text-[#435246] hover:bg-matcha-50 shrink-0 transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]',
            isCollapsed() && 'rotate-180',
            props.classNames?.toggleButton
          )}
        >
          <Menu class="w-5 h-5" />
        </button>
      </div>

      <nav class={cn('flex flex-col gap-1 flex-1', props.classNames?.nav)}>
        <For each={resolved().sections}>
          {(section, sectionIndex) => (
            <div class="flex flex-col gap-1">
              <Show when={sectionIndex() > 0}>
                <div
                  class={cn(
                    'grid transition-[grid-template-rows,opacity,margin] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]',
                    isRailCollapsed() ? 'grid-rows-[1fr] opacity-100 my-1.5' : 'grid-rows-[0fr] opacity-0 my-0'
                  )}
                >
                  <div class="overflow-hidden">
                    <div class="mx-2 border-t border-matcha-100" />
                  </div>
                </div>
              </Show>
              <Show when={section.title}>
                <div
                  aria-hidden={isRailCollapsed() ? 'true' : undefined}
                  class={cn(
                    'grid transition-[grid-template-rows,opacity] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]',
                    isRailCollapsed() ? 'grid-rows-[0fr] opacity-0' : 'grid-rows-[1fr] opacity-100'
                  )}
                >
                  <div class="overflow-hidden">
                    <div
                      class={cn(
                        'px-3 pt-3 pb-1 text-[11px] font-semibold uppercase tracking-wider text-[#5F6F62] whitespace-nowrap truncate',
                        props.classNames?.sectionTitle
                      )}
                    >
                      {section.title}
                    </div>
                  </div>
                </div>
              </Show>
              <For each={section.items}>
                {(item) => {
                  const itemLayoutClass =
                    'h-11 px-3.5 rounded-xl flex items-center text-sm font-medium overflow-hidden transition-colors duration-200';
                  const labelTransitionClass = () =>
                    cn(
                      'flex items-center flex-1 min-w-0 gap-2 overflow-hidden whitespace-nowrap transition-[max-width,opacity,transform,margin] duration-300 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none',
                      isRailCollapsed()
                        ? 'max-w-0 opacity-0 -translate-x-2 ml-0 pointer-events-none'
                        : 'max-w-[160px] opacity-100 translate-x-0 ml-3'
                    );

                  return (
                    <Show
                      when={!item.disabled}
                      fallback={
                        <span
                          aria-disabled="true"
                          aria-label={item.label}
                          title={isRailCollapsed() ? item.label : undefined}
                          class={cn(
                            itemLayoutClass,
                            'text-[#435246] opacity-50 pointer-events-none',
                            props.classNames?.item
                          )}
                        >
                          <SidebarIcon
                            name={item.icon ?? (isRailCollapsed() ? 'circle' : undefined)}
                            class="w-5 h-5 shrink-0"
                          />
                          <span aria-hidden={isRailCollapsed() ? 'true' : undefined} class={labelTransitionClass()}>
                            <span class="truncate flex-1">{item.label}</span>
                            <Show when={item.badge !== undefined}>
                              <span class="px-1.5 py-0.5 text-[10px] font-semibold rounded-full bg-matcha-100 text-matcha-800 shrink-0">
                                {item.badge}
                              </span>
                            </Show>
                          </span>
                        </span>
                      }
                    >
                      <A
                        href={item.href}
                        end={item.end}
                        aria-label={item.label}
                        title={isRailCollapsed() ? item.label : undefined}
                        activeClass={cn('bg-matcha-100 text-matcha-800 font-semibold', props.classNames?.activeItem)}
                        class={cn(itemLayoutClass, 'text-[#435246] hover:bg-matcha-50', props.classNames?.item)}
                      >
                        <SidebarIcon
                          name={item.icon ?? (isRailCollapsed() ? 'circle' : undefined)}
                          class="w-5 h-5 shrink-0"
                        />
                        <span aria-hidden={isRailCollapsed() ? 'true' : undefined} class={labelTransitionClass()}>
                          <span class="truncate flex-1">{item.label}</span>
                          <Show when={item.badge !== undefined}>
                            <span class="px-1.5 py-0.5 text-[10px] font-semibold rounded-full bg-matcha-100 text-matcha-800 shrink-0">
                              {item.badge}
                            </span>
                          </Show>
                        </span>
                      </A>
                    </Show>
                  );
                }}
              </For>
            </div>
          )}
        </For>
      </nav>
    </aside>
  );
}
