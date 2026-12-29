import { JSX, splitProps } from 'solid-js';
import { clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';

interface InputProps extends JSX.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  helperText?: string;
}

export function Input(props: InputProps) {
  const [local, rest] = splitProps(props, ['label', 'error', 'helperText', 'class', 'id']);
  const generatedId = `input-${Math.random().toString(36).substr(2, 9)}`;
  const id = () => local.id || generatedId;

  return (
    <div class="w-full flex flex-col gap-1.5">
      {local.label && (
        <label for={id()} class="text-sm font-medium text-slate-700">
          {local.label}
        </label>
      )}
      <input
        id={id()}
        {...rest}
        class={twMerge(
          clsx(
            'w-full h-10 px-3 py-2 text-sm bg-white border rounded-lg transition-colors placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-offset-1',
            local.error
              ? 'border-rose-400 focus:border-rose-500 focus:ring-rose-200'
              : 'border-slate-300 focus:border-indigo-600 focus:ring-indigo-100',
            local.class
          )
        )}
      />
      {local.error ? (
        <span class="text-xs text-rose-600 font-medium">{local.error}</span>
      ) : local.helperText ? (
        <span class="text-xs text-slate-500">{local.helperText}</span>
      ) : null}
    </div>
  );
}
