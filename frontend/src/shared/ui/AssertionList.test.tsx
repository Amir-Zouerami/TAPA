import { it, expect, describe } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';

import type { AssertionResult } from '@/shared/types/domain';

import { DiffView, AssertionRow } from './AssertionList';

const failed: AssertionResult = {
  name: 'total matches',
  passed: false,
  error: "expected { total: 1 } to deeply equal { total: 2 }",
  expected: '{\n  "total": 2\n}',
  actual: '{\n  "total": 1\n}',
  diff: '- Expected\n+ Received\n\n  {\n-   "total": 2,\n+   "total": 1,\n  }',
};

describe('AssertionRow', () => {
  it('shows a passing test as one line', () => {
    render(<AssertionRow assertion={{ name: 'status is 201', passed: true }} />);

    expect(screen.getByLabelText('Passed')).toBeTruthy();
    expect(screen.queryByRole('button', { name: /details/i })).toBeNull();
  });

  it('shows why a test failed, with expected, received and the diff', () => {
    render(<AssertionRow assertion={failed} />);

    expect(screen.getByLabelText('Failed')).toBeTruthy();
    expect(screen.getByText(/to deeply equal/)).toBeTruthy();
    expect(screen.getByText('Expected')).toBeTruthy();
    expect(screen.getByText('Received')).toBeTruthy();
    expect(
      screen.getByLabelText('Difference between expected and received'),
    ).toBeTruthy();
  });

  it('lets the user hide the details', () => {
    render(<AssertionRow assertion={failed} />);

    const toggle = screen.getByRole('button', { name: /details/i });
    expect(toggle.getAttribute('aria-expanded')).toBe('true');

    fireEvent.click(toggle);
    expect(toggle.getAttribute('aria-expanded')).toBe('false');
    expect(
      screen.queryByLabelText('Difference between expected and received'),
    ).toBeNull();
  });

  it('shows details when only some of the texts are empty', () => {
    render(
      <AssertionRow
        assertion={{ name: 'partial', passed: false, error: 'bad', diff: '', expected: '', actual: 'hello' }}
      />,
    );

    expect(screen.getByRole('button', { name: /details/i })).toBeTruthy();
    expect(screen.getByText('hello')).toBeTruthy();
    expect(screen.queryByLabelText('Difference between expected and received')).toBeNull();
  });

  it('shows only the message when no values were compared', () => {
    render(
      <AssertionRow
        assertion={{ name: 'boom', passed: false, error: 'TypeError: bad input' }}
      />,
    );

    expect(screen.getByText('TypeError: bad input')).toBeTruthy();
    expect(screen.queryByRole('button', { name: /details/i })).toBeNull();
  });
});

describe('DiffView', () => {
  it('colours expected lines and received lines differently', () => {
    render(<DiffView diff={'- a\n+ b\n  c'} />);

    expect(screen.getByText('- a').className).toContain('text-ok');
    expect(screen.getByText('+ b').className).toContain('text-danger');
    expect(screen.getByText('c').className).toContain('text-muted');
  });
});
