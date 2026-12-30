import { it, expect, describe } from 'vitest';
import { render, screen } from '@testing-library/react';

import { Badge } from './Badge';

describe('Badge', () => {
  it('renders deprecated, tag, and pill variants', () => {
    render(
      <>
        <Badge variant="deprecated">Deprecated</Badge>
        <Badge variant="tag">WS</Badge>
        <Badge variant="pill" className="bg-ok-soft text-ok-ink">
          Live
        </Badge>
      </>,
    );

    expect(screen.getByText('Deprecated').className).toContain('bg-warn-soft');
    expect(screen.getByText('WS').className).toContain('text-[10px]');
    expect(screen.getByText('Live').className).toContain('rounded-full');
  });
});
