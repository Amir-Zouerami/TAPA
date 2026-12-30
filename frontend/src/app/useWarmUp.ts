import { useEffect } from 'react';

import { WARM_UP_LANGS, warmUpLanguage } from '@/shared/lib/shiki';

type Idle = (run: () => void) => void;

const whenIdle: Idle = (run) => {
  if (typeof window.requestIdleCallback === 'function') {
    window.requestIdleCallback(run, { timeout: 3000 });
  } else {
    window.setTimeout(run, 250);
  }
};

/**
 * Once the app has booted, loads the syntax highlighter and the code editor in
 * the background, one small step per idle moment, so the first "Generate code",
 * response view or script editor does not make the user wait. Boot itself is
 * never delayed: nothing starts until the workspace is on screen.
 */
export function useWarmUp(ready: boolean) {
  useEffect(() => {
    if (!ready) return;

    let cancelled = false;
    const steps: (() => Promise<unknown>)[] = [
      ...WARM_UP_LANGS.map((lang) => () => warmUpLanguage(lang)),
      () => import('@/shared/ui/CodeEditor'),
    ];

    const next = () => {
      const step = steps.shift();
      if (cancelled || !step) return;

      whenIdle(() => {
        if (cancelled) return;
        // A failed warm-up only means that piece loads on first use, as before.
        void step()
          .catch(() => undefined)
          .then(next);
      });
    };
    next();

    return () => {
      cancelled = true;
    };
  }, [ready]);
}
