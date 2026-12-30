import { useState, useEffect, useCallback } from 'react';

export const SIDEBAR_MIN = 220;
export const SIDEBAR_MAX = 560;
export const SIDEBAR_DEFAULT = 268;
const STORAGE_KEY = 'tapa:sidebarWidth';

function clamp(width: number): number {
  return Math.min(SIDEBAR_MAX, Math.max(SIDEBAR_MIN, Math.round(width)));
}

function readStored(): number {
  try {
    const raw = Number(localStorage.getItem(STORAGE_KEY));
    return Number.isFinite(raw) && raw > 0 ? clamp(raw) : SIDEBAR_DEFAULT;
  } catch {
    return SIDEBAR_DEFAULT;
  }
}

/** The sidebar's width: draggable, remembered between launches, kept within sane limits. */
export function useSidebarWidth() {
  const [width, setWidthState] = useState(readStored);

  const setWidth = useCallback((next: number) => {
    setWidthState(clamp(next));
  }, []);

  useEffect(() => {
    try {
      localStorage.setItem(STORAGE_KEY, String(width));
    } catch {
      // A full or blocked store only means the width is not remembered.
    }
  }, [width]);

  return {
    width,
    setWidth,
    reset: () => {
      setWidthState(SIDEBAR_DEFAULT);
    },
  };
}
