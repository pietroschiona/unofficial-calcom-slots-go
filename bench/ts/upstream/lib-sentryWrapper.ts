// Harness shim for @calcom/lib/sentryWrapper.
//
// Upstream wraps getSlots with Sentry reporting. When neither
// NEXT_PUBLIC_SENTRY_DSN nor SENTRY_TRACES_SAMPLE_RATE is set, upstream's
// withReporting calls the wrapped function through unchanged; this shim is
// exactly that branch, so the oracle exercises the same code path as an
// installation without Sentry. slots.ts itself stays byte-identical.
export const withReporting = <T extends (...args: never[]) => unknown>(fn: T, _name: string): T => {
  return ((...args: never[]) => fn(...args)) as T;
};
