interface SkeletonProps {
  /** Any CSS width, such as '64px' or '40%'. */
  width?: string;
  /** Any CSS height. */
  height?: string;
  className?: string;
}

/**
 * A pulsing placeholder for a value that is still loading. It keeps the space the
 * real value will take, so the layout does not jump when the data arrives, and it
 * holds still for people who asked their system for reduced motion.
 */
export function Skeleton({
  width = '48px',
  height = '14px',
  className = '',
}: SkeletonProps) {
  return (
    <span
      aria-hidden
      style={{ width, height }}
      className={`inline-block rounded-md bg-line-strong/60 motion-safe:animate-pulse ${className}`}
    />
  );
}
