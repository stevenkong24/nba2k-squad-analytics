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
import { Notice } from "./states";
import { useUrlState } from "../urlState";

function SectionLinks({ squad }: { squad: Squad }) {
  // Add game leads to Import, so the menu leaves it out.
  const shown = sections.filter(({ path }) => path !== "import");
  return shown.map(({ path, label }) => (
    <li key={path}>
      <NavLink
        to={`/squads/${squad.id}/${path}`}
        end={path === ""}
        className="flex min-h-11 items-center rounded-control px-2.5 text-quiet hover:text-ink aria-[current]:font-semibold aria-[current]:text-accent"
      >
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

/** Header and navigation around every page of one squad. */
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
    <div className="mx-auto max-w-7xl px-4 pb-10 sm:px-6">
      <a
        href="#content"
        className="sr-only rounded-control bg-accent px-4 py-2 text-on-accent focus:not-sr-only focus:absolute focus:z-20"
      >
        Skip to content
      </a>
      <header className="flex flex-wrap items-center justify-between gap-x-6 gap-y-2 py-3">
        {squads.length > 1 ? (
          <select
            aria-label="Squad"
            value={squad.id}
            onChange={(e) => void navigate(`/squads/${e.target.value}`)}
            className="min-h-11 max-w-60 rounded-control border border-control bg-panel px-3 text-section font-bold"
          >
            {squads.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        ) : (
          <p className="text-title font-bold [font-stretch:78%]">
            {squad.name}
          </p>
        )}
        <nav aria-label="Sections">
          <ul className="hidden lg:flex">
            <SectionLinks squad={squad} />
          </ul>
          {/* The key closes the menu after each navigation. */}
          <details key={pathname} className="lg:hidden">
            <summary className="flex min-h-11 cursor-pointer items-center rounded-control border border-control px-4">
              Menu
            </summary>
            <ul className="absolute right-4 z-10 mt-1 w-48 rounded-control border border-control bg-raised p-2">
              <SectionLinks squad={squad} />
            </ul>
          </details>
        </nav>
        {/* The import pages have their own upload and their own Add game. */}
        {!readOnly && !pathname.includes("/import") && (
          <QuickAdd key={squad.id} squad={squad} />
        )}
      </header>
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
  );
}
