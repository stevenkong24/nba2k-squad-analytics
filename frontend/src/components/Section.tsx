import type { UseQueryResult } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { Button } from "./Button";
import { Loading } from "./states";

/** A part of a page with its own data, so that its failure leaves the rest usable. */
export function Section<T>({
  title,
  note,
  query,
  children,
}: {
  title: string;
  note?: ReactNode;
  query: UseQueryResult<T>;
  children: (data: T) => ReactNode;
}) {
  return (
    <section className="min-w-0">
      <h2 className="text-section">{title}</h2>
      {note && <div className="max-w-prose text-note text-quiet">{note}</div>}
      <div className="mt-2">
        {query.data !== undefined ? (
          children(query.data)
        ) : query.error ? (
          <div role="alert" className="border-t border-line py-3">
            <p className="mb-2 text-danger">
              This part didn't load. {query.error.message}
            </p>
            <Button onClick={() => void query.refetch()}>Try again</Button>
          </div>
        ) : (
          <Loading what={title.toLowerCase()} />
        )}
      </div>
    </section>
  );
}
