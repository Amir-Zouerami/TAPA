import { it, expect, describe } from 'vitest';

import { buildClientSnippets } from './agentSnippets';

describe('buildClientSnippets', () => {
  it('points HTTP clients at the loopback port with the bearer token', () => {
    const snippets = buildClientSnippets('http', {
      port: 18741,
      token: 'abc123',
    });

    expect(snippets.map((s) => s.id)).toEqual([
      'claude-code',
      'cursor',
      'vscode',
    ]);

    for (const s of snippets) {
      expect(s.text).toContain('http://127.0.0.1:18741/mcp');
      expect(s.text).toContain('Bearer abc123');
    }

    const cursor = JSON.parse(snippets[1]?.text ?? '{}') as {
      mcpServers: { tapa: { url: string; headers: Record<string, string> } };
    };
    expect(cursor.mcpServers.tapa.headers.Authorization).toBe('Bearer abc123');
  });

  it('offers no HTTP snippets while the HTTP server is off', () => {
    expect(buildClientSnippets('http', null)).toEqual([]);
  });

  it('starts tapa-cli for stdio clients, whatever the HTTP setting is', () => {
    const snippets = buildClientSnippets('stdio', null);

    expect(snippets.map((s) => s.id)).toEqual([
      'claude',
      'claude-code',
      'cursor',
      'vscode',
    ]);

    for (const s of snippets) {
      expect(s.text).toContain('tapa-cli');
      expect(s.text).toContain('mcp');
    }
  });
});
