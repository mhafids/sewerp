# TextInput (`input/TextInput.tsx`)

## Daftar Isi
- [1. Overview](#1-overview) | [2. Rule & Design](#2-rule--design) | [3. API Reference](#3-api-reference) | [4. Implementation & Consumption](#4-implementation--consumption) | [5. Test Scenarios](#5-test-scenarios)

## 1. Overview
Input teks/password/angka/email/tel yang customizable dengan `prefix`, `suffix`, eye-toggle password, `error`, `hint`, dan `ref.focus()`.

## 2. Rule & Design
- **MUST**: `h-12 md:h-10 text-base md:text-sm` (mencegah iOS auto-zoom).
- **MUST**: `aria-invalid={!!props.error}` saat ada error.

## 3. API Reference
| Prop / Method | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `label` | `string` | — | Label field |
| `error` | `string` | — | Pesan error RFC 7807 |
| `hint` | `string` | — | Teks bantuan |
| `prefix` / `suffix` | `JSX.Element` | — | Slot kiri/kanan |
| `classNames` | `{ root?: string; input?: string; label?: string; error?: string }` | — | Custom class per slot |
| `onInput` | `(e: InputEvent & { currentTarget: HTMLInputElement }) => void` | — | Keystroke handler |

## 4. Implementation & Consumption
```tsx
import { createSignal, splitProps, Show, type JSX } from 'solid-js';
import { Eye, EyeOff } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface TextInputProps extends JSX.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  hint?: string;
  prefix?: JSX.Element;
  suffix?: JSX.Element;
  classNames?: { root?: string; input?: string; label?: string; error?: string };
}

export function TextInput(props: TextInputProps) {
  const [local, rest] = splitProps(props, ['label', 'error', 'hint', 'prefix', 'suffix', 'type', 'class', 'classNames']);
  const [showPwd, setShowPwd] = createSignal(false);
  const inputType = () => (local.type === 'password' && showPwd() ? 'text' : local.type ?? 'text');

  return (
    <div class={cn('space-y-1.5 min-w-0', local.class, local.classNames?.root)}>
      <Show when={local.label}><label class={cn('block text-sm font-medium text-[#435246]', local.classNames?.label)}>{local.label}</label></Show>
      <div class={cn('flex items-center h-12 md:h-10 px-3.5 rounded-xl md:rounded-lg border bg-white/90 focus-within:ring-2 focus-within:ring-matcha-500', local.error ? 'border-rose-500' : 'border-matcha-200')}>
        <Show when={local.prefix}><span class="mr-2 shrink-0 text-[#5F6F62]">{local.prefix}</span></Show>
        <input {...rest} type={inputType()} aria-invalid={local.error ? 'true' : undefined} class={cn('w-full min-w-0 bg-transparent text-base md:text-sm text-[#131B14] focus:outline-none', local.classNames?.input)} />
        <Show when={local.type === 'password'}>
          <button type="button" onClick={() => setShowPwd((v) => !v)} aria-label="Tampilkan sandi" class="ml-2 text-[#5F6F62]">
            <Show when={showPwd()} fallback={<Eye class="w-4 h-4" />}><EyeOff class="w-4 h-4" /></Show>
          </button>
        </Show>
        <Show when={local.suffix}><span class="ml-2 shrink-0">{local.suffix}</span></Show>
      </div>
      <Show when={local.error}><p class={cn('text-xs font-medium text-rose-600', local.classNames?.error)}>{local.error}</p></Show>
      <Show when={!local.error && local.hint}><p class="text-xs text-[#5F6F62]">{local.hint}</p></Show>
    </div>
  );
}
```
```tsx
<TextInput label="Password" type="password" value={pwd()} onInput={(e) => setPwd(e.currentTarget.value)} error={fieldErrors().password} />
```

## 5. Test Scenarios
| Scenario ID | Tipe | Viewport | When | Expected Result (Then) |
| :--- | :--- | :--- | :--- | :--- |
| `TS-INP-TXT-POS-01` | Positive | `360x800` | Render `TextInput` | `font-size >= 16px`, `height >= 48px`, `scrollWidth <= clientWidth`. |
| `TS-INP-TXT-NEG-01` | Negative | `360x800` | Set `error="Wajib diisi"` | Border berubah `border-rose-500`, `aria-invalid="true"`, pesan error tampil. |
