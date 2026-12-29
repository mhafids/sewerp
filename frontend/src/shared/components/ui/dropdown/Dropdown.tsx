import { createContext, createSignal, onCleanup, onMount, untrack, useContext, type JSX } from 'solid-js';

export interface DropdownRef {
  open: () => void;
  close: () => void;
  toggle: () => void;
}

const DropdownCtx = createContext<{
  isOpen: () => boolean;
  setOpen: (v: boolean) => void;
  setMenuRef: (el: HTMLDivElement | undefined) => void;
  getRootRect: () => DOMRect | undefined;
}>();

export const useDropdown = () => {
  const ctx = useContext(DropdownCtx);
  if (!ctx) throw new Error('Dropdown subcomponents must be used inside <Dropdown>');
  return ctx;
};

export function Dropdown(props: {
  ref?: (r: DropdownRef) => void;
  onOpenChange?: (v: boolean) => void;
  children: JSX.Element;
}) {
  const [isOpen, setIsOpen] = createSignal(false);
  let rootRef!: HTMLDivElement;
  let menuRef: HTMLDivElement | undefined;

  const setOpen = (v: boolean) => {
    setIsOpen(v);
    props.onOpenChange?.(v);
  };

  untrack(() =>
    props.ref?.({
      open: () => setOpen(true),
      close: () => setOpen(false),
      toggle: () => setOpen(!isOpen()),
    })
  );

  onMount(() => {
    const onDocClick = (e: MouseEvent) => {
      const target = e.target as Node;
      if (isOpen() && rootRef && !rootRef.contains(target) && !menuRef?.contains(target)) {
        setOpen(false);
      }
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && isOpen()) {
        setOpen(false);
      }
    };
    document.addEventListener('click', onDocClick);
    document.addEventListener('keydown', onKey);
    onCleanup(() => {
      document.removeEventListener('click', onDocClick);
      document.removeEventListener('keydown', onKey);
    });
  });

  return (
    <DropdownCtx.Provider
      value={{
        isOpen,
        setOpen,
        setMenuRef: (el) => {
          menuRef = el;
        },
        getRootRect: () => rootRef?.getBoundingClientRect(),
      }}
    >
      <div ref={rootRef} class="relative inline-block">
        {props.children}
      </div>
    </DropdownCtx.Provider>
  );
}
