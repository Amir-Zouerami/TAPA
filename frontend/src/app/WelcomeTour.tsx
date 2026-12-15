import { useState, useEffect, useCallback } from 'react';

import { TappyMascot } from '@/shared/ui/TappyMascot';

const WELCOMED_KEY = 'tapa:welcomed';

interface TourStep {
  title: string;
  body: string;
  selector: string;
}

const TOUR_STEPS: readonly TourStep[] = [
  {
    title: 'Your workspace',
    body: 'Switch workspaces, filter requests, and jump between pages from the sidebar.',
    selector: '[data-tour="workspace"]',
  },
  {
    title: 'Command Palette',
    body: 'Press Ctrl+P or Ctrl+K anywhere to search requests, environments, or commands. Press Ctrl+P again to go back.',
    selector: '[data-tour="palette"]',
  },
  {
    title: 'Environments',
    body: 'Switch active variables and secrets quickly with Ctrl+Alt+1..9, or manage them from the menu.',
    selector: '[data-tour="env"]',
  },
  {
    title: 'Navigation & shortcuts',
    body: 'Move across Collections, Streams & Mock, Environments, History, OpenAPI & Sync, Guide, and Settings with Ctrl+1..5, F1, and Ctrl+, .',
    selector: '[data-tour="nav"]',
  },
  {
    title: 'Address bar',
    body: 'Pick an HTTP method, type your URL with {{variables}}, and hover any variable to inspect or edit it in place.',
    selector: '[data-tour="urlbar"]',
  },
  {
    title: 'Send with Ctrl+Enter',
    body: 'Execute requests right from the keyboard. Your active response tab stays put so you never lose your place.',
    selector: '[data-tour="send"]',
  },
  {
    title: 'Keyboard-first status bar',
    body: 'Active workspace, environment, storage backend, and quick shortcut reminders stay visible at the bottom.',
    selector: '[data-tour="statusbar"]',
  },
];

function shouldAutoShowWelcome(): boolean {
  if (import.meta.env.MODE === 'test') return false;
  if (import.meta.env.DEV) return true;

  try {
    return window.localStorage.getItem(WELCOMED_KEY) !== '1';
  } catch {
    return false;
  }
}

function markWelcomed(): void {
  try {
    window.localStorage.setItem(WELCOMED_KEY, '1');
  } catch {
    // Ignore storage quota / privacy mode failures.
  }
}

/**
 * First-launch Welcome screen with Tappy and a 7-step spotlight tour.
 * Shown automatically once in production (and every launch in development),
 * and replayable from Settings → Help or the Command Palette.
 */
export function WelcomeTour() {
  const [phase, setPhase] = useState<'closed' | 'welcome' | 'tour'>(() =>
    shouldAutoShowWelcome() ? 'welcome' : 'closed',
  );
  const [stepIdx, setStepIdx] = useState(0);
  const [rect, setRect] = useState<DOMRect | null>(null);

  const closeAll = useCallback(() => {
    markWelcomed();
    setPhase('closed');
  }, []);

  // Allow replay from Settings -> Help or Command Palette.
  useEffect(() => {
    const onReplay = () => {
      setStepIdx(0);
      setPhase('welcome');
    };
    window.addEventListener('tapa:replay-welcome', onReplay);
    return () => {
      window.removeEventListener('tapa:replay-welcome', onReplay);
    };
  }, []);

  // Measure target rect for the current spotlight step.
  useEffect(() => {
    if (phase !== 'tour') return;

    const step = TOUR_STEPS[stepIdx];
    if (!step) return;

    const measure = () => {
      const el = document.querySelector(step.selector);
      setRect(el ? el.getBoundingClientRect() : null);
    };

    measure();
    window.addEventListener('resize', measure);
    return () => {
      window.removeEventListener('resize', measure);
    };
  }, [phase, stepIdx]);

  // Escape skips tour or closes welcome screen.
  useEffect(() => {
    if (phase === 'closed') return;

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        closeAll();
      } else if (phase === 'tour' && e.key === 'ArrowRight') {
        e.preventDefault();
        if (stepIdx < TOUR_STEPS.length - 1) {
          setStepIdx((i) => i + 1);
        }
      } else if (phase === 'tour' && e.key === 'ArrowLeft') {
        e.preventDefault();
        if (stepIdx > 0) {
          setStepIdx((i) => i - 1);
        }
      }
    };

    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => {
      window.removeEventListener('keydown', onKeyDown, { capture: true });
    };
  }, [phase, stepIdx, closeAll]);

  if (phase === 'closed') return null;

  if (phase === 'welcome') {
    return (
      <div
        role="dialog"
        aria-modal="true"
        aria-label="Welcome to TAPA"
        className="fixed inset-0 z-[100] flex items-center justify-center bg-[var(--cl-overlay)] p-6 backdrop-blur-sm"
      >
        <div className="w-full max-w-[540px] rounded-[22px] border border-line-strong bg-surface px-10 pt-11 pb-8 text-center shadow-modal">
          <TappyMascot className="mx-auto h-[132px] w-[132px] animate-[cl-float_3.6s_ease-in-out_infinite]" />
          <h1 className="mt-3 text-[34px] font-extrabold tracking-[-0.03em] text-ink">
            Welcome to TAPA
          </h1>
          <p className="mx-auto mt-2 max-w-[390px] text-[14px] leading-relaxed text-muted">
            Your APIs. Your machine. A calm, fast, keyboard-first HTTP and
            realtime client with local storage and no bloat.
          </p>
          <div className="mt-6 flex items-center justify-center gap-3">
            <button
              type="button"
              autoFocus
              onClick={() => {
                setStepIdx(0);
                setPhase('tour');
              }}
              className="inline-flex h-[46px] items-center gap-2.5 rounded-[10px] bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-7 text-[15px] font-extrabold text-white shadow-[0_6px_18px_color-mix(in_srgb,var(--cl-send-a)_35%,transparent)] transition-all hover:brightness-110"
            >
              <span>Enter TAPA</span>
              <kbd className="rounded-[5px] bg-white/20 px-1.5 py-0.5 font-mono text-[10.5px] font-semibold text-white">
                Enter
              </kbd>
            </button>
          </div>
          <small className="mt-3.5 block text-[12px] text-muted">
            Shown the first time only.
          </small>
          <button
            type="button"
            onClick={closeAll}
            className="mt-2 text-[12px] font-semibold text-muted transition-colors hover:text-ink"
          >
            Skip tour
          </button>
        </div>
      </div>
    );
  }

  const step = TOUR_STEPS[stepIdx] ?? TOUR_STEPS[0];
  if (!step) return null;

  const isLast = stepIdx === TOUR_STEPS.length - 1;
  const pad = 6;
  const spotStyle = rect
    ? {
        top: Math.max(4, rect.top - pad),
        left: Math.max(4, rect.left - pad),
        width: rect.width + pad * 2,
        height: rect.height + pad * 2,
      }
    : undefined;

  const cardTop = rect
    ? rect.bottom + 210 > window.innerHeight
      ? Math.max(16, rect.top - 190)
      : rect.bottom + 14
    : Math.max(80, window.innerHeight / 2 - 90);
  const cardLeft = rect
    ? Math.min(window.innerWidth - 350, Math.max(16, rect.left))
    : Math.max(16, window.innerWidth / 2 - 165);

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={`Tour step ${String(stepIdx + 1)}: ${step.title}`}
      className="fixed inset-0 z-[105]"
    >
      {spotStyle ? (
        <div
          style={spotStyle}
          className="pointer-events-none fixed rounded-xl shadow-[0_0_0_9999px_rgba(6,8,14,0.62),0_0_0_2px_var(--cl-accent)] transition-all duration-300"
        />
      ) : (
        <div className="fixed inset-0 bg-black/60" />
      )}

      <div
        style={{ top: cardTop, left: cardLeft }}
        className="fixed z-[110] w-[330px] rounded-[14px] border border-line-strong bg-surface p-4.5 shadow-modal transition-all duration-300"
      >
        <div className="text-[10.5px] font-bold tracking-[0.08em] text-accent uppercase">
          Step {stepIdx + 1} of {TOUR_STEPS.length}
        </div>
        <h4 className="mt-1 text-[15px] font-extrabold text-ink">
          {step.title}
        </h4>
        <p className="mt-1 text-[13px] leading-relaxed text-muted">
          {step.body}
        </p>

        <div className="mt-4 flex items-center gap-2">
          <div className="mr-auto flex gap-1">
            {TOUR_STEPS.map((s, idx) => (
              <span
                key={s.title}
                className={`h-1.5 rounded-full transition-all ${
                  idx === stepIdx ? 'w-4 bg-accent' : 'w-1.5 bg-line-strong'
                }`}
              />
            ))}
          </div>
          <button
            type="button"
            onClick={closeAll}
            className="px-2 py-1 text-[12px] font-semibold text-muted hover:text-ink"
          >
            Skip tour
          </button>
          {stepIdx > 0 && (
            <button
              type="button"
              onClick={() => {
                setStepIdx((i) => Math.max(0, i - 1));
              }}
              className="h-8 rounded-lg border border-line-strong px-2.5 text-[12px] font-bold text-ink hover:bg-sunken"
            >
              Back
            </button>
          )}
          <button
            type="button"
            autoFocus
            onClick={() => {
              if (isLast) {
                closeAll();
              } else {
                setStepIdx((i) => i + 1);
              }
            }}
            className="h-8 rounded-lg bg-[linear-gradient(135deg,var(--cl-send-a),var(--cl-send-b))] px-3 text-[12px] font-bold text-white hover:brightness-110"
          >
            {isLast ? 'Done' : 'Next'}
          </button>
        </div>
      </div>
    </div>
  );
}
