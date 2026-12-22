# Input & Form Controls (`input/`)

## Daftar Isi
- [TextInput](./TextInput.md) — Text, Password (eye toggle), Number, Email, Tel, prefix/suffix slots
- [Select](./Select.md) — Native mobile-friendly `<select>`
- [Textarea](./Textarea.md) — Multiline input + char counter
- [SearchInput](./SearchInput.md) — Search bar `h-11 md:h-10` + debounce + clear
- [NumberStepper](./NumberStepper.md) — `48px` `[-]`/`[+]` + preset chips (`+1`, `+5`, `+10`)
- [Checkbox](./Checkbox.md) — Accessible `44px` touch target
- [RadioGroup](./RadioGroup.md) — Radio / segmented pill selector

## Global Input Rules
1. **MUST** set `text-base md:text-sm` (`16px` minimum di mobile) pada `<input>` dan `<select>` untuk mencegah auto-zoom iOS Safari.
2. **MUST** pakai `h-12 md:h-10 px-4 md:px-3.5 rounded-xl md:rounded-lg border-matcha-200 focus:ring-2 focus:ring-matcha-500`.
3. **MUST** gunakan `onInput={(e) => ...}` untuk update reaktif per keystroke.
4. **MUST** dukung prop `error?: string` untuk binding RFC 7807 `invalid_params`.
