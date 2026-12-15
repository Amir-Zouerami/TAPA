import { Component, type ReactNode, type ErrorInfo } from 'react';

import { TappyMascot } from './TappyMascot';

interface ErrorBoundaryProps {
  children: ReactNode;
}

interface ErrorBoundaryState {
  error: Error | null;
}

/**
 * Top-level React error boundary preventing unhandled render exceptions
 * (such as malformed persisted snapshots) from blanking the desktop shell.
 */
export class ErrorBoundary extends Component<
  ErrorBoundaryProps,
  ErrorBoundaryState
> {
  state: ErrorBoundaryState = { error: null };

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('TAPA render error caught by ErrorBoundary:', error, info);
  }

  render() {
    if (this.state.error) {
      return (
        <div className="flex h-screen flex-col items-center justify-center gap-3 bg-canvas p-6 text-center text-ink">
          <TappyMascot mood="error" className="h-20 w-20" />
          <div className="text-sm font-semibold text-rose-400">
            Something went wrong while rendering TAPA
          </div>
          <div className="max-w-lg rounded border border-line bg-surface px-3 py-2 font-mono text-xs text-muted">
            {this.state.error.message}
          </div>
          <button
            type="button"
            onClick={() => {
              this.setState({ error: null });
            }}
            className="rounded-md bg-accent px-3 py-1.5 text-xs font-medium text-white hover:opacity-90"
          >
            Recover View
          </button>
        </div>
      );
    }

    return this.props.children;
  }
}
