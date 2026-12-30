// @vitest-environment jsdom
import { createRef } from 'react';
import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { Chip, Button, IconButton } from './Button';

describe('Button', () => {
  it('defaults to type="button", secondary variant, and md (38px) size', () => {
    render(<Button>Save</Button>);
    const el = screen.getByRole('button', { name: 'Save' });
    expect(el.getAttribute('type')).toBe('button');
    expect(el.className).toContain('h-[38px]');
    expect(el.className).toContain('rounded-[9px]');
    expect(el.className).toContain('border-line-strong');
  });

  it('supports sm (30px) size', () => {
    render(<Button size="sm">Format</Button>);
    const el = screen.getByRole('button', { name: 'Format' });
    expect(el.className).toContain('h-[30px]');
    expect(el.className).toContain('text-[12px]');
  });

  it('renders primary, danger, and ghost variants', () => {
    const { rerender } = render(<Button variant="primary">Send</Button>);
    expect(screen.getByRole('button', { name: 'Send' }).className).toContain(
      'var(--cl-send-a)',
    );

    rerender(<Button variant="danger">Delete</Button>);
    expect(screen.getByRole('button', { name: 'Delete' }).className).toContain(
      'border-danger/50',
    );

    rerender(<Button variant="ghost">Skip</Button>);
    expect(screen.getByRole('button', { name: 'Skip' }).className).toContain(
      'border-transparent',
    );
  });

  it('disables and sets aria-busy with a spinner when loading', () => {
    render(
      <Button loading leadingIcon={<span data-testid="icon">+</span>}>
        Saving
      </Button>,
    );
    const el = screen.getByRole('button', { name: 'Saving' });
    expect(el.hasAttribute('disabled')).toBe(true);
    expect(el.getAttribute('aria-busy')).toBe('true');
    expect(screen.queryByTestId('icon')).toBeNull();
    expect(el.querySelector('svg')).not.toBeNull();
  });

  it('forwards ref to the underlying button element', () => {
    const ref = createRef<HTMLButtonElement>();
    render(<Button ref={ref}>Focus</Button>);
    expect(ref.current).toBeInstanceOf(HTMLButtonElement);
  });

  it('respects explicit type="submit"', () => {
    render(<Button type="submit">Apply</Button>);
    expect(
      screen.getByRole('button', { name: 'Apply' }).getAttribute('type'),
    ).toBe('submit');
  });
});

describe('IconButton', () => {
  it('renders a square button with required aria-label', () => {
    render(
      <IconButton aria-label="Close panel" size="sm">
        ×
      </IconButton>,
    );
    const el = screen.getByRole('button', { name: 'Close panel' });
    expect(el.getAttribute('type')).toBe('button');
    expect(el.className).toContain('h-[30px]');
    expect(el.className).toContain('w-[30px]');

    // @ts-expect-error aria-label is required on IconButton
    <IconButton>x</IconButton>;
  });

  it('uses 38x38 for md size', () => {
    render(<IconButton aria-label="Open menu">+</IconButton>);
    const el = screen.getByRole('button', { name: 'Open menu' });
    expect(el.className).toContain('h-[38px]');
    expect(el.className).toContain('w-[38px]');
  });
});

describe('Chip', () => {
  it('sets aria-pressed to match pressed state', () => {
    const { rerender } = render(<Chip pressed={false}>Table</Chip>);
    const el = screen.getByRole('button', { name: 'Table' });
    expect(el.getAttribute('aria-pressed')).toBe('false');
    expect(el.className).not.toContain('bg-accent-soft');

    rerender(<Chip pressed={true}>Table</Chip>);
    expect(el.getAttribute('aria-pressed')).toBe('true');
    expect(el.className).toContain('bg-accent-soft');
  });

  it('adds border classes when outlined while keeping h-7 height', () => {
    const { rerender } = render(
      <Chip outlined pressed={false}>
        Blue
      </Chip>,
    );
    const el = screen.getByRole('button', { name: 'Blue' });
    expect(el.className).toContain('h-7');
    expect(el.className).toContain('border');
    expect(el.className).toContain('border-line');
    expect(el.className).not.toContain('border-accent');

    rerender(
      <Chip outlined pressed={true}>
        Blue
      </Chip>,
    );
    expect(el.className).toContain('h-7');
    expect(el.className).toContain('border-accent');
    expect(el.className).not.toContain('border-line');
  });
});

describe('Chip as a tab', () => {
  it('reports aria-selected, not aria-pressed, when it is a tab', () => {
    render(
      <Chip pressed role="tab">
        One
      </Chip>,
    );

    const tab = screen.getByRole('tab', { name: 'One' });
    expect(tab.getAttribute('aria-selected')).toBe('true');
    expect(tab.hasAttribute('aria-pressed')).toBe(false);
  });
});
