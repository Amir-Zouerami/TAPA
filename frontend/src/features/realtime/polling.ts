import { MAX_POLL_FAILURES } from './constants';

interface PollOptions<T> {
  intervalMs: number;
  fetch: () => Promise<T>;
  onValue: (value: T) => void;
  /** Called once, after `maxFailures` consecutive rejections, then polling stops. */
  onGiveUp: (err: unknown) => void;
  maxFailures?: number;
}

/**
 * Starts an interval poller that never overlaps requests, ignores results
 * arriving after `stop`, and gives up after repeated failures instead of
 * hammering a backend that is no longer answering. Returns the stop function.
 */
export function startPolling<T>({
  intervalMs,
  fetch,
  onValue,
  onGiveUp,
  maxFailures = MAX_POLL_FAILURES,
}: PollOptions<T>): () => void {
  let active = true;
  let inflight = false;
  let failures = 0;

  const timer = setInterval(() => {
    if (inflight) return;

    inflight = true;

    fetch()
      .then((value) => {
        failures = 0;

        if (active) onValue(value);
      })
      .catch((err: unknown) => {
        failures += 1;

        if (active && failures >= maxFailures) {
          active = false;
          clearInterval(timer);
          onGiveUp(err);
        }
      })
      .finally(() => {
        inflight = false;
      });
  }, intervalMs);

  return () => {
    active = false;
    clearInterval(timer);
  };
}
