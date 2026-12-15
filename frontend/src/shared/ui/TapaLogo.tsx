import { useId } from 'react';

interface TapaLogoProps {
  className?: string;
  mono?: boolean;
}

/**
 * Official TAPA Send-T brand mark from `docs/brand/`. Uses a scoped gradient
 * id so multiple instances on the page never collide inside `<defs>`.
 */
export function TapaLogo({ className = 'h-5 w-5', mono = false }: TapaLogoProps) {
  const gradId = useId();

  if (mono) {
    return (
      <svg
        xmlns="http://www.w3.org/2000/svg"
        viewBox="0 0 200 200"
        role="img"
        aria-label="TAPA"
        className={className}
      >
        <path
          fill="currentColor"
          fillRule="evenodd"
          d="M54 10h92c24 0 44 20 44 44v92c0 24-20 44-44 44H54c-24 0-44-20-44-44V54c0-24 20-44 44-44zM48 58v28h32v62h32V86h14V58zm86-6v68l36-34z"
        />
      </svg>
    );
  }

  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 200 200"
      role="img"
      aria-label="TAPA"
      className={className}
    >
      <defs>
        <linearGradient id={gradId} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#ff8a3d" />
          <stop offset="1" stopColor="#ff3d6e" />
        </linearGradient>
      </defs>
      <rect x="10" y="10" width="180" height="180" rx="44" fill={`url(#${gradId})`} />
      <path fill="#fff" d="M48 58h78v28H112v62H80V86H48z" />
      <path fill="#fff" d="M134 52l36 34-36 34z" />
    </svg>
  );
}
