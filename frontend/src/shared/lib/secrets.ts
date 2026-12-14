/** Literal value the backend stores in place of a secret held in the OS keychain. */
export const KEYCHAIN_PLACEHOLDER = '•••KEYCHAIN•••';

/**
 * True when a field value is only the keychain stand-in. Editing such a value as text would append
 * to the placeholder and store garbage as the credential, so editors show a locked state instead.
 */
export function isKeychainValue(value: string | undefined): boolean {
  return value === KEYCHAIN_PLACEHOLDER;
}
