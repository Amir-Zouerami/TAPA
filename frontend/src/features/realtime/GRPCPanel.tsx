import { useState } from 'react';
import { Play, RefreshCw, TriangleAlert } from 'lucide-react';

import { errorMessage } from '@/shared/lib/errors';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { KeyValueTable } from '@/shared/ui/KeyValueTable';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';
import type {
  KeyValue,
  GRPCMethodInfo,
  GRPCInvokeResult,
} from '@/shared/types/domain';

import { FilePicker } from './FilePicker';
import { GRPC_TIMEOUT_MS } from './constants';
import { createPanelStore } from './panelStore';
import {
  inputClass,
  okTextClass,
  warnBoxClass,
  errorBoxClass,
  dangerTextClass,
  primaryButtonClass,
  secondaryButtonClass,
} from './classes';

const useGrpcDraft = createPanelStore<{
  target: string;
  protoContent: string;
  useTls: boolean;
  insecureTls: boolean;
  methods: GRPCMethodInfo[];
  selectedMethod: string;
  requestJson: string;
  metadata: KeyValue[];
  result: GRPCInvokeResult | null;
}>({
  target: '127.0.0.1:50051',
  protoContent: '',
  useTls: false,
  insecureTls: false,
  methods: [],
  selectedMethod: '',
  requestJson: '{}',
  metadata: [],
  result: null,
});

/**
 * Interactive gRPC Unary client supporting live Server Reflection and
 * in-memory .proto file compilation without requiring external protoc binaries.
 */
export function GRPCPanel() {
  const transport = useWorkspaceStore((s) => s.transport);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const { draft, patch } = useGrpcDraft();

  const [busy, setBusy] = useState(false);

  const {
    target,
    protoContent,
    useTls,
    insecureTls,
    methods,
    selectedMethod,
    requestJson,
    metadata,
    result,
  } = draft;

  const handleDiscover = async () => {
    if (!transport) return;

    setBusy(true);

    try {
      const list = await transport.discoverGrpcServices(
        target,
        protoContent,
        useTls,
        insecureTls,
      );
      const first = list[0];
      const keepPayload =
        requestJson.trim() !== '' && requestJson.trim() !== '{}';

      patch({
        methods: list,
        ...(first && {
          selectedMethod: first.fullMethod,
          requestJson: keepPayload
            ? requestJson
            : first.sampleInputJson || '{}',
        }),
      });

      showToast(`Discovered ${String(list.length)} gRPC methods`, 'success');
    } catch (err) {
      showToast(errorMessage(err, 'gRPC discovery failed'), 'error');
    } finally {
      setBusy(false);
    }
  };

  const handleInvoke = async () => {
    if (!transport || !selectedMethod) return;

    setBusy(true);

    try {
      const res = await transport.invokeGrpcUnary({
        target,
        protoContent,
        serviceMethod: selectedMethod,
        requestJson,
        metadata,
        useTls,
        insecureTls,
        timeoutMs: GRPC_TIMEOUT_MS,
      });

      patch({ result: res });
    } catch (err) {
      showToast(errorMessage(err, 'gRPC invoke failed'), 'error');
    } finally {
      setBusy(false);
    }
  };

  const handleProtoFile = async (file: File) => {
    try {
      patch({ protoContent: await file.text() });
      showToast(`Loaded ${file.name}`, 'info');
    } catch (err) {
      showToast(errorMessage(err, 'Failed to read .proto file'), 'error');
    }
  };

  return (
    <div className="flex flex-1 flex-col gap-3 overflow-y-auto p-4 text-xs">
      <div className="flex flex-wrap items-center gap-2">
        <input
          type="text"
          value={target}
          onChange={(e) => {
            patch({ target: e.target.value });
          }}
          placeholder="127.0.0.1:50051"
          aria-label="gRPC target"
          className={`flex-1 py-2 ${inputClass}`}
        />
        <label className="flex items-center gap-1.5 text-muted">
          <input
            type="checkbox"
            checked={useTls}
            onChange={(e) => {
              patch({ useTls: e.target.checked });
            }}
            className="accent-accent"
          />
          TLS
        </label>
        {useTls && (
          <label className="flex items-center gap-1.5 text-muted">
            <input
              type="checkbox"
              checked={insecureTls}
              onChange={(e) => {
                patch({ insecureTls: e.target.checked });
              }}
              className="accent-accent"
            />
            Insecure
          </label>
        )}
        <FilePicker
          label="Load .proto"
          accept=".proto"
          onFile={(file) => {
            void handleProtoFile(file);
          }}
        />

        <button
          type="button"
          disabled={busy}
          onClick={() => {
            void handleDiscover();
          }}
          className={secondaryButtonClass}
        >
          <RefreshCw className="h-3.5 w-3.5" />
          Discover
        </button>
        <button
          type="button"
          disabled={busy || !selectedMethod}
          onClick={() => {
            void handleInvoke();
          }}
          className={primaryButtonClass}
        >
          <Play className="h-3.5 w-3.5" />
          Invoke RPC
        </button>
      </div>

      {useTls && insecureTls && (
        <div role="alert" className={`flex items-center gap-2 ${warnBoxClass}`}>
          <TriangleAlert className="h-3.5 w-3.5" aria-hidden="true" />
          Certificate verification is disabled. Only use this against servers
          you trust.
        </div>
      )}

      <div className="flex flex-wrap items-center gap-2">
        <span className="text-subtle">Method:</span>
        <CustomSelect
          ariaLabel="RPC method"
          value={selectedMethod}
          options={[
            {
              value: '',
              label:
                methods.length === 0
                  ? 'Click Discover (via Server Reflection or .proto)'
                  : 'Select RPC method',
            },
            ...methods.map((m) => ({
              value: m.fullMethod,
              label: m.fullMethod,
              mono: true,
            })),
          ]}
          onChange={(next) => {
            const found = methods.find((m) => m.fullMethod === next);

            patch({
              selectedMethod: next,
              ...(found?.sampleInputJson && {
                requestJson: found.sampleInputJson,
              }),
            });
          }}
          className="min-w-[260px] flex-1"
          menuMinWidth="300px"
        />
      </div>

      <div className="grid grid-cols-1 gap-3 lg:grid-cols-2">
        <div className="flex flex-col gap-2">
          <span className="font-semibold text-subtle uppercase">
            Optional .proto Schema (Leave empty for Server Reflection)
          </span>
          <textarea
            rows={5}
            aria-label="Optional proto schema"
            value={protoContent}
            onChange={(e) => {
              patch({ protoContent: e.target.value });
            }}
            placeholder='syntax = "proto3"; service Echo { rpc Ping (Req) returns (Resp); }'
            className={`w-full ${inputClass}`}
          />
          <span className="font-semibold text-subtle uppercase">
            Request JSON Payload
          </span>
          <textarea
            rows={6}
            aria-label="Request JSON payload"
            value={requestJson}
            onChange={(e) => {
              patch({ requestJson: e.target.value });
            }}
            className={`w-full ${inputClass}`}
          />
          <span className="font-semibold text-subtle uppercase">
            gRPC Metadata
          </span>
          <KeyValueTable
            rows={metadata}
            onChange={(next) => {
              patch({ metadata: next });
            }}
            keyPlaceholder="Metadata Key"
            emptyLabel="No gRPC metadata headers"
          />
        </div>

        <div className="flex flex-col gap-2 rounded-lg border border-line bg-surface p-3">
          <div className="flex items-center justify-between border-b border-line pb-2 font-mono">
            <span className="font-semibold text-ink">Response</span>
            {result && (
              <div className="flex items-center gap-3">
                <span
                  className={
                    result.statusCode === 'OK' ? okTextClass : dangerTextClass
                  }
                >
                  {result.statusCode}
                </span>
                <span className="text-subtle">
                  {result.durationMs.toFixed(1)} ms
                </span>
              </div>
            )}
          </div>
          {!result ? (
            <div className="p-8 text-center text-subtle">
              Invoke a unary gRPC method to inspect response JSON and metadata.
            </div>
          ) : result.error ? (
            <div className={`p-3 font-mono ${errorBoxClass}`}>
              {result.error}
            </div>
          ) : (
            <div className="flex flex-1 flex-col gap-3 overflow-auto">
              <pre className="overflow-auto font-mono text-ink">
                {result.responseJson}
              </pre>
              {result.responseHeaders.length > 0 && (
                <div className="border-t border-line pt-2">
                  <div className="mb-1 text-[11px] font-semibold text-subtle uppercase">
                    Response Metadata ({result.responseHeaders.length})
                  </div>
                  <div className="flex flex-col gap-0.5 font-mono text-[11px]">
                    {result.responseHeaders.map((h) => (
                      <div key={h.id} className="flex gap-2">
                        <span className="text-muted">{h.key}:</span>
                        <span className="text-ink">{h.value}</span>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
