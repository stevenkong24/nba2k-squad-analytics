import { useId } from "react";
import { useLocation, useParams } from "react-router";

import { monthsOf } from "../published/answers";
import { readOnly } from "../published/mode";
import { useUrlState } from "../urlState";
import { Button } from "./Button";
import { selectLook } from "./select";
import { gamesLabel } from "./WinRange";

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
 * The published copy asks by the days themselves, so the reader's time zone doesn't matter, and has only whole months.
 */
export function rangeQuery(params: URLSearchParams): Record<string, string> {
  const from = params.get("from");
  const to = params.get("to");
  if (readOnly) return { ...(from && { from }), ...(to && { to }) };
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

const withMonths =
  /^\/squads\/[^/]+\/(players\/[^/]+|builds\/[^/]+|defence)\/?$/;

/** The months that the published copy has for this page. */
function useMonths() {
  const { squadId = "" } = useParams();
  const { pathname } = useLocation();
  return withMonths.test(pathname) ? monthsOf(squadId) : [];
}

/** True when the address asks the published copy for dates that it doesn't have. */
export function useUnpublishedDates() {
  const [params] = useUrlState();
  const months = useMonths();
  const { from, to } = rangeQuery(params);
  return (
    readOnly &&
    Boolean(from || to) &&
    !months.some((m) => m.from === from && m.to === to)
  );
}

/** Limits every statistic on the page to games played between two days. Games without a date are left out. */
export function DateRange() {
  const [params] = useUrlState();
  const from = params.get("from") ?? "";
  const to = params.get("to") ?? "";
  const months = useMonths();
  if (readOnly && months.length === 0) return null;
  return (
    <div
      role="group"
      aria-label="Dates played"
      className="flex flex-wrap items-end gap-3"
    >
      {readOnly ? <Months /> : <Days />}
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

function Months() {
  const id = useId();
  const [params, set] = useUrlState();
  const months = useMonths();
  return (
    <div>
      <label htmlFor={id} className="block text-note text-quiet">
        Games played in
      </label>
      <select
        id={id}
        value={params.get("from") ?? ""}
        onChange={(e) =>
          set({
            from: e.target.value,
            to: months.find((m) => m.from === e.target.value)?.to ?? "",
          })
        }
        className={selectLook}
      >
        <option value="">All games</option>
        {months.map((m) => (
          <option key={m.from} value={m.from}>
            {midnight(m.from).toLocaleDateString(undefined, {
              month: "long",
              year: "numeric",
            })}{" "}
            ({gamesLabel(m.games)})
          </option>
        ))}
      </select>
    </div>
  );
}

function Days() {
  const id = useId();
  const [params, set] = useUrlState();
  const from = params.get("from") ?? "";
  const to = params.get("to") ?? "";
  return (
    <>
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
    </>
  );
}
