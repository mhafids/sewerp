import { createSignal, onCleanup, onMount } from 'solid-js';

export function useChartContainer(explicitWidth?: () => number | undefined, fallbackWidth = 480) {
  const [measuredWidth, setMeasuredWidth] = createSignal<number>(explicitWidth?.() ?? fallbackWidth);
  let containerRef: HTMLDivElement | undefined;

  const setRef = (el: HTMLDivElement) => {
    containerRef = el;
  };

  onMount(() => {
    if (!containerRef || typeof ResizeObserver === 'undefined') return;
    const update = () => {
      const w = explicitWidth?.();
      if (typeof w === 'number' && w > 0) {
        setMeasuredWidth(w);
        return;
      }
      const rect = containerRef?.getBoundingClientRect();
      if (rect && rect.width > 0) {
        setMeasuredWidth(Math.floor(rect.width));
      }
    };
    update();
    const observer = new ResizeObserver(update);
    observer.observe(containerRef);
    onCleanup(() => observer.disconnect());
  });

  const width = () => explicitWidth?.() ?? measuredWidth();

  return { setRef, width };
}
