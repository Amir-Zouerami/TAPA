import type { ReactNode } from 'react';

import { toneBox, type Tone } from './toneStyles';

export type BannerDensity = 'compact' | 'compactLg' | 'padded' | 'panel';

const BANNER_DENSITY_CLASSES: Record<BannerDensity, string> = {
  compact: 'rounded border px-2.5 py-1.5',
  compactLg: 'rounded border px-3 py-1.5 text-xs',
  padded: 'rounded border p-3',
  panel: 'rounded-lg border p-4 text-xs',
};

interface BannerProps {
  tone: Tone;
  density?: BannerDensity;
  role?: 'alert' | 'status';
  className?: string;
  children: ReactNode;
}

/** Toned inline alert or notice box reproducing each surface's exact density. */
export function Banner({
  tone,
  density = 'compact',
  role,
  className = '',
  children,
}: BannerProps) {
  const classes = `${BANNER_DENSITY_CLASSES[density]} ${toneBox[tone]}`;

  return (
    <div role={role} className={className ? `${className} ${classes}` : classes}>
      {children}
    </div>
  );
}
