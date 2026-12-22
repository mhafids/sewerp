import { For } from 'solid-js';
import { clsx } from 'clsx';

export interface TabItem {
  id: string;
  label: string;
  count?: number;
}

interface TabsProps {
  tabs: TabItem[];
  activeTab: string;
  onChange: (id: string) => void;
  class?: string;
}

export function Tabs(props: TabsProps) {
  return (
    <div class={clsx('flex items-center gap-1 overflow-x-auto border-b border-slate-200 pb-px scrollbar-none', props.class)}>
      <For each={props.tabs}>
        {(tab) => {
          const isActive = () => props.activeTab === tab.id;
          return (
            <button
              type="button"
              onClick={() => props.onChange(tab.id)}
              class={clsx(
                'flex items-center gap-2 px-3.5 py-2 text-sm font-medium border-b-2 transition-all whitespace-nowrap',
                isActive()
                  ? 'border-indigo-600 text-indigo-600'
                  : 'border-transparent text-slate-500 hover:text-slate-700 hover:border-slate-300'
              )}
            >
              <span>{tab.label}</span>
              {tab.count !== undefined && (
                <span
                  class={clsx(
                    'px-2 py-0.5 text-xs rounded-full font-semibold',
                    isActive()
                      ? 'bg-indigo-100 text-indigo-700'
                      : 'bg-slate-100 text-slate-600'
                  )}
                >
                  {tab.count}
                </span>
              )}
            </button>
          );
        }}
      </For>
    </div>
  );
}
