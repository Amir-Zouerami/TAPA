export type SnippetMode = 'http' | 'stdio';

export interface HttpEndpoint {
  port: number;
  token: string;
}

export interface ClientSnippet {
  id: string;
  label: string;
  text: string;
}

const json = (value: unknown): string => JSON.stringify(value, null, 2);

function stdioSnippets(): ClientSnippet[] {
  return [
    {
      id: 'claude',
      label: 'Claude Desktop',
      text: json({
        mcpServers: {
          tapa: { command: 'tapa-cli', args: ['mcp', '--client', 'claude'] },
        },
      }),
    },
    {
      id: 'claude-code',
      label: 'Claude Code',
      text: 'claude mcp add tapa -- tapa-cli mcp --client claude-code',
    },
    {
      id: 'cursor',
      label: 'Cursor',
      text: json({
        mcpServers: {
          tapa: { command: 'tapa-cli', args: ['mcp', '--client', 'cursor'] },
        },
      }),
    },
    {
      id: 'vscode',
      label: 'VS Code',
      text: json({
        servers: {
          tapa: {
            type: 'stdio',
            command: 'tapa-cli',
            args: ['mcp', '--client', 'vscode'],
          },
        },
      }),
    },
  ];
}

function httpSnippets({ port, token }: HttpEndpoint): ClientSnippet[] {
  const url = `http://127.0.0.1:${String(port)}/mcp`;
  const headers = (client: string) => ({
    Authorization: `Bearer ${token}`,
    'X-TAPA-Client': client,
  });

  return [
    {
      id: 'claude-code',
      label: 'Claude Code',
      text:
        `claude mcp add --transport http tapa ${url} ` +
        `--header "Authorization: Bearer ${token}" ` +
        '--header "X-TAPA-Client: claude-code"',
    },
    {
      id: 'cursor',
      label: 'Cursor',
      text: json({
        mcpServers: { tapa: { url, headers: headers('cursor') } },
      }),
    },
    {
      id: 'vscode',
      label: 'VS Code',
      text: json({
        servers: {
          tapa: { type: 'http', url, headers: headers('vscode') },
        },
      }),
    },
  ];
}

/**
 * Connection snippets for MCP clients. `http` talks to the running TAPA window on loopback; `stdio`
 * starts the `tapa-cli` companion, which works with or without the window open.
 */
export function buildClientSnippets(
  mode: SnippetMode,
  http: HttpEndpoint | null,
): ClientSnippet[] {
  if (mode === 'http') return http ? httpSnippets(http) : [];

  return stdioSnippets();
}
