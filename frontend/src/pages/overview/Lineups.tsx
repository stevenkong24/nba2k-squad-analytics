import { useState, type ReactNode } from "react";

import {
  useReport,
  type LineupEntry,
  type Names,
  type Ranked,
} from "../../api/analytics";
import {
  courtMembers,
  placeLabel,
  SquadLink,
} from "../../components/analytics";
import { Court } from "../../components/Court";
import { RecordLine, wins } from "../../components/Record";
import { Section } from "../../components/Section";
import { selectLook } from "../../components/select";

/** The court before any lineup has played. Nobody stands on it, because a position is only known from a game. */
export function EmptyCourt({
  names,
  children,
}: {
  names: Names;
  children: ReactNode;
}) {
  const players = Object.entries(names.players);
  return (
    <section className="grid gap-x-10 gap-y-6 xl:grid-cols-[minmax(0,8fr)_minmax(20rem,5fr)]">
      <div className="xl:order-last">
        {children}
        {players.length > 0 && (
          <div className="mt-6">
            <h3 className="font-semibold">Your players</h3>
            <ul>
              {players.map(([id, name]) => (
                <li key={id} className="border-t border-line py-1.5">
                  {name}
                </li>
              ))}
            </ul>
            <p className="text-note text-quiet">
              They take their places after the first game with all four.
            </p>
          </div>
        )}
      </div>
      <Court members={[]} />
    </section>
  );
}

/** The most used lineup on the court, and a dropdown for the others. */
export function Lineups() {
  const query = useReport<Ranked<LineupEntry>>("lineups", {
    size: "4",
    limit: "100",
  });
  const [chosen, setChosen] = useState("");
  return (
    <Section title="Lineup" query={query}>
      {({ data, names }) => {
        const lineups = data.items.toSorted(
          (a, b) => b.record.games - a.record.games,
        );
        const current = lineups.find((l) => l.id === chosen) ?? lineups[0];
        if (!current)
          return (
            <>
              <p className="mb-3 text-quiet">No lineup has a game yet.</p>
              <Court members={[]} />
            </>
          );
        return (
          <>
            <select
              aria-label="Lineup"
              value={current.id}
              onChange={(e) => setChosen(e.target.value)}
              className={`${selectLook} mb-3 w-full`}
            >
              {lineups.map((l) => (
                <option key={l.id} value={l.id}>
                  {wins(l.record)}:{" "}
                  {l.members.map((m) => placeLabel(names, m)).join(", ")}
                </option>
              ))}
            </select>
            <Court
              ai={current.guest_games === 0}
              members={courtMembers(current, names)}
            />
            <div aria-live="polite" className="mt-3">
              <RecordLine record={current.record} />
              {current.rank === null && (
                <p className="text-quiet">Too few games to rank.</p>
              )}
            </div>
            <div className="flex flex-wrap gap-x-6">
              <SquadLink to={`lineups/${current.id}`}>
                Open this lineup
              </SquadLink>
              <SquadLink to="lineups">All lineups</SquadLink>
            </div>
          </>
        );
      }}
    </Section>
  );
}
