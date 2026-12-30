import { Database, CheckCircle2 } from 'lucide-react';

import { SecretInput } from '@/shared/ui/SecretInput';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import type { UserSettings, StorageBackend } from '@/shared/types/domain';

import { YourDataSection } from './YourDataSection';
import {
  LABEL_CLASS,
  SECTION_CLASS,
  MONO_INPUT_CLASS,
  SECONDARY_BUTTON_CLASS,
  DANGER_TOGGLE_ON_CLASS,
} from './fieldStyles';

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
      <span className={LABEL_CLASS}>{label}</span>
      <div className="flex items-center gap-2">
        <SecretInput
          ariaLabel={label}
          value={value}
          onChange={onChange}
          placeholder={cleared ? clearedPlaceholder : placeholder}
          className="flex-1"
          inputClassName={MONO_INPUT_CLASS}
        />
        <button
          type="button"
          aria-pressed={cleared}
          onClick={onToggleClear}
          className={cleared ? DANGER_TOGGLE_ON_CLASS : SECONDARY_BUTTON_CLASS}
        >
          {cleared ? 'Undo Clear' : clearLabel}
        </button>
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
    <section className={`flex flex-col gap-5 ${SECTION_CLASS}`}>
      <YourDataSection sqlite={settings.storageBackend === 'sqlite'} />

      <div className="flex items-center gap-2 text-[12.5px] font-bold tracking-[0.05em] text-ink uppercase">
        <Database className="h-4 w-4 text-accent" />
        Storage Engine & BYOB Sync
      </div>

      <div className="grid grid-cols-1 gap-x-6 gap-y-5 sm:grid-cols-2">
        <div className="flex flex-col gap-1.5">
          <span className={LABEL_CLASS}>Workspace Storage Backend</span>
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

        <label className="flex flex-col gap-1.5">
          <span className={LABEL_CLASS}>BYOB Sync Endpoint URL</span>
          <input
            type="url"
            value={settings.byobSyncUrl ?? ''}
            onChange={(e) => {
              patch({ byobSyncUrl: e.target.value });
            }}
            placeholder="https://sync.yourdomain.com"
            className={MONO_INPUT_CLASS}
          />
        </label>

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
              inputClassName={MONO_INPUT_CLASS}
            />
            <button
              type="button"
              onClick={onTestPostgres}
              className={`inline-flex items-center gap-1 ${SECONDARY_BUTTON_CLASS}`}
            >
              <CheckCircle2 className="h-3.5 w-3.5" />
              Test Connection
            </button>
          </div>

          {pgStatus && (
            <span role="status" className="font-mono text-[12px] text-muted">
              {pgStatus}
            </span>
          )}
        </div>
      )}
    </section>
  );
}
