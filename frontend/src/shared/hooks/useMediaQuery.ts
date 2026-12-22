import { createSignal, onCleanup } from 'solid-js';

export function useMediaQuery(query: string) {
  const mql = window.matchMedia ? window.matchMedia(query) : null;
  const [matches, setMatches] = createSignal(mql ? mql.matches : false);

  if (mql) {
    const handler = (e: MediaQueryListEvent) => setMatches(e.matches);
    mql.addEventListener('change', handler);
    onCleanup(() => mql.removeEventListener('change', handler));
  }

  return matches;
}

export function useIsDesktop() {
  return useMediaQuery('(min-width: 1024px)');
}

export function useIsMobile() {
  return useMediaQuery('(max-width: 768px)');
}
