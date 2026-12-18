import { useRef, useMemo } from 'react';
import { useVirtualizer } from '@tanstack/react-virtual';

import {
  RAW_ROW_MIN_PX,
  RAW_ROW_LINE_HEIGHT,
  RAW_VIRTUALIZE_OVERSCAN,
  RAW_VIRTUALIZE_MIN_LINES,
  RAW_VIRTUALIZE_MIN_CHARS,
} from './constants';

/**
 * Raw text view that virtualizes large bodies. Row height is derived from one
 * constant and applied as an explicit height and line-height, so rows can
 * never drift from what the virtualizer assumes.
 */
export function VirtualizedRawText({
  text,
  fontSize,
}: {
  text: string;
  fontSize: number;
}) {
  // TanStack Virtual returns unmemoizable functions; opt out of the compiler on purpose.
  'use no memo';

  const containerRef = useRef<HTMLDivElement>(null);
  const lines = useMemo(() => text.split('\n'), [text]);
  const rowHeight = Math.max(
    RAW_ROW_MIN_PX,
    Math.round(fontSize * RAW_ROW_LINE_HEIGHT),
  );

  const virtualizer = useVirtualizer({
    count: lines.length,
    getScrollElement: () => containerRef.current,
    estimateSize: () => rowHeight,
    overscan: RAW_VIRTUALIZE_OVERSCAN,
  });

  if (
    lines.length < RAW_VIRTUALIZE_MIN_LINES &&
    text.length < RAW_VIRTUALIZE_MIN_CHARS
  ) {
    return (
      <pre
        className="font-mono break-all whitespace-pre-wrap text-ink"
        style={{ fontSize }}
      >
        {text}
      </pre>
    );
  }

  return (
    <div
      ref={containerRef}
      className="h-full min-h-[240px] overflow-auto font-mono text-ink"
      style={{ fontSize }}
    >
      <div
        style={{
          height: `${String(virtualizer.getTotalSize())}px`,
          width: '100%',
          position: 'relative',
        }}
      >
        {virtualizer.getVirtualItems().map((vRow) => (
          <div
            key={vRow.index}
            style={{
              position: 'absolute',
              top: 0,
              left: 0,
              width: '100%',
              height: rowHeight,
              lineHeight: `${String(rowHeight)}px`,
              transform: `translateY(${String(vRow.start)}px)`,
            }}
            className="font-mono whitespace-pre"
          >
            {lines[vRow.index] ?? ''}
          </div>
        ))}
      </div>
    </div>
  );
}
