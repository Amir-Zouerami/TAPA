interface SwitchProps {
  checked: boolean;
  onChange: (next: boolean) => void;
  /** Accessible name; the visible label usually sits beside the switch. */
  label: string;
  disabled?: boolean;
  className?: string;
}

/**
 * The one on/off switch used across TAPA. A 38×22 pill: the off track is sunk in
 * (inset shadow), the on track glows in the accent colour, and the white knob
 * springs across and squeezes wider while pressed. A tick or cross on the track
 * says the state in shape as well as colour.
 */
export function Switch({
  checked,
  onChange,
  label,
  disabled = false,
  className = '',
}: SwitchProps) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      disabled={disabled}
      onClick={() => {
        onChange(!checked);
      }}
      className={`group/sw relative inline-block h-[22px] w-[38px] p-0 align-middle shrink-0 cursor-pointer rounded-full transition-[background-color,box-shadow] duration-200 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:cursor-not-allowed disabled:opacity-45 ${
        checked
          ? 'bg-accent shadow-[0_0_0_1px_color-mix(in_srgb,var(--cl-accent)_60%,black),0_2px_10px_color-mix(in_srgb,var(--cl-accent)_45%,transparent)]'
          : 'bg-line-strong shadow-[inset_0_1px_3px_rgb(0_0_0/0.35)] hover:brightness-110'
      } ${className}`}
    >
      <svg
        aria-hidden
        viewBox="0 0 10 10"
        className={`pointer-events-none absolute top-1/2 left-[9px] h-[9px] w-[9px] -translate-y-1/2 text-white transition-opacity duration-200 ${
          checked ? 'opacity-90' : 'opacity-0'
        }`}
      >
        <path
          d="M1.5 5.5 4 8 8.5 2"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.8"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </svg>
      <svg
        aria-hidden
        viewBox="0 0 10 10"
        className={`pointer-events-none absolute top-1/2 right-[9px] h-[8px] w-[8px] -translate-y-1/2 text-muted transition-opacity duration-200 ${
          checked ? 'opacity-0' : 'opacity-70'
        }`}
      >
        <path
          d="M2 2l6 6M8 2 2 8"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.6"
          strokeLinecap="round"
        />
      </svg>
      <span
        className={`pointer-events-none absolute top-1/2 left-[3px] h-4 -translate-y-1/2 rounded-full bg-white shadow-[0_1px_3px_rgb(0_0_0/0.4)] transition-[translate,width] duration-300 ease-[cubic-bezier(0.34,1.56,0.64,1)] ${
          checked
            ? 'w-4 translate-x-[16px] group-active/sw:w-5 group-active/sw:translate-x-[12px]'
            : 'w-4 translate-x-0 group-active/sw:w-5'
        }`}
      />
    </button>
  );
}

interface SwitchRowProps extends Omit<SwitchProps, 'label' | 'className'> {
  label: string;
  description?: string;
}

/** A switch with its label and a line of explanation, the shape settings pages use. */
export function SwitchRow({
  label,
  description,
  ...switchProps
}: SwitchRowProps) {
  return (
    <div className="flex items-center justify-between gap-4 border-b border-line py-3.5 last:border-b-0">
      <div className="min-w-0">
        <div className="text-[13.5px] font-semibold text-ink">{label}</div>
        {description && (
          <div className="mt-0.5 text-[12.5px] text-muted">{description}</div>
        )}
      </div>
      <Switch label={label} {...switchProps} />
    </div>
  );
}
