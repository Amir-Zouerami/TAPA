import type { ReactNode } from 'react';

import { ModalDialog } from './ModalDialog';

interface DialogFrameProps {
  label: string;
  onClose: () => void;
  className?: string;
  header?: ReactNode;
  headerClassName?: string;
  subheader?: ReactNode;
  bodyClassName?: string;
  footer?: ReactNode;
  footerClassName?: string;
  children: ReactNode;
}

interface DialogSectionProps {
  className?: string;
  children: ReactNode;
}

/** Header slot shared by native `DialogFrame` and custom overlays. */
export function DialogHeader({
  className = 'flex items-center justify-between border-b border-line px-4 py-3',
  children,
}: DialogSectionProps) {
  return <div className={className}>{children}</div>;
}

/** Scrollable body slot shared by native `DialogFrame` and custom overlays. */
export function DialogBody({
  className = 'flex-1 overflow-y-auto p-4',
  children,
}: DialogSectionProps) {
  return <div className={className}>{children}</div>;
}

/** Footer slot shared by native `DialogFrame` and custom overlays. */
export function DialogFooter({
  className = 'flex items-center justify-end gap-2 border-t border-line px-4 py-3',
  children,
}: DialogSectionProps) {
  return <div className={className}>{children}</div>;
}

/**
 * Standard dialog layout built on native `ModalDialog` with a fixed header,
 * optional subheader, scrollable body, and optional footer. Padding classes
 * are configurable per dialog so every surface keeps its exact spacing.
 */
export function DialogFrame({
  label,
  onClose,
  className = '',
  header,
  headerClassName,
  subheader,
  bodyClassName,
  footer,
  footerClassName,
  children,
}: DialogFrameProps) {
  return (
    <ModalDialog label={label} onClose={onClose} className={className}>
      {header && <DialogHeader className={headerClassName}>{header}</DialogHeader>}
      {subheader}
      <DialogBody className={bodyClassName}>{children}</DialogBody>
      {footer && <DialogFooter className={footerClassName}>{footer}</DialogFooter>}
    </ModalDialog>
  );
}
