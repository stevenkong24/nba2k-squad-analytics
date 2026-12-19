import type { ReactNode } from "react";

import { ApiError } from "../api/client";
import { Button } from "./Button";

export function Loading({ what }: { what: string }) {
  return (
    <p role="status" className="py-10 text-quiet">
      Loading {what}…
    </p>
  );
}

/** A whole-page message: nothing here yet, not built yet, not found. */
export function Notice({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  return (
    <div className="py-10">
      <h1 className="text-title">{title}</h1>
      <div className="mt-2 max-w-prose text-quiet">{children}</div>
    </div>
  );
}

export function Failure({
  error,
  onRetry,
}: {
  error: Error;
  onRetry: () => void;
}) {
  return (
    <div role="alert" className="py-10">
      <h1 className="text-title">This didn't load</h1>
      <p className="mt-2 max-w-prose text-danger">
        {error instanceof ApiError
          ? error.message
          : "Something unexpected went wrong."}
      </p>
      {error instanceof ApiError && error.requestId && (
        <p className="mt-1 text-note text-quiet">
          Reference for the server log: {error.requestId}
        </p>
      )}
      <Button look="main" onClick={onRetry} className="mt-4">
        Try again
      </Button>
    </div>
  );
}

/** Says what just succeeded. Keep it rendered with no text, so screen readers notice when the text appears. */
export function Success({ children }: { children?: ReactNode }) {
  return (
    <p role="status" className="my-2 min-h-6 text-win">
      {children}
    </p>
  );
}
