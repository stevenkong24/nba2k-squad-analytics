// Issue #66: one screen with invented data, for the owner to approve. It is not part of the production build.
import { StrictMode, useState } from "react";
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

const positions = ["PG", "SG", "SF", "PF", "C"] as const;
type Position = (typeof positions)[number];

/** Where each position usually stands, as percentages of the drawn half-court. */
const spots: Record<Position, [x: number, y: number]> = {
  PG: [50, 12],
  SG: [84, 36],
  SF: [16, 36],
  PF: [25, 74],
  C: [66, 78],
};

type Member = { player: string; build: string; points: string };
type Lineup = {
  members: Partial<Record<Position, Member>>;
  wins: number;
  losses: number;
  low: number;
  high: number;
  adjusted: number | null;
  margin: string;
  rating: string | null;
  evidence: string;
};

const m = (player: string, build: string, points: string): Member => ({
  player,
  build,
  points,
});

const lineups: Lineup[] = [
  {
    members: {
      PG: m("Ayo", "Floor General", "19.8"),
      SG: m("Bex", "Corner Sniper", "23.1"),
      PF: m("Cruz", "Glass Wall", "8.6"),
      C: m("Dev", "Rim Lock", "9.4"),
    },
    wins: 22,
    losses: 11,
    low: 49.6,
    high: 80.2,
    adjusted: 65.4,
    margin: "+5.8",
    rating: "118",
    evidence: "High",
  },
  {
    members: {
      PG: m("Bex", "Slasher", "20.7"),
      SG: m("Ayo", "Floor General", "18.5"),
      SF: m("Cruz", "Point Forward", "11.9"),
      C: m("Dev", "Rim Lock", "8.8"),
    },
    wins: 11,
    losses: 8,
    low: 36.3,
    high: 76.9,
    adjusted: 59.1,
    margin: "+1.4",
    rating: "111",
    evidence: "Moderate",
  },
  {
    members: {
      PG: m("Ayo", "Two-Way Slasher", "20.3"),
      SG: m("Bex", "Corner Sniper", "19.6"),
      SF: m("Dev", "Stretch Big", "7.5"),
      C: m("Cruz", "Glass Wall", "8.1"),
    },
    wins: 3,
    losses: 5,
    low: 13.7,
    high: 69.4,
    adjusted: 50.7,
    margin: "−4.3",
    rating: null,
    evidence: "Low",
  },
  {
    members: {
      PG: m("Cruz", "Point Forward", "14.0"),
      SG: m("Bex", "Slasher", "22.5"),
      PF: m("Ayo", "Two-Way Slasher", "19.0"),
      C: m("Dev", "Rim Lock", "8.0"),
    },
    wins: 2,
    losses: 0,
    low: 34.2,
    high: 100,
    adjusted: null,
    margin: "+9.0",
    rating: null,
    evidence: "Too few games",
  },
];

const lastGames = [11, 4, -6, 9, 2, 13, -3, 7, -10, 5];

const players: [string, number, string, string, string, string | null][] = [
  ["Ayo", 62, "19.4", "3.1", "8.7", "58.2%"],
  ["Bex", 62, "21.8", "2.6", "3.9", "61.0%"],
  ["Cruz", 62, "9.7", "8.4", "4.2", "55.4%"],
  ["Dev", 62, "8.9", "11.2", "1.8", null],
];

const names = (l: Lineup) =>
  positions.flatMap((p) => {
    const member = l.members[p];
    return member ? [[p, member.player] as const] : [];
  });

/** NBA half-court markings at 10 units per foot, cut off just above the three-point line. */
function Floor() {
  return (
    <svg
      viewBox="0 0 500 380"
      aria-hidden="true"
      className="block w-full"
      fill="none"
    >
      <defs>
        <pattern
          id="planks"
          width="18"
          height="140"
          patternUnits="userSpaceOnUse"
        >
          <path
            d="M0 0V140M9 0V140M0 40H9M9 110H18"
            stroke="var(--color-floor-seam)"
          />
        </pattern>
      </defs>
      <path d="M0 0H500V380H0Z" fill="var(--color-floor)" />
      <path d="M0 0H500V380H0Z" fill="url(#planks)" />
      <path d="M170 190H330V380H170Z" fill="var(--color-floor-paint)" />
      <g stroke="var(--color-floor-line)" strokeWidth="3">
        <path d="M1.5 0V378.5H498.5V0" />
        <path d="M30 380V238A237.5 237.5 0 0 1 470 238V380" />
        <path d="M170 380V190H330V380M190 190A60 60 0 0 1 310 190" />
        <path d="M190 190A60 60 0 0 0 310 190" strokeDasharray="12 10" />
        <path d="M210 327.5A40 40 0 0 1 290 327.5M220 340H280" />
        <circle cx="250" cy="327.5" r="8" />
      </g>
    </svg>
  );
}

function Court({ lineup }: { lineup: Lineup }) {
  const open = positions.find((p) => !lineup.members[p]);
  return (
    <div className="relative overflow-hidden rounded-control">
      <Floor />
      <ul>
        {names(lineup)
          // A stable order lets each player slide to the new spot.
          .toSorted((a, b) => a[1].localeCompare(b[1]))
          .map(([p, player]) => (
            <li
              key={player}
              className="absolute w-24 -translate-1/2 rounded-control bg-ground px-2 py-1.5 transition-[left,top] duration-300 ease-out sm:w-38 sm:px-3 sm:py-2"
              style={{ left: `${spots[p][0]}%`, top: `${spots[p][1]}%` }}
            >
              <span className="flex items-baseline justify-between gap-2 text-section leading-none font-bold [font-stretch:78%] sm:text-title">
                {player} <span className="text-accent">{p}</span>
              </span>
              <span className="mt-1 block text-note leading-tight [font-stretch:75%]">
                {lineup.members[p]?.build}
              </span>
              <span className="hidden text-note text-quiet sm:block">
                {lineup.members[p]?.points} points a game
              </span>
            </li>
          ))}
        {open && (
          <li
            className="absolute w-24 -translate-1/2 rounded-control border-2 border-dashed border-ground bg-floor px-2 py-1.5 text-note leading-tight font-medium text-on-accent transition-[left,top] duration-300 ease-out sm:w-38 sm:px-3 sm:py-2"
            style={{ left: `${spots[open][0]}%`, top: `${spots[open][1]}%` }}
          >
            <span className="flex justify-between gap-2 font-bold">
              AI Player <span>{open}</span>
            </span>
            <span className="hidden sm:block">Left out of squad totals</span>
          </li>
        )}
      </ul>
    </div>
  );
}

/** The 95% range of a win rate on a shared 0–100 scale, so a small sample looks as uncertain as it is. */
function Range({ lineup }: { lineup: Lineup }) {
  const { low, high, adjusted } = lineup;
  return (
    <span aria-hidden="true" className="relative block h-4">
      <span className="absolute inset-x-0 top-1/2 h-px bg-control" />
      <span className="absolute left-1/2 h-full w-px bg-control" />
      <span
        className={`absolute top-1 h-2 rounded-mark ${
          adjusted === null
            ? "border border-dashed border-ink bg-raised"
            : "bg-win"
        }`}
        style={{ left: `${low}%`, width: `${high - low}%` }}
      />
      {adjusted !== null && (
        <span
          className="absolute h-4 w-1.5 -translate-x-1/2 rounded-mark border border-ground bg-ink"
          style={{ left: `${adjusted}%` }}
        />
      )}
    </span>
  );
}

function Picker({
  selected,
  onSelect,
}: {
  selected: number;
  onSelect: (index: number) => void;
}) {
  return (
    <fieldset>
      <legend className="text-section font-bold [font-stretch:78%]">
        Pick a lineup
      </legend>
      <p className="text-note text-quiet">
        Bars show the likely win rate. The white mark is the adjusted rate used
        for ranking.
      </p>
      <div
        aria-hidden="true"
        className="mt-3 flex justify-between px-3 text-note text-quiet tabular-nums"
      >
        <span>0%</span>
        <span>50%</span>
        <span>100%</span>
      </div>
      {lineups.map((l, i) => (
        <label
          key={i}
          className="block cursor-pointer border-t border-line px-3 pt-2.5 pb-3 hover:bg-panel has-checked:rounded-control has-checked:border-transparent has-checked:bg-raised has-focus-visible:outline-2 has-focus-visible:outline-accent"
        >
          <input
            type="radio"
            name="lineup"
            className="sr-only"
            checked={selected === i}
            onChange={() => onSelect(i)}
          />
          <span className="flex items-baseline justify-between gap-3">
            <span className="flex flex-wrap gap-x-2.5 [font-stretch:85%]">
              {names(l).map(([p, player]) => (
                <span key={p}>
                  <span className="text-note text-quiet">{p}</span>{" "}
                  <span className="font-semibold">{player}</span>
                </span>
              ))}
            </span>
            <span className="text-right whitespace-nowrap tabular-nums">
              <span className="font-bold">
                {l.wins}–{l.losses}
              </span>
            </span>
          </span>
          <span className="mt-1.5 block">
            <Range lineup={l} />
          </span>
        </label>
      ))}
    </fieldset>
  );
}

function Evidence({ lineup: l }: { lineup: Lineup }) {
  const games = l.wins + l.losses;
  const ranked = l.adjusted !== null;
  return (
    <div aria-live="polite" className="mt-4 border-t border-line px-3 pt-4">
      <p className="text-title font-bold [font-stretch:78%]">
        {ranked
          ? `Won ${l.wins} of ${games} games`
          : `Only ${games} games, so not ranked`}
      </p>
      <p className="max-w-prose text-quiet">
        The true win rate is probably between {l.low.toFixed(0)}% and{" "}
        {l.high.toFixed(0)}%.
        {!ranked && ` ${5 - games} more games are needed for a ranking.`}
      </p>
      <dl className="mt-3 grid grid-cols-2 gap-x-6 gap-y-3 tabular-nums">
        {[
          [
            "Adjusted win rate",
            l.adjusted ? `${l.adjusted.toFixed(1)}%` : null,
          ],
          ["Average margin", l.margin],
          ["Offence rating (est.)", l.rating],
          ["Evidence", l.evidence],
        ].map(([label, value]) => (
          <div key={label}>
            <dt className="text-note text-quiet">{label}</dt>
            <dd
              className={
                value ? "text-section font-semibold" : "text-body text-quiet"
              }
            >
              {value ??
                (label === "Adjusted win rate" ? "Not ranked" : "Not recorded")}
            </dd>
          </div>
        ))}
      </dl>
    </div>
  );
}

/** Final margin per game on one scale: wins rise from the line and losses hang below it. */
function LastGames() {
  return (
    <section>
      <h2 className="text-section">Last ten games</h2>
      <p className="text-note text-quiet">Final margin, newest on the right</p>
      <ol className="mt-3 grid h-44 grid-cols-10 gap-1.5 tabular-nums">
        {lastGames.map((margin, i) => {
          const won = margin > 0;
          const size = `${(Math.abs(margin) / 13) * 36}%`;
          return (
            <li key={i} className="relative">
              <span className="absolute -inset-x-1 top-1/2 h-px bg-control" />
              <span
                className={`absolute inset-x-0 rounded-mark ${won ? "bg-win" : "border-2 border-loss"}`}
                style={
                  won
                    ? { bottom: "50%", height: size }
                    : { top: "50%", height: size }
                }
              />
              <span
                className="absolute inset-x-0 text-center text-note"
                style={
                  won
                    ? { bottom: `calc(50% + ${size})` }
                    : { top: `calc(50% + ${size})` }
                }
              >
                <span className="sr-only">{won ? "Won by" : "Lost by"} </span>
                <span aria-hidden="true">{won ? "+" : "−"}</span>
                {Math.abs(margin)}
              </span>
            </li>
          );
        })}
      </ol>
    </section>
  );
}

function Players() {
  const cell = "py-2 pl-4 text-right whitespace-nowrap";
  return (
    <section className="min-w-0">
      <h2 className="text-section">Players</h2>
      <p className="text-note text-quiet">Per game, over 62 games each</p>
      <div
        role="region"
        aria-label="Player table"
        tabIndex={0}
        className="mt-2 overflow-x-auto"
      >
        <table className="w-full">
          <thead className="text-note text-quiet">
            <tr>
              <th scope="col" className="py-2 text-left font-medium">
                Player
              </th>
              {["Points", "Rebounds", "Assists", "True shooting"].map((h) => (
                <th key={h} scope="col" className={`${cell} font-medium`}>
                  {h}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {players.map(([name, , ...stats]) => (
              <tr key={name} className="border-t border-line">
                <th scope="row" className="py-2 text-left">
                  <a
                    href="#top"
                    className="inline-flex min-h-7 items-center text-section font-bold underline decoration-control underline-offset-4 [font-stretch:78%] hover:decoration-accent"
                  >
                    {name}
                  </a>
                </th>
                {stats.map((s, i) => (
                  <td key={i} className={`${cell} text-section`}>
                    {s ?? (
                      <span className="text-body text-quiet">Not recorded</span>
                    )}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}

function Links() {
  return sections.map((s, i) => (
    <li key={s}>
      <a
        href="#top"
        aria-current={i === 0 ? "page" : undefined}
        className="flex min-h-11 items-center rounded-control px-2.5 text-quiet hover:text-ink aria-[current]:font-semibold aria-[current]:text-accent"
      >
        {s}
      </a>
    </li>
  ));
}

function Sample() {
  const [selected, setSelected] = useState(0);
  const lineup = lineups[selected];
  if (!lineup) return null;
  return (
    <div id="top" className="mx-auto max-w-7xl px-4 pb-10 sm:px-6">
      <header className="flex flex-wrap items-center justify-between gap-x-8 py-3">
        <h1 className="text-title">
          Night Shift <span className="text-accent tabular-nums">38–24</span>
        </h1>
        <nav aria-label="Sections">
          <ul className="hidden lg:flex">
            <Links />
          </ul>
          <details className="lg:hidden">
            <summary className="flex min-h-11 cursor-pointer items-center rounded-control border border-control px-4">
              Menu
            </summary>
            <ul className="absolute right-4 z-10 mt-1 w-48 rounded-control border border-control bg-raised p-2">
              <Links />
            </ul>
          </details>
        </nav>
      </header>

      <main>
        <div className="grid gap-x-8 gap-y-6 lg:grid-cols-[minmax(0,8fr)_minmax(20rem,5fr)]">
          <section aria-label="Selected lineup">
            <Court lineup={lineup} />
          </section>
          <div>
            <Picker selected={selected} onSelect={setSelected} />
            <Evidence lineup={lineup} />
          </div>
        </div>

        <div className="mt-9 grid gap-x-12 gap-y-9 lg:grid-cols-[5fr_7fr]">
          <LastGames />
          <Players />
        </div>

        <p className="mt-8 text-note text-quiet">
          Sample screen. The squad, builds and every number are invented.
          Players are drawn at their usual spots, not where they really stood.
        </p>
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
