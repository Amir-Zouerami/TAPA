import { useSyncExternalStore } from 'react';

function hasMatchMedia(): boolean {
  return typeof window.matchMedia === 'function';
}

/**
 * Subscribes to a CSS media query so layout decisions (e.g. stacking panes, off-canvas sidebar)
 * follow the window size live. Falls back to `false` where matchMedia is unavailable (tests/SSR).
 */
export function useMediaQuery(query: string): boolean {
  const subscribe = (onChange: () => void) => {
    if (!hasMatchMedia()) return () => undefined;

    const mq = window.matchMedia(query);
    mq.addEventListener('change', onChange);

    return () => {
      mq.removeEventListener('change', onChange);
    };
  };

  const getSnapshot = () =>
    hasMatchMedia() ? window.matchMedia(query).matches : false;

  return useSyncExternalStore(subscribe, getSnapshot, () => false);
}
