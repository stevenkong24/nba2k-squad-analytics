import { useId } from "react";

import { readOnly } from "../published/mode";
import { useUrlState } from "../urlState";
import { Button } from "./Button";
import { selectLook } from "./select";

/** A day as the address writes it, in the browser's time zone. */
const day = (d: Date) =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;

/** Local midnight at the start of a YYYY-MM-DD day, plus some days. */
const midnight = (text: string, plus = 0) => {
  const [y, m, d] = text.split("-").map(Number);
  return new Date(y ?? 0, (m ?? 1) - 1, (d ?? 1) + plus);
};

const valid = (text: string | null): text is string =>
  !!text && /^\d{4}-\d\d-\d\d$/.test(text) && day(midnight(text)) === text;

/**
 * The API's from and to for the days in the address, which include both ends. Weeks and months are the browser's own.
 * The published copy has only the answers it recorded, so it never asks for a range.
 */
export function rangeQuery(params: URLSearchParams): Record<string, string> {
  if (readOnly) return {};
  const from = params.get("from");
  const to = params.get("to");
  return {
    ...(valid(from) && { from: midnight(from).toISOString() }),
    ...(valid(to) && { to: midnight(to, 1).toISOString() }),
  };
}

export function thisWeek(now = new Date()) {
  const monday = new Date(
    now.getFullYear(),
    now.getMonth(),
    now.getDate() - ((now.getDay() + 6) % 7),
  );
  return {
    from: day(monday),
    to: day(
      new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + 6),
    ),
  };
}

export function thisMonth(now = new Date()) {
  return {
    from: day(new Date(now.getFullYear(), now.getMonth(), 1)),
    to: day(new Date(now.getFullYear(), now.getMonth() + 1, 0)),
  };
}

/** Whether the page is limited to some dates. */
export function useDated() {
  const [params] = useUrlState();
  return Object.keys(rangeQuery(params)).length > 0;
}

/** Limits every statistic on the page to games played between two days. Games without a date are left out. */
export function DateRange() {
  const id = useId();
  const [params, set] = useUrlState();
  if (readOnly) return null;
  const from = params.get("from") ?? "";
  const to = params.get("to") ?? "";
  return (
    <div
      role="group"
      aria-label="Dates played"
      className="flex flex-wrap items-end gap-3"
    >
      {(
        [
          ["from", "From", from],
          ["to", "To", to],
        ] as const
      ).map(([name, label, value]) => (
        <div key={name}>
          <label htmlFor={id + name} className="block text-note text-quiet">
            {label}
          </label>
          <input
            id={id + name}
            type="date"
            value={value}
            max={name === "from" ? to || undefined : undefined}
            min={name === "to" ? from || undefined : undefined}
            onChange={(e) => set({ [name]: e.target.value })}
            className={selectLook}
          />
        </div>
      ))}
      <Button onClick={() => set(thisWeek())}>This week</Button>
      <Button onClick={() => set(thisMonth())}>This month</Button>
      {(from || to) && (
        <Button onClick={() => set({ from: "", to: "" })}>All games</Button>
      )}
      {(from || to) && (
        <p className="basis-full text-note text-quiet">
          Only games played{" "}
          {from && `from ${midnight(from).toLocaleDateString()}`}
          {from && to && " "}
          {to && `to ${midnight(to).toLocaleDateString()}`}. Games without a
          date are left out, and every sample is counted again, so fewer than 5
          games is not ranked.
        </p>
      )}
    </div>
  );
}
