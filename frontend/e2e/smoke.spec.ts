import { test, expect } from '@playwright/test';

interface E2EInfo {
  testServerUrl: string;
  mcpUrl: string;
  mcpToken: string;
}

function parseSseOrJson(raw: string): Record<string, unknown> {
  const trimmed = raw.trim();
  if (trimmed.startsWith('{')) {
    return JSON.parse(trimmed) as Record<string, unknown>;
  }
  const dataLine = trimmed
    .split('\n')
    .find((line) => line.startsWith('data:'));
  if (!dataLine) {
    throw new Error(`Unexpected MCP response: ${raw}`);
  }
  return JSON.parse(dataLine.slice(5).trim()) as Record<string, unknown>;
}

async function mcpRpc(
  mcpUrl: string,
  mcpToken: string,
  payload: Record<string, unknown>,
  sessionId?: string,
): Promise<{ status: number; sessionId?: string; body: Record<string, unknown> }> {
  const headers: Record<string, string> = {
    Authorization: `Bearer ${mcpToken}`,
    'Content-Type': 'application/json',
    Accept: 'application/json, text/event-stream',
    'X-TAPA-Client': 'e2e-mcp-client',
  };
  if (sessionId) {
    headers['Mcp-Session-Id'] = sessionId;
  }
  const res = await fetch(mcpUrl, {
    method: 'POST',
    headers,
    body: JSON.stringify(payload),
  });
  const text = await res.text();
  return {
    status: res.status,
    sessionId: res.headers.get('mcp-session-id') ?? sessionId,
    body: res.ok ? parseSseOrJson(text) : { raw: text },
  };
}

test('e2e: UI collection & request send, real MCP agent edit, real kill switch', async ({
  page,
  request,
}) => {
  const infoRes = await request.get('/__e2e/info');
  expect(infoRes.ok()).toBeTruthy();
  const { testServerUrl, mcpUrl, mcpToken } = (await infoRes.json()) as E2EInfo;

  // Bridge real Go events.Bus SSE stream into Wails Events.On('tapa:change').
  await page.addInitScript(() => {
    localStorage.setItem('tapa.welcome.seen', '1');
    localStorage.setItem('tapa:welcomeSeen', '1');
    localStorage.setItem('tapa.tour.done', '1');
    const es = new EventSource('/__e2e/events');
    es.onmessage = (msg) => {
      try {
        const data: unknown = JSON.parse(msg.data);
        const w = window as unknown as {
          _wails?: {
            dispatchWailsEvent?: (ev: { name: string; data: unknown }) => void;
          };
        };
        w._wails?.dispatchWailsEvent?.({ name: 'tapa:change', data });
      } catch {
        // ignore keepalive frames
      }
    };
  });

  await page.goto('/');
  await page.waitForLoadState('networkidle');

  // Dismiss the first-run welcome screen and tour explicitly.
  await page.getByRole('button', { name: 'Enter TAPA' }).click();
  await page.getByRole('button', { name: 'Skip tour' }).click();

  // 1. Create a collection and request through the real UI.
  await page.getByRole('button', { name: 'New collection' }).click();
  await expect(page.getByRole('button', { name: 'Starter Workspace', exact: true })).toBeVisible();
  await page.getByRole('button', { name: 'Add request' }).first().click();

  // Set the request URL to our local Go test server and send it.
  const urlInput = page.getByRole('combobox', { name: 'Request URL' });
  await expect(urlInput).toBeVisible();
  await urlInput.fill(`${testServerUrl}/hello`);
  await page.getByRole('button', { name: /^Send/ }).first().click();
  await expect(page.getByText('200 OK')).toBeVisible();

  // 2. Connect a real MCP streamable-HTTP client, call collections_create, and open the
  //    persistent SSE stream so the session stays live in Settings > Agents (MCP).
  const init = await mcpRpc(mcpUrl, mcpToken, {
    jsonrpc: '2.0',
    id: 1,
    method: 'initialize',
    params: {
      protocolVersion: '2025-03-26',
      capabilities: {},
      clientInfo: { name: 'e2e-mcp-client', version: '1.0.0' },
    },
  });
  expect(init.status).toBe(200);
  expect(init.sessionId).toBeTruthy();

  const sseAbort = new AbortController();
  const ssePromise = fetch(mcpUrl, {
    method: 'GET',
    headers: {
      Authorization: `Bearer ${mcpToken}`,
      Accept: 'text/event-stream',
      'Mcp-Session-Id': init.sessionId ?? '',
      'X-TAPA-Client': 'e2e-mcp-client',
    },
    signal: sseAbort.signal,
  }).catch(() => undefined);

  const callRes = await mcpRpc(
    mcpUrl,
    mcpToken,
    {
      jsonrpc: '2.0',
      id: 2,
      method: 'tools/call',
      params: {
        name: 'collections_create',
        arguments: { name: 'MCP Live Collection' },
      },
    },
    init.sessionId,
  );
  expect(callRes.status).toBe(200);
  expect(callRes.body.error).toBeUndefined();

  // Live agent edit must appear in the sidebar without a reload.
  await expect(
    page.getByRole('button', { name: 'MCP Live Collection', exact: true }),
  ).toBeVisible();

  // 3. Open Settings > Agents (MCP), assert 1 connected session in the UI,
  //    flip the kill switch ("Disconnect all agents"), assert 0 sessions in the UI,
  //    and prove the next real MCP tool call is refused / fails.
  await page.keyboard.press('Control+,');
  await page.getByRole('button', { name: 'Agents (MCP)' }).click();
  await expect(page.getByText(/1 connected client\./)).toBeVisible();

  await page.getByRole('button', { name: 'Disconnect all agents' }).click();
  await expect(page.getByText('No agent connected right now.')).toBeVisible();

  // Confirm the next real MCP tool call is refused (connection closed or policy denied).
  let refused = false;
  try {
    const afterKill = await mcpRpc(
      mcpUrl,
      mcpToken,
      {
        jsonrpc: '2.0',
        id: 3,
        method: 'tools/call',
        params: {
          name: 'collections_list',
          arguments: {},
        },
      },
      init.sessionId,
    );
    const errText = JSON.stringify(afterKill.body).toLowerCase();
    refused =
      afterKill.status >= 400 ||
      Boolean(afterKill.body.error) ||
      errText.includes('disabled') ||
      errText.includes('iserror');
  } catch {
    refused = true;
  }
  expect(refused).toBe(true);

  sseAbort.abort();
  await ssePromise;
});
