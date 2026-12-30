import { vi, it, expect, describe } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';

import { DialogFrame } from './DialogFrame';

describe('DialogFrame', () => {
  it('renders header, scrollable body, footer, and closes on Cancel event', () => {
    const onClose = vi.fn();

    render(
      <DialogFrame
        label="Example dialog"
        onClose={onClose}
        header={<h3>Title</h3>}
        footer={<button type="button">Save</button>}
      >
        <p>Body content</p>
      </DialogFrame>,
    );

    const dialog = screen.getByRole('dialog', { hidden: true });

    expect(dialog.getAttribute('aria-label')).toBe('Example dialog');

    expect(screen.getByText('Title')).toBeTruthy();
    expect(screen.getByText('Body content')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Save', hidden: true })).toBeTruthy();

    fireEvent(dialog, new Event('cancel', { bubbles: false, cancelable: true }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
