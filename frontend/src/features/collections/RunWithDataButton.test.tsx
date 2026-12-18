import { it, vi, expect, describe, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';

import { useWorkspaceStore } from '@/shared/stores/useWorkspaceStore';

import { RunWithDataButton, MAX_RUN_DATA_BYTES } from './RunWithDataButton';

function pick(file: File) {
  fireEvent.change(screen.getByTestId('run-data-input'), {
    target: { files: [file] },
  });
}

describe('RunWithDataButton', () => {
  const showToast = vi.fn();

  beforeEach(() => {
    showToast.mockReset();
    useWorkspaceStore.setState({ showToast });
  });

  it('passes the text of the chosen file to onRun', async () => {
    const onRun = vi.fn();

    render(<RunWithDataButton disabled={false} onRun={onRun} />);
    pick(new File(['id\n1\n2\n'], 'rows.csv', { type: 'text/csv' }));

    await waitFor(() => {
      expect(onRun).toHaveBeenCalledWith('id\n1\n2\n');
    });
  });

  it('refuses an empty file with a message', async () => {
    const onRun = vi.fn();

    render(<RunWithDataButton disabled={false} onRun={onRun} />);
    pick(new File(['  \n'], 'rows.csv'));

    await waitFor(() => {
      expect(showToast).toHaveBeenCalledWith(
        'That data file is empty.',
        'error',
      );
    });
    expect(onRun).not.toHaveBeenCalled();
  });

  it('refuses a file over the size limit without reading it', async () => {
    const onRun = vi.fn();
    const big = new File(['x'], 'big.csv');

    Object.defineProperty(big, 'size', { value: MAX_RUN_DATA_BYTES + 1 });

    render(<RunWithDataButton disabled={false} onRun={onRun} />);
    pick(big);

    await waitFor(() => {
      expect(showToast).toHaveBeenCalledWith(
        'That data file is larger than 4 MB.',
        'error',
      );
    });
    expect(onRun).not.toHaveBeenCalled();
  });

  it('is disabled while another run is in progress', () => {
    render(<RunWithDataButton disabled onRun={vi.fn()} />);

    const button = screen.getByRole<HTMLButtonElement>('button', {
      name: /run collection with a data file/i,
    });

    expect(button.disabled).toBe(true);
  });
});
