import {
  Link,
  NavLink,
  Outlet,
  useLocation,
  useNavigate,
  useParams,
} from "react-router";

import type { Squad } from "../api/client";
import { publishedAt } from "../published/answers";
import { readOnly } from "../published/mode";
import { QuickAdd } from "../pages/import/QuickAdd";
import { sections } from "../sections";
import { Button } from "./Button";
import { useUnpublishedDates } from "./DateRange";
import { Icon } from "./Icon";
import { Notice } from "./states";
import { useUrlState } from "../urlState";

function SectionLinks({ squad }: { squad: Squad }) {
  const { pathname } = useLocation();
  // Add game leads to Import, so the menu leaves it out.
  const shown = sections.filter(({ path }) => path !== "import");
  return shown.map(({ path, label }) => (
    <li key={path}>
      <NavLink
        // An address may end in a slash, and the Overview is current only when both agree.
        to={`/squads/${squad.id}${path || pathname.endsWith("/") ? `/${path}` : ""}`}
        end={path === ""}
        className="group flex min-h-11 items-center gap-3 border-l-3 border-transparent focus-visible:-outline-offset-2 forced-colors:not-aria-[current]:border-[Canvas] px-4 text-quiet hover:bg-raised hover:text-ink aria-[current]:border-accent aria-[current]:bg-raised aria-[current]:font-semibold aria-[current]:text-ink"
      >
        <span className="group-aria-[current]:text-accent">
          <Icon name={path} />
        </span>
        {label}
      </NavLink>
    </li>
  ));
}

/** Stands in for the page, so numbers for all games are never taken for those dates. */
function UnpublishedDates() {
  const [, set] = useUrlState();
  return (
    <Notice title="These dates aren't in the published copy">
      <p>
        Players, builds and Defence have whole months here, and every other page
        has all games only. Look other dates up in the app itself.
      </p>
      <Button className="mt-4" onClick={() => set({ from: "", to: "" })}>
        Show all games
      </Button>
    </Notice>
  );
}

/** The rail or header, with the navigation, around every page of one squad. */
export function Shell({ squads }: { squads: Squad[] }) {
  const { squadId } = useParams();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const unpublished = useUnpublishedDates();
  const squad = squads.find((s) => s.id === squadId);
  if (!squad)
    return (
      <main className="mx-auto max-w-7xl px-4 sm:px-6">
        <Notice title="Squad not found">
          <Link to="/" className="text-accent underline underline-offset-4">
            Go to your squad
          </Link>
        </Notice>
      </main>
    );
  return (
    <div className="lg:grid lg:grid-cols-[13rem_minmax(0,1fr)]">
      <a
        href="#content"
        className="sr-only rounded-control bg-accent px-4 py-2 text-on-mark focus:not-sr-only focus:absolute focus:z-20"
      >
        Skip to content
      </a>
      <header className="flex flex-wrap items-center justify-between gap-x-3 gap-y-2 border-b border-line bg-panel px-4 py-3 sm:px-6 lg:sticky lg:top-0 lg:h-dvh lg:flex-col lg:flex-nowrap lg:items-stretch lg:justify-start lg:gap-y-5 lg:overflow-y-auto lg:border-r lg:border-b-0 lg:px-0 lg:py-6">
        {squads.length > 1 ? (
          <select
            aria-label="Squad"
            value={squad.id}
            onChange={(e) => void navigate(`/squads/${e.target.value}`)}
            className="min-h-11 figure max-w-60 rounded-control border border-control bg-panel px-3 text-section hover:border-accent lg:mx-4"
          >
            {squads.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        ) : (
          <p className="figure min-w-0 text-title wrap-anywhere lg:px-4">
            {squad.name}
          </p>
        )}
        <nav aria-label="Sections">
          <ul className="hidden lg:block">
            <SectionLinks squad={squad} />
          </ul>
          {/* The key closes the menu after each navigation. */}
          <details key={pathname} className="lg:hidden">
            <summary className="flex min-h-11 cursor-pointer items-center rounded-control border border-control px-4">
              Menu
            </summary>
            <ul className="absolute right-4 z-10 mt-1 w-48 rounded-control border border-control bg-panel py-2">
              <SectionLinks squad={squad} />
            </ul>
          </details>
        </nav>
        {/* The import pages have their own upload and their own Add game. */}
        {!readOnly && !pathname.includes("/import") && (
          <div className="lg:grid lg:px-4">
            <QuickAdd key={squad.id} squad={squad} />
          </div>
        )}
      </header>
      <div className="mx-auto w-full max-w-7xl min-w-0 px-4 pb-10 sm:px-6 xl:px-10">
        <main id="content" tabIndex={-1} className="outline-none">
          {unpublished ? <UnpublishedDates /> : <Outlet context={squad} />}
        </main>
        {readOnly && (
          <footer className="border-t border-line pt-3 text-note text-quiet">
            Published {new Date(publishedAt() ?? "").toLocaleString()}. Newer
            games appear after the next update.
          </footer>
        )}
      </div>
    </div>
  );
}
