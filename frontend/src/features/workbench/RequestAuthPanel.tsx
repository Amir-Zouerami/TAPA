import { useState } from 'react';
import { KeyRound } from 'lucide-react';

import { errorMessage } from '@/shared/lib/errors';
import { SecretInput } from '@/shared/ui/SecretInput';
import { CustomSelect } from '@/shared/ui/CustomSelect';
import type { AuthType, AuthConfig } from '@/shared/types/domain';
import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { toneText, fieldClass } from './styles';

interface RequestAuthPanelProps {
  auth: AuthConfig;
  collectionId: string;
  onChange: (next: AuthConfig) => void;
}

type StringAuthKey = {
  [K in keyof AuthConfig]-?: AuthConfig[K] extends string | undefined
    ? K
    : never;
}[keyof AuthConfig];

const AUTH_OPTIONS: ReadonlyArray<{ value: AuthType; label: string }> = [
  { value: 'inherit', label: 'Inherit from Folder / Collection' },
  { value: 'none', label: 'None' },
  { value: 'bearer', label: 'Bearer Token' },
  { value: 'basic', label: 'Basic Auth' },
  { value: 'apikey', label: 'API Key' },
  { value: 'digest', label: 'HTTP Digest Auth' },
  { value: 'oauth2', label: 'OAuth 2.0 (Token / Client Credentials)' },
  { value: 'awssigv4', label: 'AWS SigV4' },
];

const API_KEY_IN_OPTIONS = [
  { value: 'header', label: 'Send in Header' },
  { value: 'query', label: 'Send in Query Param' },
] as const;

const GRID_2 = 'grid grid-cols-1 gap-2 sm:grid-cols-2';

/**
 * Authentication configuration panel supporting Inherit, Bearer, Basic, API Key,
 * Digest, OAuth 2.0 (static token, client_credentials, or Authorization Code + PKCE),
 * and AWS SigV4. Credential values use masked inputs with an explicit reveal.
 */
export function RequestAuthPanel({
  auth,
  collectionId,
  onChange,
}: RequestAuthPanelProps) {
  const transport = useWorkspaceStore((s) => s.transport);
  const activeEnvId = useWorkspaceStore((s) => s.activeEnvId);
  const showToast = useWorkspaceStore((s) => s.showToast);
  const [pkceBusy, setPkceBusy] = useState(false);

  const set = (key: StringAuthKey, value: string) => {
    onChange({ ...auth, [key]: value });
  };

  const text = (
    key: StringAuthKey,
    placeholder: string,
    extra = '',
    fallback = '',
  ) => (
    <input
      type="text"
      value={auth[key] ?? fallback}
      onChange={(e) => {
        set(key, e.target.value);
      }}
      aria-label={placeholder}
      placeholder={placeholder}
      className={`${fieldClass} ${extra}`}
    />
  );

  const secret = (key: StringAuthKey, placeholder: string, extra = '') => (
    <SecretInput
      value={auth[key] ?? ''}
      onChange={(value) => {
        set(key, value);
      }}
      ariaLabel={placeholder}
      placeholder={placeholder}
      className={extra}
      inputClassName={fieldClass}
    />
  );

  const handleStartPkce = async () => {
    if (!transport) return;

    const authUrl = auth.oauth2AuthUrl?.trim() ?? '';

    if (!authUrl || !auth.oauth2TokenUrl || !auth.oauth2ClientId) {
      showToast(
        'Enter Authorization URL, Token URL, and Client ID for PKCE',
        'error',
      );

      return;
    }

    // Remember which tab started the flow; the user may switch tabs while the browser is open.
    const originTabId = useWorkspaceStore.getState().activeTabId;

    setPkceBusy(true);

    try {
      const token = await transport.startOAuth2Pkce(
        collectionId,
        activeEnvId,
        authUrl,
        auth.oauth2TokenUrl,
        auth.oauth2ClientId,
        auth.oauth2Secret ?? '',
        auth.oauth2Scope ?? '',
      );

      if (originTabId) {
        useWorkspaceStore.getState().updateTabRequest(originTabId, (prev) => ({
          ...prev,
          auth: { ...prev.auth, oauth2Token: token },
        }));
      } else {
        onChange({ ...auth, oauth2Token: token });
      }

      showToast('OAuth 2.0 PKCE access token acquired', 'success');
    } catch (err) {
      showToast(errorMessage(err, 'OAuth 2.0 PKCE failed'), 'error');
    } finally {
      setPkceBusy(false);
    }
  };

  return (
    <div className="flex flex-col gap-3 p-3 text-xs">
      <div className="flex items-center gap-3">
        <span className="w-28 font-medium text-muted">Auth Type</span>
        <CustomSelect<AuthType>
          ariaLabel="Auth Type"
          value={auth.type}
          options={AUTH_OPTIONS}
          onChange={(type) => {
            onChange({ ...auth, type });
          }}
          className="min-w-[260px]"
          menuMinWidth="280px"
        />
      </div>

      {auth.type === 'bearer' && (
        <div className="flex items-center gap-3">
          <span className="w-28 text-muted">Token</span>
          {secret('bearerToken', 'Bearer token ({{token}})', 'flex-1')}
        </div>
      )}

      {auth.type === 'basic' && (
        <div className={GRID_2}>
          {text('basicUsername', 'Username')}
          {secret('basicPassword', 'Password')}
        </div>
      )}

      {auth.type === 'digest' && (
        <div className={GRID_2}>
          {text('digestUsername', 'Digest Username')}
          {secret('digestPassword', 'Digest Password')}
        </div>
      )}

      {auth.type === 'apikey' && (
        <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
          {text('apiKeyName', 'Header / Query Name (e.g. X-API-Key)')}
          {secret('apiKeyValue', 'Key Value')}
          <CustomSelect
            ariaLabel="API key location"
            value={auth.apiKeyIn ?? 'header'}
            options={API_KEY_IN_OPTIONS}
            onChange={(apiKeyIn) => {
              set('apiKeyIn', apiKeyIn);
            }}
          />
        </div>
      )}

      {auth.type === 'oauth2' && (
        <div className="flex flex-col gap-2">
          <div className="flex items-center gap-3">
            <span className="w-28 text-muted">Access Token</span>
            {secret(
              'oauth2Token',
              'OAuth access token (blank to use Client Credentials below)',
              'flex-1',
            )}
          </div>

          <div className={GRID_2}>
            {text(
              'oauth2TokenUrl',
              'Token URL (https://.../oauth/token)',
              'sm:col-span-2',
            )}
            {text('oauth2ClientId', 'Client ID')}
            {secret('oauth2Secret', 'Client Secret')}
            {text('oauth2Scope', 'Scopes (space-separated)', 'sm:col-span-2')}
          </div>

          <div className="mt-1 flex flex-wrap items-center gap-2 border-t border-line/60 pt-2">
            <input
              type="url"
              value={auth.oauth2AuthUrl ?? ''}
              onChange={(e) => {
                set('oauth2AuthUrl', e.target.value);
              }}
              aria-label="Authorization URL for PKCE"
              placeholder="Authorization URL (https://.../oauth/authorize) for PKCE"
              className={`min-w-[220px] flex-1 ${fieldClass}`}
            />
            <button
              type="button"
              disabled={pkceBusy}
              aria-busy={pkceBusy}
              onClick={() => {
                void handleStartPkce();
              }}
              className="inline-flex items-center gap-1.5 rounded border border-line bg-surface px-3 py-1.5 font-medium text-ink hover:border-accent focus-visible:outline-2 focus-visible:outline-accent disabled:opacity-40"
            >
              <KeyRound className={`h-3.5 w-3.5 ${toneText.warn}`} />
              {pkceBusy
                ? 'Waiting for Browser...'
                : 'Authorize via Browser (PKCE)'}
            </button>
          </div>
        </div>
      )}

      {auth.type === 'awssigv4' && (
        <div className={GRID_2}>
          {text('awsAccessKey', 'Access Key ID')}
          {secret('awsSecretKey', 'Secret Access Key')}
          {secret('awsSessionToken', 'Session Token (temporary credentials)')}
          {text('awsRegion', 'AWS Region (us-east-1)', '', 'us-east-1')}
          {text('awsService', 'AWS Service (execute-api)', '', 'execute-api')}
        </div>
      )}
    </div>
  );
}
