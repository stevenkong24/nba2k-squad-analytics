import type { ReactNode } from "react";
import { Link } from "react-router";

import { useUrlState } from "../urlState";

/** Splits a long page. The tab is in the address and the first one is the default. Only the chosen tab loads. */
export function Tabs({
  label,
  tabs,
  keep,
}: {
  /** Names the page for a screen reader. */
  label: string;
  tabs: { view: string; label: string; content: ReactNode }[];
  /** What stays in the address when the tab changes. */
  keep: string[];
}) {
  const [params] = useUrlState();
  const current = tabs.find((t) => t.view === params.get("view")) ?? tabs[0];
  const to = (view: string) => {
    const next = new URLSearchParams(
      [...params].filter(([key]) => keep.includes(key)),
    );
    if (view !== tabs[0]?.view) next.set("view", view);
    return `?${next}`;
  };
  return (
    <div className="grid grid-cols-1 gap-6">
      <nav aria-label={label} className="border-b border-line">
        <ul className="flex flex-wrap gap-x-6">
          {tabs.map(({ view, label }) => (
            <li key={view}>
              <Link
                to={to(view)}
                aria-current={view === current?.view ? "page" : undefined}
                className="-mb-px flex min-h-11 items-center border-b-2 border-transparent forced-colors:not-aria-[current]:border-[Canvas] text-quiet hover:text-ink hover:border-control aria-[current]:border-accent aria-[current]:font-semibold aria-[current]:text-ink"
              >
                {label}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
      <div key={current?.view} className="grid grid-cols-1 gap-9">
        {current?.content}
      </div>
    </div>
  );
}
