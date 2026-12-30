import type { ReactNode, HTMLAttributes } from 'react';

export type SectionCardVariant = 'default' | 'padded' | 'flat';

const SECTION_CARD_CLASSES: Record<SectionCardVariant, string> = {
  default: 'rounded-lg border border-line bg-surface',
  padded: 'rounded-lg border border-line bg-surface p-4',
  flat: 'py-3',
};

/** Returns the exact class string for a SectionCard variant. */
export function sectionCardClassName(
  variant: SectionCardVariant = 'default',
): string {
  return SECTION_CARD_CLASSES[variant];
}

interface SectionCardProps extends HTMLAttributes<HTMLElement> {
  variant?: SectionCardVariant;
  as?: 'div' | 'section';
  children: ReactNode;
}

/** Shared card / flat section wrapper keeping exact border and padding variants. */
export function SectionCard({
  variant = 'default',
  as = 'div',
  className = '',
  children,
  ...props
}: SectionCardProps) {
  const base = sectionCardClassName(variant);
  const merged = className ? `${className} ${base}` : base;

  if (as === 'section') {
    return (
      <section className={merged} {...props}>
        {children}
      </section>
    );
  }

  return (
    <div className={merged} {...props}>
      {children}
    </div>
  );
}
