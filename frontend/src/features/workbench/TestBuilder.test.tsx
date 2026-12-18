import { useState } from 'react';
import { it, expect, describe } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';

import type { ResponseField } from '@/shared/lib/responseSchema';
import {
  parseScript,
  composeScript,
  type BuilderTest,
} from '@/shared/lib/testBuilder';

import { TestBuilder } from './TestBuilder';

const FIELDS: ResponseField[] = [
  { path: '', type: 'object', required: true },
  { path: 'id', type: 'string', required: true },
  { path: 'status', type: 'string', required: true },
  { path: 'lines[0].sku', type: 'string', required: false },
];

/** Keeps the script as the source of truth, like the real Scripts tab does. */
function Harness({ initial = '' }: { initial?: string }) {
  const [script, setScript] = useState(initial);
  const parsed = parseScript(script);

  return (
    <>
      <TestBuilder
        tests={parsed.tests}
        fields={FIELDS}
        onChange={(tests: BuilderTest[]) => {
          setScript(composeScript(tests, parsed.custom));
        }}
      />
      <pre data-testid="script">{script}</pre>
    </>
  );
}

const script = (): string => screen.getByTestId('script').textContent;
const text = script;

describe('TestBuilder', () => {
  it('adds a test and writes it into the script', () => {
    render(<Harness />);

    expect(screen.getByText(/No tests yet/)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /^Add test$/ }));
    expect(script()).toContain('Tapa.expect(Tapa.response.status).toBe(200);');
    expect(screen.getByLabelText('Test name').getAttribute('placeholder')).toBe(
      'status equals 200',
    );
  });

  it('adds a common check in one click', () => {
    render(<Harness />);

    fireEvent.click(screen.getByText('+ Responds in under 500 ms'));
    expect(script()).toContain('toBeLessThan(500)');
  });

  it('edits the value and keeps the row while typing', () => {
    render(<Harness />);
    fireEvent.click(screen.getByRole('button', { name: /^Add test$/ }));

    const value = screen.getByLabelText('Value');
    fireEvent.change(value, { target: { value: '201' } });
    fireEvent.change(screen.getByLabelText('Value'), { target: { value: '2011' } });

    expect(script()).toContain('.toBe(2011)');
    expect(screen.getAllByLabelText('Test name')).toHaveLength(1);
  });

  it('names a test and uses the name in the code', () => {
    render(<Harness />);
    fireEvent.click(screen.getByRole('button', { name: /^Add test$/ }));
    fireEvent.change(screen.getByLabelText('Test name'), { target: { value: 'created' } });

    expect(script()).toContain('Tapa.test("created"');
  });

  it('turns a test off without deleting it', () => {
    render(<Harness />);
    fireEvent.click(screen.getByRole('button', { name: /^Add test$/ }));
    fireEvent.click(screen.getByRole('switch'));

    expect(script()).toContain('// (disabled)');
    expect(script()).not.toContain('Tapa.expect(');
    expect(screen.getByRole('switch').getAttribute('aria-checked')).toBe('false');

    fireEvent.click(screen.getByRole('switch'));
    expect(script()).toContain('Tapa.expect(Tapa.response.status)');
  });

  it('deletes and reorders tests', () => {
    render(<Harness />);
    fireEvent.click(screen.getByText('+ Status is 200'));
    fireEvent.click(screen.getByText('+ Responds in under 500 ms'));

    expect(text().indexOf('response.status')).toBeLessThan(text().indexOf('response.time'));

    fireEvent.click(screen.getAllByLabelText('Move test down')[0] as HTMLElement);
    expect(text().indexOf('response.time')).toBeLessThan(text().indexOf('response.status'));

    fireEvent.click(screen.getAllByLabelText(/Delete test/)[0] as HTMLElement);
    expect(script()).not.toContain('response.time');
    expect(script()).toContain('response.status');
  });

  it('suggests the response fields and fills the path from the keyboard', () => {
    render(<Harness />);
    fireEvent.click(screen.getByText('+ A field exists'));

    const field = screen.getByLabelText('Body field');
    fireEvent.focus(field);
    fireEvent.change(field, { target: { value: 'sta' } });

    expect(screen.getByRole('option', { name: /status/ })).toBeTruthy();

    fireEvent.keyDown(field, { key: 'Enter' });
    expect(script()).toContain('Tapa.response.json()?.status');
  });

  it('offers only the conditions that fit the target', () => {
    render(<Harness />);
    fireEvent.click(screen.getByRole('button', { name: /^Add test$/ }));

    fireEvent.click(screen.getByLabelText('Condition'));
    expect(screen.queryByText('contains')).toBeNull();
    expect(screen.getByText('is greater than')).toBeTruthy();
  });

  it('shows tests that were saved in the script earlier', () => {
    const saved = composeScript(
      [
        {
          id: 'x',
          name: 'created',
          enabled: true,
          target: { kind: 'status' },
          operator: 'equals',
          value: '201',
        },
      ],
      '',
    );
    render(<Harness initial={saved} />);

    expect(screen.getByLabelText<HTMLInputElement>('Test name').value).toBe('created');
    expect(screen.getByLabelText<HTMLInputElement>('Value').value).toBe('201');
  });
});
