import { it, expect, describe } from 'vitest';

import type { HistoryEntry } from '@/shared/types/domain';

import {
  statusTone,
  filterHistory,
  statusClassOf,
  hasActiveFilters,
  NO_HISTORY_FILTERS,
  formatRelativeTime,
  matchesHistoryQuery,
} from './historyFormat';

const entry = {
  id: '1',
  method: 'GET',
  url: '{{base}}/users',
  resolvedUrl: 'https://api.test/users',
  statusCode: 200,
} as HistoryEntry;

describe('historyFormat', () => {
  it('searches the resolved URL too', () => {
    expect(matchesHistoryQuery(entry, 'api.test')).toBe(true);
    expect(matchesHistoryQuery(entry, '{{base}}')).toBe(true);
    expect(matchesHistoryQuery(entry, 'nope')).toBe(false);
  });

  it('classifies status codes', () => {
    expect(statusTone(0)).toBe('error');
    expect(statusTone(204)).toBe('ok');
    expect(statusTone(302)).toBe('neutral');
    expect(statusTone(404)).toBe('error');
  });

  it('formats relative time', () => {
    const now = Date.parse('2026-01-01T12:00:00Z');

    expect(formatRelativeTime('2026-01-01T11:55:00Z', now)).toBe('5 min ago');
    expect(formatRelativeTime('2026-01-01T09:00:00Z', now)).toBe('3 h ago');
    expect(formatRelativeTime('garbage', now)).toBe('garbage');
  });
});

describe('history filters', () => {
  const mk = (over: Partial<HistoryEntry>) => ({ ...entry, ...over });
  const entries = [
    mk({ id: 'a', method: 'GET', statusCode: 200 }),
    mk({ id: 'b', method: 'POST', statusCode: 201, pinned: true }),
    mk({ id: 'c', method: 'GET', statusCode: 404 }),
    mk({ id: 'd', method: 'DELETE', statusCode: 503 }),
    mk({ id: 'e', method: 'GET', statusCode: 0 }),
  ];
  const ids = (f: Partial<typeof NO_HISTORY_FILTERS>) =>
    filterHistory(entries, { ...NO_HISTORY_FILTERS, ...f }).map((e) => e.id);

  it('classifies status codes, treating 0 as a failed request', () => {
    expect(statusClassOf(204)).toBe('success');
    expect(statusClassOf(301)).toBe('redirect');
    expect(statusClassOf(404)).toBe('client');
    expect(statusClassOf(500)).toBe('server');
    expect(statusClassOf(0)).toBe('failed');
  });

  it('filters by method, status class and pinned state, combined', () => {
    expect(ids({})).toEqual(['a', 'b', 'c', 'd', 'e']);
    expect(ids({ method: 'GET' })).toEqual(['a', 'c', 'e']);
    expect(ids({ statusClass: 'client' })).toEqual(['c']);
    expect(ids({ statusClass: 'failed' })).toEqual(['e']);
    expect(ids({ pinnedOnly: true })).toEqual(['b']);
    expect(ids({ method: 'GET', statusClass: 'success' })).toEqual(['a']);
    expect(ids({ method: 'POST', statusClass: 'client' })).toEqual([]);
  });

  it('reports whether any filter is active', () => {
    expect(hasActiveFilters(NO_HISTORY_FILTERS)).toBe(false);
    expect(hasActiveFilters({ ...NO_HISTORY_FILTERS, query: '  ' })).toBe(
      false,
    );
    expect(hasActiveFilters({ ...NO_HISTORY_FILTERS, pinnedOnly: true })).toBe(
      true,
    );
  });
});
