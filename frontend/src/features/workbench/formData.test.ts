import { it, expect } from 'vitest';

import { rowsToFormFields, formFieldsToRows } from './formData';

it('keeps file fields as files when rows are edited', () => {
  const prev = [
    {
      id: 'a',
      key: 'f',
      value: '',
      fieldType: 'file',
      filePath: '/x',
      enabled: true,
    },
    { id: 'b', key: 't', value: 'v', fieldType: 'text', enabled: true },
  ] as const;
  const rows = formFieldsToRows([...prev]);

  expect(rows[0]?.value).toBe('/x');

  const next = rowsToFormFields(
    rows.map((r) => (r.id === 'a' ? { ...r, value: '/y' } : r)),
    [...prev],
  );

  expect(next[0]).toMatchObject({ fieldType: 'file', filePath: '/y' });
  expect(next[1]).toMatchObject({ fieldType: 'text', value: 'v' });
});
