import { useQuery } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { Link, useOutletContext } from "react-router";

import {
  playerName,
  useReport,
  type Entry,
  type GameResult,
  type LineupEntry,
  type Names,
  type Overview,
  type Ranked,
  type Wrapped,
} from "../../api/analytics";
import {
  api,
  type IngestionSummary,
  type List,
  type Squad,
} from "../../api/client";
import {
  BuildLink,
  courtMembers,
  GameLinks,
  MetricList,
  Notes,
  PlayerLink,
  recordColumns,
  SquadLink,
  Trend,
} from "../../components/analytics";
import { LinkButton } from "../../components/Button";
import { Court } from "../../components/Court";
import { Section } from "../../components/Section";
import { Failure, Loading } from "../../components/states";
import { Table } from "../../components/Table";
import { RecordLine, gamesLabel, wins } from "../../components/Record";
import { teamMetrics } from "../../metrics";
import { isOver } from "../wrapped/season";

export function OverviewPage() {
  const squad = useOutletContext<Squad>();
  const overview = useReport<Overview>("overview");
  const reviews = useQuery({
    queryKey: ["ingestions", squad.id, "open", "count"],
    queryFn: ({ signal }) =>
      api<List<IngestionSummary>>(
        `/squads/${squad.id}/ingestions?status=open&limit=1`,
        { signal },
      ),
  });
  const wrapped = useReport<Wrapped>("wrapped"); // says when the season ends
  const waiting = reviews.data?.total ?? 0;
  const games = overview.data?.data.record.games;
  return (
    <div className="grid grid-cols-1 gap-9 py-6">
      <title>Overview – NBA 2K Squad Analytics</title>
      <div className="flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-title">Overview</h1>
        <div className="flex flex-wrap items-center gap-4">
          {waiting > 0 && (
            <SquadLink to="import">
              {waiting === 1
                ? "1 screenshot waits for your review"
                : `${waiting} screenshots wait for your review`}
            </SquadLink>
          )}
          {wrapped.data &&
            isOver(wrapped.data.data.end, wrapped.dataUpdatedAt) &&
            wrapped.data.data.squad.games > 0 && (
              <LinkButton to={`/squads/${squad.id}/wrapped`}>
                Season Wrapped
              </LinkButton>
            )}
        </div>
      </div>
      {overview.data ? (
        games === 0 ? (
          <NextStep names={overview.data.names} />
        ) : (
          <Summary overview={overview.data.data} />
        )
      ) : overview.error ? (
        <Failure
          error={overview.error}
          onRetry={() => void overview.refetch()}
        />
      ) : (
        <Loading what="the overview" />
      )}
      {(overview.error !== null || (games ?? 0) > 0) && (
        <>
          <Lineups />
          <Leaders kind="players" title="Players" />
          <Leaders kind="builds" title="Builds" />
          <Trend subject="squad" keys={teamMetrics} />
        </>
      )}
    </div>
  );
}

function NextStep({ names }: { names: Names }) {
  const [title, text, to, action]: [string, string, string, string] =
    Object.keys(names.players).length === 0
      ? [
          "Add your players first",
          "Games are matched to players by gamertag.",
          "players?view=roster",
          "Go to players",
        ]
      : Object.keys(names.builds).length === 0
        ? [
            "Next, add your builds",
            "Each game records which build somebody played.",
            "builds?view=list",
            "Go to builds",
          ]
        : [
            "Add your first game",
            "Upload a screenshot of the box score after a game. Statistics start here.",
            "import",
            "Add from screenshot",
          ];
  const squad = useOutletContext<Squad>();
  return (
    <EmptyCourt names={names}>
      <h2 className="text-title">{title}</h2>
      <p className="mt-1 mb-4 text-quiet">{text}</p>
      <LinkButton look="main" to={`/squads/${squad.id}/${to}`}>
        {action}
      </LinkButton>
    </EmptyCourt>
  );
}

/** The court before any lineup has played. Nobody stands on it, because a position is only known from a game. */
function EmptyCourt({
  names,
  children,
}: {
  names: Names;
  children: ReactNode;
}) {
  const players = Object.entries(names.players);
  return (
    <section className="grid gap-x-8 gap-y-6 lg:grid-cols-[minmax(0,8fr)_minmax(20rem,5fr)]">
      <div className="lg:order-last">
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

function Summary({ overview: o }: { overview: Overview }) {
  return (
    <>
      <div className="grid gap-x-12 gap-y-9 lg:grid-cols-[7fr_5fr]">
        <section aria-label="Record">
          <RecordLine record={o.record} />
          <p className="mt-3 text-quiet">
            <SquadLink to="games">{gamesLabel(o.record.games)}</SquadLink>,{" "}
            {wins(o.record)}
            {o.streak &&
              `. Now ${o.streak.games} ${o.streak.won ? (o.streak.games === 1 ? "win" : "wins") : o.streak.games === 1 ? "loss" : "losses"} in a row`}
            .
          </p>
          <Notes guests={o.guest_games} early={o.ended_early_games} />
          {o.conflict_game_ids.length > 0 && (
            <details className="mt-1">
              <summary className="inline-flex min-h-11 cursor-pointer items-center text-accent underline underline-offset-4">
                In {gamesLabel(o.conflict_game_ids.length)} the players' rows
                don't add up to the team's total
              </summary>
              <p className="max-w-prose text-quiet">
                The total on the screen is used. Check these games for a reading
                mistake.
              </p>
              <ul>
                {o.conflict_game_ids.map((id, i) => (
                  <li key={id}>
                    <SquadLink to={`games/${id}`}>Check game {i + 1}</SquadLink>
                  </li>
                ))}
              </ul>
            </details>
          )}
        </section>
        <LastGames games={o.form} />
      </div>
      <section>
        <h2 className="mb-2 text-section">Team averages</h2>
        <MetricList
          values={o.metrics}
          games={o.record.games}
          keys={teamMetrics}
        />
      </section>
    </>
  );
}

/** Final margin per game on one scale: above the line the squad was ahead, below it behind. */
function LastGames({ games }: { games: GameResult[] }) {
  const squad = useOutletContext<Squad>();
  const largest = Math.max(1, ...games.map((g) => Math.abs(g.margin)));
  return (
    <section>
      <h2 className="text-section">Last {gamesLabel(games.length)}</h2>
      <p className="text-note text-quiet">
        Final margin, newest on the right. Filled is a win, outlined a loss.
      </p>
      <ol className="mt-3 grid h-44 grid-cols-10 gap-1.5 tabular-nums">
        {games.toReversed().map((g) => {
          const size = `${(Math.abs(g.margin) / largest) * 36}%`;
          const side = g.margin >= 0 ? "bottom" : "top";
          return (
            <li key={g.game_id} className="relative">
              <Link
                to={`/squads/${squad.id}/games/${g.game_id}`}
                className="absolute inset-0"
              >
                <span className="sr-only">
                  {g.won ? "Won" : "Lost"} {g.scored}–{g.conceded}
                </span>
                <span className="absolute -inset-x-1 top-1/2 h-px bg-control" />
                <span
                  aria-hidden="true"
                  className={`absolute inset-x-0 rounded-mark ${g.won ? "bg-win" : "border-2 border-loss"}`}
                  style={{ [side]: "50%", height: size }}
                />
                <span
                  aria-hidden="true"
                  className="absolute inset-x-0 text-center text-note"
                  style={{ [side]: `calc(50% + ${size})` }}
                >
                  {g.margin > 0 ? "+" : g.margin < 0 ? "−" : ""}
                  {Math.abs(g.margin)}
                </span>
              </Link>
            </li>
          );
        })}
      </ol>
      <details className="mt-2">
        <summary className="inline-flex min-h-11 cursor-pointer items-center text-accent underline underline-offset-4">
          Show as a list
        </summary>
        <GameLinks games={games} />
      </details>
    </section>
  );
}

/** Says how far away a ranking is, instead of naming a leader too early. */
function TooEarly({ what, most }: { what: string; most: number }) {
  return (
    <p className="border-t border-line py-3 text-quiet">
      {most === 0
        ? `No ${what} has a game yet.`
        : `No ${what} has 5 games yet. ${gamesLabel(5 - most)} more for the closest one.`}
    </p>
  );
}

function Leaders({
  kind,
  title,
}: {
  kind: "players" | "builds";
  title: string;
}) {
  const query = useReport<Ranked>(kind, { limit: "3" });
  return (
    <Section title={`Leading ${title.toLowerCase()}`} query={query}>
      {({ data, names }) => {
        const leaders = data.items.filter((e) => e.rank !== null);
        const all = <SquadLink to={kind}>All {title.toLowerCase()}</SquadLink>;
        if (leaders.length === 0)
          return (
            <>
              <TooEarly
                what={kind === "players" ? "player" : "build"}
                most={data.items[0]?.record.games ?? 0}
              />
              {all}
            </>
          );
        return (
          <>
            <Table<Entry>
              label={`Leading ${title.toLowerCase()}`}
              rows={leaders}
              rowKey={(e) => e.id}
              columns={[
                {
                  key: "name",
                  label: kind === "players" ? "Player" : "Build",
                  cell: (e) =>
                    kind === "players" ? (
                      <PlayerLink names={names} id={e.id} />
                    ) : (
                      <BuildLink names={names} id={e.id} />
                    ),
                },
                ...recordColumns<Entry>((e) => e.record),
              ]}
            />
            {all}
          </>
        );
      }}
    </Section>
  );
}

function Lineups() {
  const query = useReport<Ranked<LineupEntry>>("lineups", {
    size: "4",
    limit: "4",
  });
  const [chosen, setChosen] = useState<string>();
  return (
    <Section title="Pick a lineup" query={query}>
      {({ data, names }) => {
        const first = data.items[0];
        if (!first)
          return (
            <EmptyCourt names={names}>
              <TooEarly what="lineup" most={0} />
            </EmptyCourt>
          );
        const current = data.items.find((l) => l.id === chosen) ?? first;
        return (
          <div className="grid gap-x-8 gap-y-6 lg:grid-cols-[minmax(0,8fr)_minmax(20rem,5fr)]">
            <Court
              ai={current.guest_games === 0}
              members={courtMembers(current, names)}
            />
            <div>
              <fieldset>
                <legend className="sr-only">Lineup</legend>
                {data.items.map((l) => (
                  <label
                    key={l.id}
                    className="block cursor-pointer border-t border-line px-3 pt-2.5 pb-3 hover:bg-panel has-checked:rounded-control has-checked:border-transparent has-checked:bg-raised has-focus-visible:outline-2 has-focus-visible:outline-accent"
                  >
                    <input
                      type="radio"
                      name="lineup"
                      className="sr-only"
                      checked={l.id === current.id}
                      onChange={() => setChosen(l.id)}
                    />
                    <span className="flex items-baseline justify-between gap-3">
                      <span className="flex flex-wrap gap-x-2.5 [font-stretch:85%]">
                        {l.members.map((m) => (
                          <span key={m.player_id}>
                            <span className="text-note text-quiet">
                              {m.position}
                            </span>{" "}
                            <span className="font-semibold">
                              {playerName(names, m.player_id)}
                            </span>
                          </span>
                        ))}
                      </span>
                      <span className="font-bold whitespace-nowrap tabular-nums">
                        {wins(l.record)}
                      </span>
                    </span>
                  </label>
                ))}
              </fieldset>
              <div
                aria-live="polite"
                className="mt-4 border-t border-line px-3 pt-4"
              >
                <RecordLine record={current.record} />
                <SquadLink to={`lineups/${current.id}`}>
                  Open this lineup
                </SquadLink>
              </div>
              <SquadLink to="lineups">All lineups</SquadLink>
            </div>
          </div>
        );
      }}
    </Section>
  );
}
