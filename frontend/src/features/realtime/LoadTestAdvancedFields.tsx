import { FieldLabel } from '@/shared/ui/Field';
import { NumberInput } from '@/shared/ui/NumberInput';
import { Input, inputClassName } from '@/shared/ui/Input';

import type { LoadTestDraft } from './loadTestStore';

interface LoadTestAdvancedFieldsProps {
  draft: LoadTestDraft;
  disabled: boolean;
  patch: (next: Partial<LoadTestDraft>) => void;
}

/** Ramp-up, warmup, think time, RPS cap and SLA threshold inputs. */
export function LoadTestAdvancedFields({
  draft,
  disabled,
  patch,
}: LoadTestAdvancedFieldsProps) {
  const {
    rampUpSec,
    warmupSec,
    thinkTimeMs,
    thinkTimeJitterMs,
    maxRps,
    thresholdErrorRate,
    thresholdP95,
    thresholdP99,
    thresholdMinRps,
  } = draft;

  return (
      <div className="grid grid-cols-2 gap-3 border-t border-line pt-3 sm:grid-cols-3 lg:grid-cols-5">
        <FieldLabel variant="stackTight">
          <span className="text-muted">Ramp-up (s)</span>
          <NumberInput
            label="Ramp-up (s)"
            min={0}
            max={120}
            disabled={disabled}
            value={rampUpSec}
            onCommit={(val) => {
              patch({ rampUpSec: val });
            }}
            className={inputClassName('compact')}
          />
        </FieldLabel>
        <FieldLabel variant="stackTight">
          <span className="text-muted">Warmup (s)</span>
          <NumberInput
            label="Warmup (s)"
            min={0}
            max={60}
            disabled={disabled}
            value={warmupSec}
            onCommit={(val) => {
              patch({ warmupSec: val });
            }}
            className={inputClassName('compact')}
          />
        </FieldLabel>
        <FieldLabel variant="stackTight">
          <span className="text-muted">Think time (ms)</span>
          <NumberInput
            label="Think time (ms)"
            min={0}
            max={30000}
            disabled={disabled}
            value={thinkTimeMs}
            onCommit={(val) => {
              patch({ thinkTimeMs: val });
            }}
            className={inputClassName('compact')}
          />
        </FieldLabel>
        <FieldLabel variant="stackTight">
          <span className="text-muted">Jitter (ms)</span>
          <NumberInput
            label="Jitter (ms)"
            min={0}
            max={30000}
            disabled={disabled}
            value={thinkTimeJitterMs}
            onCommit={(val) => {
              patch({ thinkTimeJitterMs: val });
            }}
            className={inputClassName('compact')}
          />
        </FieldLabel>
        <FieldLabel variant="stackTight">
          <span className="text-muted">Max RPS (0 = unlimited)</span>
          <NumberInput
            label="Max RPS"
            min={0}
            max={100000}
            disabled={disabled}
            value={maxRps}
            onCommit={(val) => {
              patch({ maxRps: val });
            }}
            className={inputClassName('compact')}
          />
        </FieldLabel>

        <FieldLabel variant="stackTight">
          <span className="text-muted">Max error %</span>
          <Input
            variant="compact"
            type="text"
            inputMode="decimal"
            placeholder="e.g. 1"
            disabled={disabled}
            value={thresholdErrorRate}
            onChange={(e) => {
              patch({ thresholdErrorRate: e.target.value });
            }}
          />
        </FieldLabel>
        <FieldLabel variant="stackTight">
          <span className="text-muted">Max p95 (ms)</span>
          <Input
            variant="compact"
            type="text"
            inputMode="decimal"
            placeholder="e.g. 250"
            disabled={disabled}
            value={thresholdP95}
            onChange={(e) => {
              patch({ thresholdP95: e.target.value });
            }}
          />
        </FieldLabel>
        <FieldLabel variant="stackTight">
          <span className="text-muted">Max p99 (ms)</span>
          <Input
            variant="compact"
            type="text"
            inputMode="decimal"
            placeholder="e.g. 500"
            disabled={disabled}
            value={thresholdP99}
            onChange={(e) => {
              patch({ thresholdP99: e.target.value });
            }}
          />
        </FieldLabel>
        <FieldLabel variant="stackTight">
          <span className="text-muted">Min RPS</span>
          <Input
            variant="compact"
            type="text"
            inputMode="decimal"
            placeholder="e.g. 20"
            disabled={disabled}
            value={thresholdMinRps}
            onChange={(e) => {
              patch({ thresholdMinRps: e.target.value });
            }}
          />
        </FieldLabel>
      </div>
  );
}
