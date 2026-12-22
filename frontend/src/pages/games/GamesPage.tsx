import { useQuery } from "@tanstack/react-query";
import { Link, useOutletContext } from "react-router";

import { api, type Game, type List, type Squad } from "../../api/client";
import { LinkButton } from "../../components/Button";
import { played } from "../../components/analytics";
import { Filters } from "../../components/Filters";
import { Failure, Loading } from "../../components/states";
import { Table } from "../../components/Table";
import { readOnly } from "../../published/mode";
import { pageSize, useUrlState } from "../../urlState";
import { useBuilds, useMembers } from "../builds/queries";
import { positions } from "../import/gameDraft";
import { Result, status } from "./parts";

const filters = [
  "result",
  "player_id",
  "build_id",
  "position",
  "include_voided",
];

export function GamesPage() {
  const squad = useOutletContext<Squad>();
  const [params] = useUrlState();
  const members = useMembers(squad.id);
  const builds = useBuilds(squad.id);
  const query = new URLSearchParams({ limit: String(pageSize) });
  for (const name of [...filters, "offset"]) {
    const value = params.get(name);
    if (value) query.set(name, value);
  }
  const games = useQuery({
    queryKey: ["games", squad.id, query.toString()],
    queryFn: ({ signal }) =>
      api<List<Game>>(`/squads/${squad.id}/games?${query}`, { signal }),
    placeholderData: (old) => old,
  });
  const home = `/squads/${squad.id}`;
  return (
    <div className="py-6">
      <title>Games – NBA 2K Squad Analytics</title>
      <div className="mb-4 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-title">Games</h1>
        <div className="flex flex-wrap gap-3">
          <LinkButton to={`${home}/sessions`}>Sessions</LinkButton>
          {!readOnly && (
            <LinkButton look="main" to={`${home}/import`}>
              Add from screenshot
            </LinkButton>
          )}
        </div>
      </div>
      <Filters
        filters={[
          {
            name: "result",
            label: "Result",
            any: "Wins and losses",
            options: [
              { value: "win", label: "Wins" },
              { value: "loss", label: "Losses" },
            ],
          },
          {
            name: "player_id",
            label: "Player",
            any: "All players",
            options: (members.data?.items ?? []).map((m) => ({
              value: m.player_id,
              label: m.display_name,
            })),
          },
          {
            name: "build_id",
            label: "Build",
            any: "All builds",
            options: (builds.data ?? []).map((b) => ({
              value: b.id,
              label: `${b.nickname} (${b.player})`,
            })),
          },
          {
            name: "position",
            label: "Position played",
            any: "All positions",
            options: positions.map((p) => ({ value: p, label: p })),
          },
          {
            name: "include_voided",
            label: "Show",
            any: "Games that count",
            options: [{ value: "true", label: "Voided games too" }],
          },
        ]}
      />
      <div className="mt-4">
        {!games.data ? (
          games.error ? (
            <Failure error={games.error} onRetry={() => void games.refetch()} />
          ) : (
            <Loading what="games" />
          )
        ) : games.data.total === 0 ? (
          <p className="border-t border-line py-6 text-quiet">
            {filters.some((name) => params.has(name))
              ? "No games match these filters."
              : "No games yet. Add the first one from a screenshot of its box score."}
          </p>
        ) : (
          <Table
            label="Games"
            rows={games.data.items}
            rowKey={(g) => g.id}
            total={games.data.total}
            columns={[
              {
                key: "played_at",
                label: "Played",
                cell: (g) => (
                  <Link
                    to={`${home}/games/${g.id}`}
                    className="inline-flex min-h-11 items-center text-accent underline underline-offset-4"
                  >
                    {played(g.played_at, g.created_at)}
                  </Link>
                ),
              },
              {
                key: "result",
                label: "Result",
                cell: (g) => <Result game={g} />,
              },
              {
                key: "opponent",
                label: "Opponent",
                cell: (g) => g.opponent_name,
              },
              {
                key: "lineup",
                label: "Lineup",
                cell: (g) =>
                  g.participants
                    .filter((p) => p.side === "ours" && p.player_id)
                    .map(
                      (p) =>
                        `${p.position_played} ${p.player_name} (${p.build_nickname})`,
                    )
                    .join(", ") || null,
              },
              { key: "status", label: "Status", cell: status },
            ]}
          />
        )}
      </div>
    </div>
  );
}
