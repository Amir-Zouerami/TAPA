import { Radio } from 'lucide-react';

import { Badge } from '@/shared/ui/Badge';
import { Banner } from '@/shared/ui/Banner';
import { toneText } from '@/shared/ui/toneStyles';
import { EmptyState } from '@/shared/ui/EmptyState';
import type { StreamEvent, StreamSession } from '@/shared/types/domain';

import { VirtualRows } from './VirtualRows';

interface StreamEventLogProps {
  session: StreamSession | null;
  /** Message shown while the log is empty. */
  emptyLabel: string;
  errorPrefix: string;
  /** "direction" shows who sent each frame; "event" shows the event type (SSE). */
  variant?: 'direction' | 'event';
}

const DIRECTION_TONE: Record<StreamEvent['direction'], string> = {
  outgoing: 'bg-warn-soft text-warn-ink',
  incoming: 'bg-ok-soft text-ok-ink',
  system: 'bg-canvas text-subtle',
};

function EventRow({
  event,
  variant,
}: {
  event: StreamEvent;
  variant: 'direction' | 'event';
}) {
  return (
    <div className="flex items-start gap-2 border-b border-line/50 py-1.5">
      {variant === 'direction' && (
        <span
          className={`rounded px-1.5 py-0.5 text-[10px] font-semibold uppercase ${DIRECTION_TONE[event.direction]}`}
        >
          {event.direction}
        </span>
      )}

      {(variant === 'event' || event.eventType) && (
        <Badge variant="tag" className={toneText.info}>
          {event.eventType || 'message'}
        </Badge>
      )}

      <span className="flex-1 break-all text-ink">{event.data}</span>

      <span className="text-[10px] text-subtle">{event.timestamp}</span>
    </div>
  );
}

/**
 * Virtualized, auto-scrolling event log shared by all stream protocols.
 */
export function StreamEventLog({
  session,
  emptyLabel,
  errorPrefix,
  variant = 'direction',
}: StreamEventLogProps) {
  const events = session?.events ?? [];

  return (
    <div className="flex min-h-0 flex-1 flex-col rounded-lg border border-line bg-surface p-3 font-mono text-xs">
      {session?.error && (
        <Banner tone="danger" density="compact" className="mb-2">
          {errorPrefix}: {session.error}
        </Banner>
      )}

      {events.length === 0 ? (
        <EmptyState variant="centeredRow">
          <Radio className="h-4 w-4" aria-hidden="true" />
          {emptyLabel}
        </EmptyState>
      ) : (
        <VirtualRows
          items={events}
          getKey={(ev) => ev.id}
          renderRow={(ev) => <EventRow event={ev} variant={variant} />}
          followTail
          label="Stream events"
        />
      )}
    </div>
  );
}
