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
  /** Set when the table can be sorted by this key: the direction of the first click. */
  sort?: "ascending" | "descending";
  /** Sorts in the browser, for a table that holds every row. Without it the API sorts. Missing values come last. */
  value?: (row: T) => string | number | null | undefined;
  numeric?: boolean;
};

/** A table whose first column names the row. Sorting and paging live in the URL. The API does the work, except for columns with a value. */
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

  const by = columns.find((c) => c.value && sorted.replace(/^-/, "") === c.key);
  const shown = by?.value
    ? inOrder(rows, by.value, sorted.startsWith("-"))
    : rows;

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
          <span
            aria-hidden="true"
            className="inline-block w-4 text-center text-accent"
          >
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
        className="relative overflow-x-auto border-y border-line"
      >
        <table className="w-full">
          <thead className="bg-panel text-note text-quiet">
            <tr>
              {columns.map((c) => {
                const { direction, content } = header(c);
                return (
                  <th
                    key={c.key}
                    scope="col"
                    aria-sort={direction}
                    className={`px-3 py-2 font-medium whitespace-nowrap ${direction ? "text-ink" : ""} ${align(c)}`}
                  >
                    {content}
                  </th>
                );
              })}
            </tr>
          </thead>
          <tbody>
            {shown.map((row) => (
              <tr
                key={rowKey(row)}
                className="group border-t border-line hover:bg-panel"
              >
                {columns.map((c, i) => {
                  const content = c.cell(row) ?? (
                    <span className="text-quiet">Not recorded</span>
                  );
                  const look = `px-3 py-2 ${align(c)} ${c.numeric ? "data" : ""} ${i === 0 ? "border-l-2 border-transparent group-hover:border-accent" : ""}`;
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
          <p role="status" className="data text-note text-quiet">
            {rows.length > 0
              ? `${offset + 1}–${offset + rows.length} of ${total}`
              : `Nothing on this page. ${total} in total`}
          </p>
        </nav>
      )}
    </>
  );
}

function inOrder<T>(
  rows: T[],
  value: NonNullable<Column<T>["value"]>,
  descending: boolean,
) {
  return rows.toSorted((a, b) => {
    const x = value(a) ?? null;
    const y = value(b) ?? null;
    if (x === null || y === null)
      return Number(x === null) - Number(y === null);
    const order =
      typeof x === "string" ? x.localeCompare(String(y)) : x - Number(y);
    return descending ? -order : order;
  });
}
