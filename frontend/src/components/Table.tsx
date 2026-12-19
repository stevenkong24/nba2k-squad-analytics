import type { ReactNode } from "react";

import { pageSize, useUrlState } from "../urlState";
import { Button } from "./Button";

export type Column<T> = {
  key: string;
  label: string;
  /** What an abbreviated label stands for. */
  title?: string;
  /** Null or undefined is shown as "Not recorded". */
  cell: (row: T) => ReactNode;
  /** Set when the API can sort by this key: the direction of the first click. */
  sort?: "ascending" | "descending";
  numeric?: boolean;
};

/** A table whose first column names the row. Sorting and paging live in the URL, and the API does the work. */
export function Table<T>({
  label,
  columns,
  rows,
  rowKey,
  total,
}: {
  label: string;
  columns: Column<T>[];
  rows: T[];
  rowKey: (row: T) => string;
  /** How many rows exist on all pages. Leave it out when the rows are everything. */
  total?: number;
}) {
  const [params, set] = useUrlState();
  const sorted = params.get("sort") ?? "";
  const offset = Number(params.get("offset")) || 0;
  const align = (c: Column<T>) => (c.numeric ? "text-right" : "text-left");

  const header = (c: Column<T>) => {
    const direction: Column<T>["sort"] =
      sorted === c.key
        ? "ascending"
        : sorted === `-${c.key}`
          ? "descending"
          : undefined;
    const text = c.title ? (
      <abbr title={c.title} className="no-underline">
        {c.label}
      </abbr>
    ) : (
      c.label
    );
    if (!c.sort) return { direction, content: text };
    const next = direction
      ? direction === "ascending"
        ? "descending"
        : "ascending"
      : c.sort;
    return {
      direction,
      content: (
        <button
          type="button"
          onClick={() =>
            set({ sort: next === "ascending" ? c.key : `-${c.key}` })
          }
          className="min-h-11 cursor-pointer hover:text-ink"
        >
          {text}
          <span aria-hidden="true" className="inline-block w-4 text-center">
            {direction && (direction === "ascending" ? "▲" : "▼")}
          </span>
        </button>
      ),
    };
  };

  return (
    <>
      <div
        role="region"
        aria-label={label}
        tabIndex={0}
        className="relative overflow-x-auto"
      >
        <table className="w-full">
          <thead className="text-note text-quiet">
            <tr>
              {columns.map((c) => {
                const { direction, content } = header(c);
                return (
                  <th
                    key={c.key}
                    scope="col"
                    aria-sort={direction}
                    className={`px-3 py-2 font-medium whitespace-nowrap first:pl-0 last:pr-0 ${align(c)}`}
                  >
                    {content}
                  </th>
                );
              })}
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => (
              <tr key={rowKey(row)} className="border-t border-line">
                {columns.map((c, i) => {
                  const content = c.cell(row) ?? (
                    <span className="text-quiet">Not recorded</span>
                  );
                  const look = `px-3 py-2 first:pl-0 last:pr-0 ${align(c)}`;
                  return i === 0 ? (
                    <th key={c.key} scope="row" className={look}>
                      {content}
                    </th>
                  ) : (
                    <td key={c.key} className={look}>
                      {content}
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {total !== undefined && (total > pageSize || offset > 0) && (
        <nav
          aria-label={`${label} pages`}
          className="mt-3 flex items-center gap-3"
        >
          <Button
            disabled={offset === 0}
            onClick={() =>
              set({ offset: String(Math.max(0, offset - pageSize)) })
            }
          >
            Previous
          </Button>
          <Button
            disabled={offset + rows.length >= total}
            onClick={() => set({ offset: String(offset + pageSize) })}
          >
            Next
          </Button>
          <p role="status" className="text-quiet tabular-nums">
            {rows.length > 0
              ? `${offset + 1}–${offset + rows.length} of ${total}`
              : `Nothing on this page. ${total} in total`}
          </p>
        </nav>
      )}
    </>
  );
}
