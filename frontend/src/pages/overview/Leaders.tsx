import {
  useReport,
  type BuildRating,
  type Entry,
  type Ranked,
} from "../../api/analytics";
import { BuildLink, PlayerLink, SquadLink } from "../../components/analytics";
import { MetricValue, show } from "../../components/MetricValue";
import { gamesLabel, wins } from "../../components/Record";
import { Section } from "../../components/Section";
import { Table } from "../../components/Table";
import { LastTen, lastTen, useLines } from "./lines";

/** The API puts them in order of Game Score, and those with fewer than 5 games last. */
export function Players() {
  const query = useReport<Ranked>("players", {
    metric: "game_score",
    limit: "4",
  });
  const players = (query.data?.data.items ?? []).filter(
    (p) => p.record.games > 0,
  );
  const lines = useLines(
    players.map((p) => ({
      subject: "player",
      id: p.id,
      metric: "game_score",
    })),
  );
  const within = lines.flatMap(lastTen);
  return (
    <Section title="Players by Game Score" query={query}>
      {({ names }) => (
        <>
          {players.length === 0 ? (
            <p className="py-3 text-quiet">No player has a game yet.</p>
          ) : (
            <Table<Entry>
              label="Players by Game Score"
              rows={players}
              rowKey={(p) => p.id}
              columns={[
                {
                  key: "player",
                  label: "Player",
                  cell: (p) => (
                    <>
                      <PlayerLink names={names} id={p.id} />
                      {p.rank === null && (
                        <span className="block text-note font-normal text-quiet">
                          Too few games to rank
                        </span>
                      )}
                    </>
                  ),
                },
                {
                  key: "line",
                  label: "Last 10 games",
                  cell: (p) => (
                    <div className="min-w-24">
                      <LastTen
                        line={lines[players.indexOf(p)]}
                        within={within}
                      />
                    </div>
                  ),
                },
                {
                  key: "score",
                  label: "Average",
                  numeric: true,
                  cell: (p) =>
                    p.metrics.game_score && (
                      <MetricValue
                        metric={p.metrics.game_score}
                        format="number"
                        games={p.record.games}
                      />
                    ),
                },
              ]}
            />
          )}
          <SquadLink to="players">All players</SquadLink>
        </>
      )}
    </Section>
  );
}

/** By the same rating as the Builds page. */
export function BestBuilds() {
  const query = useReport<{ items: BuildRating[] }>("ratings");
  return (
    <Section title="Best builds" query={query}>
      {({ data, names }) => {
        const ranked = data.items.filter((b) => b.rank !== null);
        const rest = data.items.filter(
          (b) => b.rank === null && b.record.games > 0,
        ).length;
        return (
          <>
            {ranked.length > 0 && (
              <Table<BuildRating>
                label="Best builds"
                rows={ranked.slice(0, 3)}
                rowKey={(b) => b.id}
                columns={[
                  {
                    key: "build",
                    label: "Build",
                    cell: (b) => <BuildLink names={names} id={b.id} />,
                  },
                  {
                    key: "record",
                    label: "Won–lost",
                    numeric: true,
                    cell: (b) => wins(b.record),
                  },
                  {
                    key: "rating",
                    label: "Rating",
                    numeric: true,
                    cell: (b) =>
                      b.rating.overall === null ? undefined : (
                        <span className="figure text-section text-prize">
                          {show(b.rating.overall, "number")}
                        </span>
                      ),
                  },
                ]}
              />
            )}
            {ranked.length + rest === 0 ? (
              <p className="py-3 text-quiet">No build has a game yet.</p>
            ) : (
              rest > 0 && (
                <p className="mt-2 text-note text-quiet">
                  {rest} {rest === 1 ? "build has" : "builds have"} fewer than{" "}
                  {gamesLabel(5)} with a full box score, too few to rank.
                </p>
              )
            )}
            <SquadLink to="builds?view=rating">All builds</SquadLink>
          </>
        );
      }}
    </Section>
  );
}
