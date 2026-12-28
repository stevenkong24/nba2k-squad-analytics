import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { Link, useOutletContext } from "react-router";

import {
  useReport,
  type GameResult,
  type Names,
  type Overview,
  type Wrapped,
} from "../../api/analytics";
import {
  api,
  type IngestionSummary,
  type List,
  type Squad,
} from "../../api/client";
import { GameLinks, Notes, SquadLink } from "../../components/analytics";
import { LinkButton } from "../../components/Button";
import { show } from "../../components/MetricValue";
import { gamesLabel, wins } from "../../components/Record";
import { Failure, Loading } from "../../components/states";
import { isOver } from "../wrapped/season";
import { BestBuilds, Players } from "./Leaders";
import { EmptyCourt, Lineups } from "./Lineups";
import { MainNumbers } from "./MainNumbers";
import { TopGoals } from "./TopGoals";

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
  const links = (
    <div className="flex flex-wrap items-center gap-x-4 empty:hidden">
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
  );
  return (
    <div className="grid grid-cols-1 gap-9 py-6">
      <title>Overview – NBA 2K Squad Analytics</title>
      <h1 className="sr-only">Overview</h1>
      {overview.data && games !== 0 ? (
        <Summary overview={overview.data.data}>{links}</Summary>
      ) : (
        <>
          {links}
          {overview.data ? (
            <NextStep names={overview.data.names} />
          ) : overview.error ? (
            <Failure
              error={overview.error}
              onRetry={() => void overview.refetch()}
            />
          ) : (
            <Loading what="the overview" />
          )}
        </>
      )}
      {(overview.error !== null || (games ?? 0) > 0) && (
        <div className="grid grid-cols-1 gap-x-10 gap-y-10 xl:grid-cols-[minmax(0,6fr)_minmax(0,7fr)]">
          <div className="grid grid-cols-1 content-start gap-10">
            <Players />
            <BestBuilds />
          </div>
          <div className="grid min-w-0 grid-cols-1 content-start gap-10 xl:border-l xl:border-line xl:pl-10">
            <Lineups />
            <TopGoals />
          </div>
        </div>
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

const streakText = ({ won, games }: { won: boolean; games: number }) =>
  `${won ? "Won" : "Lost"} the last${games === 1 ? "" : ` ${games}`}.`;

function Summary({
  overview: o,
  children,
}: {
  overview: Overview;
  children: ReactNode;
}) {
  const margin = o.metrics.margin?.value ?? null;
  return (
    <>
      <div className="grid grid-cols-1 gap-y-8 lg:grid-cols-[minmax(min-content,2fr)_minmax(0,3fr)]">
        <section
          aria-label="Record"
          className="lg:flex lg:flex-col lg:justify-between lg:pr-8"
        >
          <p className="figure text-display whitespace-nowrap">
            {wins(o.record)}
          </p>
          <div>
            <p className="mt-5 text-quiet">
              <SquadLink to="games">{gamesLabel(o.record.games)}</SquadLink>
              {margin !== null && `, ${show(margin, "signed")} points a game`}.
              {o.streak && ` ${streakText(o.streak)}`}
            </p>
            {children}
            <Notes guests={o.guest_games} early={o.ended_early_games} />
            {o.conflict_game_ids.length > 0 && (
              <details className="mt-1">
                <summary className="inline-flex min-h-11 cursor-pointer items-center text-accent underline underline-offset-4">
                  In {gamesLabel(o.conflict_game_ids.length)} the players' rows
                  don't add up to the team's total
                </summary>
                <p className="max-w-prose text-quiet">
                  The total on the screen is used. Check these games for a
                  reading mistake.
                </p>
                <ul>
                  {o.conflict_game_ids.map((id, i) => (
                    <li key={id}>
                      <SquadLink to={`games/${id}`}>
                        Check game {i + 1}
                      </SquadLink>
                    </li>
                  ))}
                </ul>
              </details>
            )}
          </div>
        </section>
        <LastGames games={o.form} />
      </div>
      <MainNumbers overview={o} />
    </>
  );
}

/** Final margin per game on one scale: above the line the squad was ahead, below it behind. */
function LastGames({ games }: { games: GameResult[] }) {
  const squad = useOutletContext<Squad>();
  const largest = Math.max(1, ...games.map((g) => Math.abs(g.margin)));
  return (
    <section className="min-w-0 lg:border-l lg:border-line lg:pl-8">
      <h2 className="text-section">Last {gamesLabel(games.length)}</h2>
      <p className="text-note text-quiet">
        Final margin, newest on the right. Filled is a win, outlined a loss.
      </p>
      <ol className="mt-4 grid h-48 grid-cols-10">
        {games.toReversed().map((g) => {
          const size = `${(Math.abs(g.margin) / largest) * 36}%`;
          const side = g.margin >= 0 ? "bottom" : "top";
          return (
            <li key={g.game_id} className="relative">
              <Link
                to={`/squads/${squad.id}/games/${g.game_id}`}
                className="group absolute inset-0 border-t-2 border-transparent hover:border-accent hover:bg-panel"
              >
                <span className="sr-only">
                  {g.won ? "Won" : "Lost"} {g.scored}–{g.conceded}
                </span>
                <span className="absolute inset-x-0 top-1/2 h-px bg-control" />
                <span
                  aria-hidden="true"
                  className={`absolute inset-x-[14%] rounded-mark ${g.won ? "bg-win" : "border-2 border-loss"}`}
                  style={{ [side]: "50%", height: size }}
                />
                <span
                  aria-hidden="true"
                  className="data absolute inset-x-0 text-center text-note group-hover:text-ink"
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
