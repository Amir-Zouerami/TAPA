export type TappyMood = 'happy' | 'thinking' | 'error' | 'sleeping';

interface TappyMascotProps {
  className?: string;
  mood?: TappyMood;
}

const INK = '#1b2040';

function Face({ mood }: { mood: TappyMood }) {
  switch (mood) {
    case 'sleeping':
      return (
        <>
          <path
            d="M66 96q10 8 20 0M114 96q10 8 20 0"
            fill="none"
            stroke={INK}
            strokeWidth="4"
            strokeLinecap="round"
          />
          <ellipse cx="100" cy="124" rx="6" ry="4" fill={INK} />
          <text
            x="150"
            y="62"
            fontSize="20"
            fontWeight="700"
            fill="var(--cl-muted)"
          >
            z
          </text>
          <text
            x="164"
            y="44"
            fontSize="14"
            fontWeight="700"
            fill="var(--cl-muted)"
            opacity=".7"
          >
            z
          </text>
        </>
      );
    case 'error':
      return (
        <>
          <path
            d="M66 84l20 20M86 84L66 104M114 84l20 20M134 84l-20 20"
            fill="none"
            stroke={INK}
            strokeWidth="4.5"
            strokeLinecap="round"
          />
          <path
            d="M86 128q14-12 28 0"
            fill="none"
            stroke={INK}
            strokeWidth="4.5"
            strokeLinecap="round"
          />
        </>
      );
    case 'thinking':
      return (
        <>
          <ellipse cx="76" cy="92" rx="10" ry="14" fill={INK} />
          <ellipse cx="124" cy="92" rx="10" ry="14" fill={INK} />
          <circle cx="81" cy="84" r="3.5" fill="#fff" />
          <circle cx="129" cy="84" r="3.5" fill="#fff" />
          <path
            d="M90 124h20"
            fill="none"
            stroke={INK}
            strokeWidth="4.5"
            strokeLinecap="round"
          />
          <circle cx="158" cy="56" r="4" fill="var(--cl-muted)" opacity=".7" />
          <circle cx="170" cy="40" r="6" fill="var(--cl-muted)" opacity=".7" />
        </>
      );
    default:
      return (
        <>
          <ellipse cx="76" cy="92" rx="10" ry="14" fill={INK} />
          <ellipse cx="124" cy="92" rx="10" ry="14" fill={INK} />
          <circle cx="79" cy="86" r="3.5" fill="#fff" />
          <circle cx="127" cy="86" r="3.5" fill="#fff" />
          <ellipse cx="100" cy="122" rx="9" ry="7" fill={INK} />
        </>
      );
  }
}

/**
 * Official Tappy ghost mascot from `docs/brand/mascot-tappy.svg`, adapted to
 * `--cl-ghost` so it reads cleanly on both dark and light surfaces. `mood`
 * swaps the face only; the body is shared.
 */
export function TappyMascot({
  className = 'h-24 w-24',
  mood = 'happy',
}: TappyMascotProps) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 200 200"
      role="img"
      aria-label={`Tappy, the TAPA mascot (${mood})`}
      className={className}
    >
      <path
        d="M40 100c0-44 26-72 60-72s60 28 60 72v76l-17-14-17 14-17-14-17 14-17-14-17 14-17-14z"
        fill="var(--cl-ghost)"
      />
      <path
        d="M40 100c0-44 26-72 60-72"
        fill="none"
        stroke="#fff"
        strokeWidth="4"
        opacity=".7"
      />
      <Face mood={mood} />
      <circle cx="58" cy="114" r="8" fill="#ffb3c8" opacity=".8" />
      <circle cx="142" cy="114" r="8" fill="#ffb3c8" opacity=".8" />
      <path
        d="M32 108c-10-8-12-20-4-26"
        fill="none"
        stroke="var(--cl-ghost)"
        strokeWidth="10"
        strokeLinecap="round"
      />
    </svg>
  );
}
