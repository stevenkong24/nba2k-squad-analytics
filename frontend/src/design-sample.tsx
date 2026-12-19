// Issue #66: one screen with invented data, for the owner to approve. It is not part of the production build.
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "./index.css";

const sections = [
  "Overview",
  "Players",
  "Builds",
  "Games",
  "Lineups",
  "Defence",
  "Optimiser",
  "Import",
  "Settings",
];

type Lineup = {
  members: [position: string, player: string, build: string][];
  wins: number;
  losses: number;
  low: number;
  high: number;
  adjusted: number | null;
  margin: string;
  rating: string | null;
  tier: "High" | "Moderate" | "Low" | "Too few games";
};

const lineups: Lineup[] = [
  {
    members: [
      ["PG", "Ayo", "Floor General"],
      ["SG", "Bex", "Corner Sniper"],
      ["PF", "Cruz", "Glass Wall"],
      ["C", "Dev", "Rim Lock"],
    ],
    wins: 22,
    losses: 11,
    low: 49.6,
    high: 80.2,
    adjusted: 65.4,
    margin: "+5.8",
    rating: "118",
    tier: "High",
  },
  {
    members: [
      ["PG", "Bex", "Slasher"],
      ["SG", "Ayo", "Floor General"],
      ["SF", "Cruz", "Point Forward"],
      ["C", "Dev", "Rim Lock"],
    ],
    wins: 11,
    losses: 8,
    low: 36.3,
    high: 76.9,
    adjusted: 59.1,
    margin: "+1.4",
    rating: "111",
    tier: "Moderate",
  },
  {
    members: [
      ["PG", "Ayo", "Two-Way Slasher"],
      ["SG", "Bex", "Corner Sniper"],
      ["SF", "Dev", "Stretch Big"],
      ["C", "Cruz", "Glass Wall"],
    ],
    wins: 3,
    losses: 5,
    low: 13.7,
    high: 69.4,
    adjusted: 50.7,
    margin: "−4.3",
    rating: null,
    tier: "Low",
  },
  {
    members: [
      ["PG", "Cruz", "Point Forward"],
      ["SG", "Bex", "Slasher"],
      ["PF", "Ayo", "Two-Way Slasher"],
      ["C", "Dev", "Rim Lock"],
    ],
    wins: 2,
    losses: 0,
    low: 34.2,
    high: 100,
    adjusted: null,
    margin: "+9.0",
    rating: null,
    tier: "Too few games",
  },
];

const players: [string, number, string, string, string, string | null][] = [
  ["Ayo", 62, "19.4", "3.1", "8.7", "58.2%"],
  ["Bex", 62, "21.8", "2.6", "3.9", "61.0%"],
  ["Cruz", 60, "9.7", "8.4", "4.2", "55.4%"],
  ["Dev", 61, "8.9", "11.2", "1.8", null],
];

const form = "WWLWWWLWLW".split("");

/** The 95% range of a win rate on a 0–100 track, so a small sample looks as uncertain as it is. */
function EvidenceStrip({ lineup }: { lineup: Lineup }) {
  const { low, high, adjusted, wins, losses } = lineup;
  const rate = (100 * wins) / (wins + losses);
  const label = `Won ${rate.toFixed(0)}%. Likely range ${low.toFixed(0)} to ${high.toFixed(0)}%.`;
  return (
    <div role="img" aria-label={label} className="relative h-5 w-full min-w-40">
      <span className="absolute inset-x-0 top-1/2 h-px bg-line" />
      <span className="absolute top-0 left-1/2 h-full w-px bg-control" />
      <span
        className={`absolute top-1.5 h-2 rounded-mark ${
          adjusted === null
            ? "border border-dashed border-control"
            : "bg-win/60"
        }`}
        style={{ left: `${low}%`, width: `${high - low}%` }}
      />
      {adjusted !== null && (
        <span
          className="absolute top-0.5 h-4 w-1 -translate-x-1/2 rounded-mark bg-ink"
          style={{ left: `${adjusted}%` }}
        />
      )}
    </div>
  );
}

const head = "px-3 py-2 text-left font-medium whitespace-nowrap text-quiet";
const num = "px-3 py-2 text-right whitespace-nowrap";

function LineupRows({ rows }: { rows: Lineup[] }) {
  return rows.map((l) => (
    <tr key={l.members.join()} className="border-t border-line hover:bg-raised">
      <th scope="row" className="px-3 py-2 text-left font-normal">
        <ul className="grid gap-x-4 gap-y-0.5 sm:grid-cols-2">
          {l.members.map(([position, player, build]) => (
            <li key={player} className="whitespace-nowrap">
              <span className="text-quiet">{position}</span>{" "}
              <span className="font-semibold">{player}</span>{" "}
              <span className="text-note text-quiet">{build}</span>
            </li>
          ))}
        </ul>
      </th>
      <td className={num}>
        {l.wins}–{l.losses}
      </td>
      <td className="w-56 px-3 py-2">
        <EvidenceStrip lineup={l} />
      </td>
      <td className={`${num} font-semibold`}>
        {l.adjusted === null ? (
          <span className="font-normal text-quiet">Not ranked</span>
        ) : (
          `${l.adjusted.toFixed(1)}%`
        )}
      </td>
      <td className={num}>{l.margin}</td>
      <td className={num}>
        {l.rating ?? <span className="text-quiet">Not recorded</span>}
      </td>
      <td className="px-3 py-2 whitespace-nowrap">{l.tier}</td>
    </tr>
  ));
}

function Sample() {
  return (
    <div className="lg:grid lg:grid-cols-[11rem_1fr]">
      <nav
        aria-label="Sections"
        className="border-b border-line bg-panel lg:min-h-screen lg:border-r lg:border-b-0"
      >
        <ul className="flex overflow-x-auto p-2 lg:flex-col">
          {sections.map((s, i) => (
            <li key={s}>
              <a
                href="#top"
                aria-current={i === 0 ? "page" : undefined}
                className="flex min-h-11 items-center rounded-control px-3 text-quiet hover:bg-raised hover:text-ink aria-[current]:bg-raised aria-[current]:font-semibold aria-[current]:text-accent"
              >
                {s}
              </a>
            </li>
          ))}
        </ul>
      </nav>

      <main id="top" className="min-w-0 px-4 py-5 lg:px-7">
        <header className="flex flex-wrap items-end justify-between gap-x-10 gap-y-4">
          <div>
            <h1 className="text-title">Night Shift</h1>
            <p className="text-quiet">
              Sample squad with invented numbers, NBA 2K27
            </p>
          </div>
          <label className="text-note text-quiet">
            Games from
            <select className="mt-1 block min-h-11 rounded-control border border-control bg-panel px-3 text-body text-ink">
              <option>Whole season</option>
              <option>Last 30 days</option>
            </select>
          </label>
        </header>

        <section
          aria-label="Squad record"
          className="mt-5 flex flex-wrap items-center gap-x-10 gap-y-4 border-y border-line py-4"
        >
          <p>
            <span className="text-score font-bold tabular-nums [font-stretch:125%]">
              38–24
            </span>
            <span className="block text-quiet">61.3% of 62 games won</span>
          </p>
          <div>
            <p className="text-quiet">Last 10, newest on the right</p>
            <ol className="mt-1 flex gap-1">
              {form.map((r, i) => (
                <li
                  key={i}
                  className={`grid size-7 place-items-center rounded-mark font-bold ${
                    r === "W"
                      ? "bg-win text-on-accent"
                      : "border border-loss text-loss"
                  }`}
                >
                  <abbr
                    title={r === "W" ? "Won" : "Lost"}
                    className="no-underline"
                  >
                    {r}
                  </abbr>
                </li>
              ))}
            </ol>
          </div>
          <dl className="flex gap-8 tabular-nums">
            {[
              ["Scored", "66.2"],
              ["Conceded", "62.5"],
              ["Margin", "+3.7"],
            ].map(([k, v]) => (
              <div key={k}>
                <dt className="text-quiet">{k}</dt>
                <dd className="text-title font-semibold">{v}</dd>
              </div>
            ))}
          </dl>
        </section>

        <section className="mt-7">
          <h2 className="text-section">Four-player lineups</h2>
          <p className="max-w-prose text-quiet">
            The bar shows where the true win rate probably lies. More games make
            it shorter. The white mark is the adjusted win rate used for
            ranking, and the thin line is 50%.
          </p>
          <div
            role="region"
            aria-label="Lineup table"
            tabIndex={0}
            className="mt-3 overflow-x-auto border border-line bg-panel"
          >
            <table className="w-full min-w-4xl">
              <thead>
                <tr>
                  <th className={head}>Lineup</th>
                  <th className={`${head} text-right`}>Record</th>
                  <th className={head}>Likely win rate, 0 to 100%</th>
                  <th
                    className={`${head} text-right text-ink`}
                    aria-sort="descending"
                  >
                    Adjusted ▼
                  </th>
                  <th className={`${head} text-right`}>Margin</th>
                  <th className={`${head} text-right`}>Off. rating (est.)</th>
                  <th className={head}>Evidence</th>
                </tr>
              </thead>
              <tbody>
                <LineupRows rows={lineups} />
              </tbody>
            </table>
          </div>
        </section>

        <section className="mt-7 max-w-3xl">
          <h2 className="text-section">Players, per game</h2>
          <div
            role="region"
            aria-label="Player table"
            tabIndex={0}
            className="mt-3 overflow-x-auto border border-line bg-panel"
          >
            <table className="w-full">
              <thead>
                <tr>
                  <th className={head}>Player</th>
                  {[
                    "Games",
                    "Points",
                    "Rebounds",
                    "Assists",
                    "True shooting",
                  ].map((h) => (
                    <th key={h} className={`${head} text-right`}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {players.map(([name, ...stats]) => (
                  <tr
                    key={name}
                    className="border-t border-line hover:bg-raised"
                  >
                    <th scope="row" className="px-3 py-2 text-left">
                      <a
                        href="#top"
                        className="font-semibold text-accent underline-offset-4 hover:underline"
                      >
                        {name}
                      </a>
                    </th>
                    {stats.map((s, i) => (
                      <td key={i} className={num}>
                        {s ?? <span className="text-quiet">Not recorded</span>}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      </main>
    </div>
  );
}

const root = document.getElementById("root");
if (root)
  createRoot(root).render(
    <StrictMode>
      <Sample />
    </StrictMode>,
  );
