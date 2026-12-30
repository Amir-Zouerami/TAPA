import { vi, it, expect, describe } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';

import { MenuSurface } from './MenuSurface';

describe('MenuSurface', () => {
  it('applies caller width, z-index, and selection callbacks', () => {
    const onSelectItem = vi.fn();
    const onActiveChange = vi.fn();
    const items = [
      { label: 'Rename', onSelect: vi.fn() },
      { label: 'Delete', danger: true, separated: true, onSelect: vi.fn() },
    ];

    render(
      <MenuSurface
        label="Row actions"
        items={items}
        left={20}
        top={40}
        width={224}
        zIndexClass="z-[60]"
        active={1}
        onActiveChange={onActiveChange}
        onSelectItem={onSelectItem}
      />,
    );

    const menu = screen.getByRole('menu', { name: 'Row actions' });

    expect(menu.className).toContain('z-[60]');
    expect(menu.style.width).toBe('224px');

    const del = screen.getByRole('menuitem', { name: 'Delete' });

    expect(del.className).toContain('bg-danger-soft');
    fireEvent.click(del);
    expect(onSelectItem).toHaveBeenCalledWith(items[1]);
  });
});
