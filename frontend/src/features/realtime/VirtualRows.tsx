'use no memo';

import { useVirtualizer } from '@tanstack/react-virtual';
import { useRef, useEffect, type ReactNode } from 'react';

import { isNearBottom } from './scroll';

interface VirtualRowsProps<T> {
  items: T[];
  getKey: (item: T) => string;
  renderRow: (item: T) => ReactNode;
  estimateSize?: number;
  /** Keeps the newest row in view while the user has not scrolled away. */
  followTail?: boolean;
  label: string;
}

/**
 * Windowed list with measured row heights, so multi-hundred-row logs stay
 * cheap to render. Opts out of React Compiler because the TanStack virtualizer
 * returns functions that must not be memoized.
 */
export function VirtualRows<T>({
  items,
  getKey,
  renderRow,
  estimateSize = 30,
  followTail = false,
  label,
}: VirtualRowsProps<T>) {
  const parentRef = useRef<HTMLDivElement>(null);
  const stickRef = useRef(true);

  const virtualizer = useVirtualizer({
    count: items.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => estimateSize,
    overscan: 8,
    getItemKey: (index) => {
      const item = items[index];

      return item === undefined ? index : getKey(item);
    },
  });

  useEffect(() => {
    if (followTail && stickRef.current && items.length > 0) {
      virtualizer.scrollToIndex(items.length - 1, { align: 'end' });
    }
  }, [followTail, items.length, virtualizer]);

  return (
    <div
      ref={parentRef}
      role="log"
      aria-live="polite"
      aria-label={label}
      onScroll={(e) => {
        const el = e.currentTarget;

        stickRef.current = isNearBottom(
          el.scrollTop,
          el.clientHeight,
          el.scrollHeight,
        );
      }}
      className="min-h-0 flex-1 overflow-y-auto"
    >
      <div
        className="relative w-full"
        style={{ height: virtualizer.getTotalSize() }}
      >
        {virtualizer.getVirtualItems().map((row) => {
          const item = items[row.index];

          if (item === undefined) return null;

          return (
            <div
              key={row.key}
              ref={virtualizer.measureElement}
              data-index={row.index}
              className="absolute top-0 left-0 w-full"
              style={{ transform: `translateY(${String(row.start)}px)` }}
            >
              {renderRow(item)}
            </div>
          );
        })}
      </div>
    </div>
  );
}
