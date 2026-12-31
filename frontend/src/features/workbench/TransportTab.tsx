import { FieldLabel } from '@/shared/ui/Field';
import { SwitchRow } from '@/shared/ui/Switch';
import { NumberInput } from '@/shared/ui/NumberInput';
import type { HttpRequest } from '@/shared/types/domain';
import { Input, inputClassName } from '@/shared/ui/Input';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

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
      <FieldLabel variant="stackTight">
        <span className="text-muted">Timeout (ms)</span>
        <NumberInput
          label="Timeout (ms)"
          min={MIN_TIMEOUT_MS}
          max={MAX_TIMEOUT_MS}
          value={request.timeoutMs}
          onCommit={(timeoutMs) => {
            updateActiveRequest((prev) => ({ ...prev, timeoutMs }));
          }}
          className={inputClassName('workbench')}
        />
      </FieldLabel>

      <FieldLabel variant="stackTight">
        <span className="text-muted">Max Redirects</span>
        <NumberInput
          label="Max Redirects"
          min={0}
          max={MAX_REDIRECTS}
          value={request.maxRedirects}
          onCommit={(maxRedirects) => {
            updateActiveRequest((prev) => ({ ...prev, maxRedirects }));
          }}
          className={inputClassName('workbench')}
        />
      </FieldLabel>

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

      <FieldLabel variant="stackTight" className="sm:col-span-2">
        <span className="text-muted">Proxy URL Override</span>
        <Input
          variant="workbench"
          type="text"
          value={request.proxyUrl ?? ''}
          onChange={(e) => {
            updateActiveRequest((prev) => ({
              ...prev,
              proxyUrl: e.target.value,
            }));
          }}
          placeholder="http://127.0.0.1:8888"
        />
      </FieldLabel>
    </div>
  );
}
