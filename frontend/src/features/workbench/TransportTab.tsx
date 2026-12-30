import { SwitchRow } from '@/shared/ui/Switch';
import { NumberInput } from '@/shared/ui/NumberInput';
import type { HttpRequest } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { fieldClass } from './styles';
import { MAX_REDIRECTS, MAX_TIMEOUT_MS, MIN_TIMEOUT_MS } from './constants';

type ToggleKey =
  'followRedirects' | 'verifySsl' | 'preferHttp3' | 'autoEncodeUrl';

const TOGGLES: { key: ToggleKey; label: string }[] = [
  { key: 'followRedirects', label: 'Follow Redirects' },
  { key: 'verifySsl', label: 'Verify SSL Certificates' },
  { key: 'preferHttp3', label: 'Prefer HTTP/3 (QUIC)' },
  { key: 'autoEncodeUrl', label: 'Auto-Encode URL & Query Params' },
];

/** Timeout, redirect, TLS and proxy options for a single request. */
export function TransportTab({ request }: { request: HttpRequest }) {
  const updateActiveRequest = useWorkspaceStore((s) => s.updateActiveRequest);

  return (
    <div className="grid grid-cols-1 gap-3 text-xs sm:grid-cols-2">
      <label className="flex flex-col gap-1">
        <span className="text-muted">Timeout (ms)</span>
        <NumberInput
          label="Timeout (ms)"
          min={MIN_TIMEOUT_MS}
          max={MAX_TIMEOUT_MS}
          value={request.timeoutMs}
          onCommit={(timeoutMs) => {
            updateActiveRequest((prev) => ({ ...prev, timeoutMs }));
          }}
          className={fieldClass}
        />
      </label>

      <label className="flex flex-col gap-1">
        <span className="text-muted">Max Redirects</span>
        <NumberInput
          label="Max Redirects"
          min={0}
          max={MAX_REDIRECTS}
          value={request.maxRedirects}
          onCommit={(maxRedirects) => {
            updateActiveRequest((prev) => ({ ...prev, maxRedirects }));
          }}
          className={fieldClass}
        />
      </label>

      <div className="sm:col-span-2">
        {TOGGLES.map(({ key, label }) => (
          <SwitchRow
            key={key}
            label={label}
            checked={Boolean(request[key])}
            onChange={(checked) => {
              updateActiveRequest((prev) => ({ ...prev, [key]: checked }));
            }}
          />
        ))}
      </div>

      <label className="flex flex-col gap-1 sm:col-span-2">
        <span className="text-muted">Proxy URL Override</span>
        <input
          type="text"
          value={request.proxyUrl ?? ''}
          onChange={(e) => {
            updateActiveRequest((prev) => ({
              ...prev,
              proxyUrl: e.target.value,
            }));
          }}
          placeholder="http://127.0.0.1:8888"
          className={fieldClass}
        />
      </label>
    </div>
  );
}
