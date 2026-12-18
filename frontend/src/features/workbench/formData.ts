import type { KeyValue, MultipartField } from '@/shared/types/domain';

/** Projects form fields onto the generic key/value rows the table edits. */
export function formFieldsToRows(fields: MultipartField[]): KeyValue[] {
  return fields.map((f) => ({
    id: f.id,
    key: f.key,
    value: f.fieldType === 'file' ? (f.filePath ?? '') : f.value,
    enabled: f.enabled,
  }));
}

/**
 * Maps edited rows back onto form fields, keeping file-typed fields as files
 * (their row value is the file path) so editing never silently converts them.
 */
export function rowsToFormFields(
  rows: KeyValue[],
  previous: MultipartField[],
): MultipartField[] {
  const prevById = new Map(previous.map((f) => [f.id, f]));

  return rows.map((r) => {
    const existing = prevById.get(r.id);

    if (existing?.fieldType === 'file') {
      return {
        ...existing,
        key: r.key,
        filePath: r.value,
        enabled: r.enabled,
      };
    }

    return {
      id: r.id,
      key: r.key,
      value: r.value,
      fieldType: 'text',
      enabled: r.enabled,
    };
  });
}
