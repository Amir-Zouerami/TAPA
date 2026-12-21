import { it, vi, expect, describe } from 'vitest';

import type { KeyValue, StreamSession } from '@/shared/types/domain';

import { isNearBottom } from './scroll';
import { startPolling } from './polling';
import { scrubCapturedHeaders } from './scrub';
import { captureTabId, resolveCollectionId } from './proxyState';
import {
  markLost,
  applyDelta,
  applyPolled,
  sessionChanged,
  MAX_SESSION_EVENTS,
} from './sessionState';

function session(over: Partial<StreamSession> = {}): StreamSession {
  return {
    id: 's1',
    protocol: 'mqtt',
    url: 'mqtt://x',
    connected: true,
    eventCount: 0,
    startedAt: '',
    events: [],
    ...over,
  };
}

describe('sessionState', () => {
  it('detects changes', () => {
    expect(sessionChanged(session(), session())).toBe(false);
    expect(sessionChanged(session(), session({ eventCount: 1 }))).toBe(true);
  });

  it('ignores replies for replaced sessions and unchanged ticks', () => {
    const map = { mqtt: session() };

    expect(applyPolled(map, session({ id: 'other' }))).toBe(map);
    expect(applyPolled(map, session())).toBe(map);
    expect(applyPolled(map, session({ eventCount: 2 })).mqtt?.eventCount).toBe(
      2,
    );
  });

  it('marks lost sessions disconnected', () => {
    const next = markLost({ mqtt: session() }, 'mqtt', 's1', 'gone');

    expect(next.mqtt?.connected).toBe(false);
    expect(next.mqtt?.error).toBe('gone');
  });
});

describe('proxy helpers', () => {
  it('uses full ids for tabs', () => {
    expect(captureTabId('cap-abcd1234')).toBe('req-cap-abcd1234');
  });

  it('falls back when the chosen collection vanished', () => {
    expect(resolveCollectionId([{ id: 'a' }], 'b')).toBe('a');
    expect(resolveCollectionId([], 'b')).toBe('col-starter');
  });

  it('redacts credential headers only', () => {
    const headers: KeyValue[] = [
      { id: '1', key: 'Authorization', value: 'Bearer x', enabled: true },
      { id: '2', key: 'Accept', value: 'json', enabled: true },
    ];
    const out = scrubCapturedHeaders(headers);

    expect(out[0]?.value).toBe('{{redacted}}');
    expect(out[1]?.value).toBe('json');
  });
});

describe('scroll', () => {
  it('detects tail following', () => {
    expect(isNearBottom(900, 100, 1000)).toBe(true);
    expect(isNearBottom(0, 100, 1000)).toBe(false);
  });
});

describe('startPolling', () => {
  it('gives up after repeated failures', async () => {
    vi.useFakeTimers();

    const onGiveUp = vi.fn();

    startPolling({
      intervalMs: 10,
      fetch: () => Promise.reject(new Error('x')),
      onValue: vi.fn(),
      onGiveUp,
      maxFailures: 2,
    });

    await vi.advanceTimersByTimeAsync(100);

    expect(onGiveUp).toHaveBeenCalledTimes(1);

    vi.useRealTimers();
  });
});

describe('applyDelta', () => {
  const ev = (n: number) => ({
    id: `e${String(n)}`,
    sessionId: 's1',
    protocol: 'mqtt' as const,
    direction: 'incoming' as const,
    data: `m${String(n)}`,
    timestamp: '',
  });
  const upTo = (count: number, overrides = {}) =>
    session({
      eventCount: count,
      events: Array.from({ length: count }, (_, i) => ev(i + 1)),
      ...overrides,
    });
  const delta = (from: number, to: number, overrides = {}) =>
    session({
      eventCount: to,
      events: Array.from({ length: to - from }, (_, i) => ev(from + i + 1)),
      ...overrides,
    });

  it('appends only the new events', () => {
    const map = { mqtt: upTo(2) };
    const next = applyDelta(map, delta(2, 4));

    expect(next.mqtt?.events.map((e) => e.id)).toEqual([
      'e1',
      'e2',
      'e3',
      'e4',
    ]);
    expect(next.mqtt?.eventCount).toBe(4);
  });

  it('keeps the same state when nothing happened', () => {
    const map = { mqtt: upTo(2) };

    expect(applyDelta(map, delta(2, 2))).toBe(map);
  });

  it('does not duplicate events a fuller snapshot already delivered', () => {
    const map = { mqtt: upTo(4) };
    const next = applyDelta(map, delta(2, 5));

    expect(next.mqtt?.events.map((e) => e.id)).toEqual([
      'e1',
      'e2',
      'e3',
      'e4',
      'e5',
    ]);
  });

  it('ignores a reply older than the held state or for another session', () => {
    const map = { mqtt: upTo(4) };

    expect(applyDelta(map, delta(1, 3))).toBe(map);
    expect(applyDelta(map, delta(4, 5, { id: 'other' }))).toBe(map);
  });

  it('applies a connection change even without new events', () => {
    const map = { mqtt: upTo(2) };
    const next = applyDelta(
      map,
      delta(2, 2, { connected: false, error: 'closed' }),
    );

    expect(next.mqtt?.connected).toBe(false);
    expect(next.mqtt?.error).toBe('closed');
  });

  it('caps the merged log like the backend does', () => {
    const map = { mqtt: upTo(MAX_SESSION_EVENTS) };
    const next = applyDelta(
      map,
      delta(MAX_SESSION_EVENTS, MAX_SESSION_EVENTS + 3),
    );

    expect(next.mqtt?.events).toHaveLength(MAX_SESSION_EVENTS);
    expect(next.mqtt?.events.at(-1)?.id).toBe(
      `e${String(MAX_SESSION_EVENTS + 3)}`,
    );
  });
});
