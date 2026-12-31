import { Database, CheckCircle2 } from 'lucide-react';

import { Button } from '@/shared/ui/Button';
import { FieldLabel } from '@/shared/ui/Field';
import { SecretInput } from '@/shared/ui/SecretInput';
import { SectionCard } from '@/shared/ui/SectionCard';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import { Input, inputClassName } from '@/shared/ui/Input';
import type { UserSettings, StorageBackend } from '@/shared/types/domain';

import { YourDataSection } from './YourDataSection';

interface SectionProps {
  settings: UserSettings;
  patch: (edits: Partial<UserSettings>) => void;
}

interface ClearableSecretProps {
  label: string;
  value: string;
  cleared: boolean;
  placeholder: string;
  clearedPlaceholder: string;
  clearLabel: string;
  onChange: (value: string) => void;
  onToggleClear: () => void;
}

function ClearableSecret({
  label,
  value,
  cleared,
  placeholder,
  clearedPlaceholder,
  clearLabel,
  onChange,
  onToggleClear,
}: ClearableSecretProps) {
  return (
    <div className="flex flex-col gap-1.5 sm:col-span-2">
      <span className="text-[12.5px] font-semibold text-muted">{label}</span>
      <div className="flex items-center gap-2">
        <SecretInput
          ariaLabel={label}
          value={value}
          onChange={onChange}
          placeholder={cleared ? clearedPlaceholder : placeholder}
          className="flex-1"
          inputClassName={inputClassName('field', true)}
        />
        <Button
          aria-pressed={cleared}
          onClick={onToggleClear}
          variant={cleared ? 'danger' : 'secondary'}
        >
          {cleared ? 'Undo Clear' : clearLabel}
        </Button>
      </div>
    </div>
  );
}

interface StorageSectionProps extends SectionProps {
  byobToken: string;
  clearByobToken: boolean;
  byobPassphrase: string;
  clearByobPassphrase: boolean;
  onByobToken: (value: string) => void;
  onToggleClearToken: () => void;
  onByobPassphrase: (value: string) => void;
  onToggleClearPassphrase: () => void;
  pgStatus: string | null;
  onTestPostgres: () => void;
}

const STORAGE_OPTIONS = [
  {
    value: 'sqlite' as const,
    label: 'Embedded SQLite (WAL Mode — Default)',
  },
  {
    value: 'postgres' as const,
    label: 'PostgreSQL (Applies on Restart)',
  },
];

/** Storage backend choice and BYOB sync credentials. */
export function StorageSyncSection({
  settings,
  patch,
  byobToken,
  clearByobToken,
  byobPassphrase,
  clearByobPassphrase,
  onByobToken,
  onToggleClearToken,
  onByobPassphrase,
  onToggleClearPassphrase,
  pgStatus,
  onTestPostgres,
}: StorageSectionProps) {
  return (
    <SectionCard as="section" variant="flat" className="flex flex-col gap-5">
      <YourDataSection sqlite={settings.storageBackend === 'sqlite'} />

      <div className="flex items-center gap-2 text-[12.5px] font-bold tracking-[0.05em] text-ink uppercase">
        <Database className="h-4 w-4 text-accent" />
        Storage Engine & BYOB Sync
      </div>

      <div className="grid grid-cols-1 gap-x-6 gap-y-5 sm:grid-cols-2">
        <div className="flex flex-col gap-1.5">
          <span className="text-[12.5px] font-semibold text-muted">Workspace Storage Backend</span>
          <CustomSelect<StorageBackend>
            ariaLabel="Workspace Storage Backend"
            value={settings.storageBackend}
            options={STORAGE_OPTIONS}
            onChange={(storageBackend) => {
              patch({ storageBackend });
            }}
            menuMinWidth="260px"
          />
        </div>

        <FieldLabel variant="stack">
          <span className="text-[12.5px] font-semibold text-muted">BYOB Sync Endpoint URL</span>
          <Input
            mono
            type="url"
            value={settings.byobSyncUrl ?? ''}
            onChange={(e) => {
              patch({ byobSyncUrl: e.target.value });
            }}
            placeholder="https://sync.yourdomain.com"
          />
        </FieldLabel>

        <ClearableSecret
          label="BYOB Sync Bearer Token (Stored in OS Keychain)"
          value={byobToken}
          cleared={clearByobToken}
          placeholder="Leave blank to keep existing Keychain token"
          clearedPlaceholder="Will be cleared on Save"
          clearLabel="Clear Token"
          onChange={onByobToken}
          onToggleClear={onToggleClearToken}
        />

        <ClearableSecret
          label="BYOB E2EE Passphrase (Optional AES-256-GCM Encryption, OS Keychain)"
          value={byobPassphrase}
          cleared={clearByobPassphrase}
          placeholder="Leave blank to keep existing passphrase (or unencrypted)"
          clearedPlaceholder="E2EE passphrase will be cleared on Save"
          clearLabel="Clear Passphrase"
          onChange={onByobPassphrase}
          onToggleClear={onToggleClearPassphrase}
        />
      </div>

      {settings.storageBackend === 'postgres' && (
        <div className="flex flex-col gap-2.5">
          <div className="flex items-center gap-2.5">
            <SecretInput
              ariaLabel="PostgreSQL connection string"
              value={settings.postgresDsn ?? ''}
              placeholder="postgres://user:pass@localhost:5432/tapa?sslmode=disable"
              onChange={(postgresDsn) => {
                patch({ postgresDsn });
              }}
              className="flex-1"
              inputClassName={inputClassName('field', true)}
            />
            <Button
              leadingIcon={<CheckCircle2 className="h-3.5 w-3.5" />}
              onClick={onTestPostgres}
            >
              Test Connection
            </Button>
          </div>

          {pgStatus && (
            <span role="status" className="font-mono text-[12px] text-muted">
              {pgStatus}
            </span>
          )}
        </div>
      )}
    </SectionCard>
  );
}
