import type { AuthType, KeyValue, AuthConfig } from '@/shared/types/domain';

import * as DomainModels from '../../../../bindings/github.com/Amir-Zouerami/TAPA/internal/domain/models';

import { authTypeFromWails, AUTH_TYPE_TO_WAILS } from './enums';

/**
 * Go serialises a nil slice as `null`; every mapper reads lists through this so
 * one empty collection can never throw and take the whole workspace load down.
 */
export function arr<T>(value: readonly T[] | null | undefined): T[] {
  return value ? [...value] : [];
}

/**
 * Drops non-string entries from a Wails `map[string]string`-like object, whose
 * generated type allows `any` values.
 */
export function stringRecord(
  value: Record<string, unknown> | null | undefined,
): Record<string, string> {
  return Object.fromEntries(
    Object.entries(value ?? {}).filter(
      (entry): entry is [string, string] => typeof entry[1] === 'string',
    ),
  );
}

export function mapKeyValue(kv: DomainModels.KeyValue): KeyValue {
  return {
    id: kv.id,
    key: kv.key,
    value: kv.value,
    enabled: kv.enabled,
    isSecret: kv.isSecret,
    description: kv.description,
  };
}

export function toWailsKeyValue(kv: KeyValue): DomainModels.KeyValue {
  return new DomainModels.KeyValue({
    id: kv.id,
    key: kv.key,
    value: kv.value,
    enabled: kv.enabled,
    isSecret: kv.isSecret,
    description: kv.description,
  });
}

/**
 * `zeroAs` selects what an unset auth type means for the owner: requests
 * inherit (the default), collections and folders have nothing to apply.
 */
export function mapAuth(
  a: DomainModels.AuthConfig | undefined,
  zeroAs?: AuthType,
): AuthConfig {
  if (!a) return { type: zeroAs ?? 'inherit' };

  return {
    type: authTypeFromWails(a.type, zeroAs),
    bearerToken: a.bearerToken,
    basicUsername: a.basicUsername,
    basicPassword: a.basicPassword,
    apiKeyName: a.apiKeyName,
    apiKeyValue: a.apiKeyValue,
    apiKeyIn: a.apiKeyIn,
    oauth2Token: a.oauth2Token,
    oauth2AuthUrl: a.oauth2AuthUrl,
    oauth2TokenUrl: a.oauth2TokenUrl,
    oauth2ClientId: a.oauth2ClientId,
    oauth2Secret: a.oauth2Secret,
    oauth2Scope: a.oauth2Scope,
    digestUsername: a.digestUsername,
    digestPassword: a.digestPassword,
    awsAccessKey: a.awsAccessKey,
    awsSecretKey: a.awsSecretKey,
    awsSessionToken: a.awsSessionToken,
    awsRegion: a.awsRegion,
    awsService: a.awsService,
  };
}

export function toWailsAuth(a: AuthConfig): DomainModels.AuthConfig {
  return new DomainModels.AuthConfig({
    type: AUTH_TYPE_TO_WAILS[a.type],
    bearerToken: a.bearerToken,
    basicUsername: a.basicUsername,
    basicPassword: a.basicPassword,
    apiKeyName: a.apiKeyName,
    apiKeyValue: a.apiKeyValue,
    apiKeyIn: a.apiKeyIn,
    oauth2Token: a.oauth2Token,
    oauth2AuthUrl: a.oauth2AuthUrl,
    oauth2TokenUrl: a.oauth2TokenUrl,
    oauth2ClientId: a.oauth2ClientId,
    oauth2Secret: a.oauth2Secret,
    oauth2Scope: a.oauth2Scope,
    digestUsername: a.digestUsername,
    digestPassword: a.digestPassword,
    awsAccessKey: a.awsAccessKey,
    awsSecretKey: a.awsSecretKey,
    awsSessionToken: a.awsSessionToken,
    awsRegion: a.awsRegion,
    awsService: a.awsService,
  });
}
