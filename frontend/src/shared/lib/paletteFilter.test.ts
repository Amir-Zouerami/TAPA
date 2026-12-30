import { it, expect, describe } from 'vitest';

import { SETTINGS_PAGES } from './settingsPages';
import { paletteScore, PALETTE_ID_SEPARATOR as SEP } from './paletteFilter';

const settingsHits = (query: string) =>
  SETTINGS_PAGES.filter(
    (p) =>
      paletteScore(`Settings ${p.label}${SEP}${p.id}`, query, [
        `preferences ${p.keywords}`,
        p.description,
      ]) > 0,
  ).map((p) => p.id);

describe('paletteScore', () => {
  it('shows everything for an empty search', () => {
    expect(paletteScore('Anything', '')).toBe(1);
  });

  it('matches word starts, not scattered letters', () => {
    expect(settingsHits('about')).toEqual(['help']);
    expect(paletteScore('Replay Welcome Tour', 'about', ['help tutorial', ''])).toBe(0);
  });

  it('needs every typed word to match', () => {
    expect(paletteScore('Go to Collections', 'go coll')).toBeGreaterThan(0);
    expect(paletteScore('Go to Collections', 'go zebra')).toBe(0);
  });

  it('ranks the label above keywords above the description', () => {
    const label = paletteScore('Proxy', 'proxy', ['', '']);
    const keyword = paletteScore('Requests', 'proxy', ['proxy tls', '']);
    const description = paletteScore('Requests', 'proxy', ['', 'proxy and more']);
    expect(label).toBeGreaterThan(keyword);
    expect(keyword).toBeGreaterThan(description);
    expect(description).toBeGreaterThan(0);
  });

  it('finds a page by what it holds', () => {
    expect(settingsHits('proxy')).toContain('requests');
    expect(settingsHits('update')).toEqual(['help']);
    expect(settingsHits('mcp')).toEqual(['agents']);
  });

  it('ignores the unique id suffix', () => {
    expect(paletteScore(`Send${SEP}abc-123`, 'abc')).toBe(0);
  });
});
