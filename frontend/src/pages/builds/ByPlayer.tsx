import { useReport, type BuildRating } from "../../api/analytics";
import { SquadLink } from "../../components/analytics";
import { show } from "../../components/MetricValue";
import { gamesLabel, wins } from "../../components/Record";
import { Section } from "../../components/Section";
import { Table } from "../../components/Table";
import { LastTen, lastTen, useLines } from "../overview/lines";
import type { SquadBuild } from "./queries";
import { ratingPart } from "./Ratings";

type Row = { build: SquadBuild; rated?: BuildRating };

const quiet = (text: string) => <span className="text-quiet">{text}</span>;

/** Each player's own builds, in the order of the rating. One without a rank says what is missing, because its rating would read as advice. */
export function ByPlayer({ builds }: { builds: SquadBuild[] }) {
  const query = useReport<{ items: BuildRating[] }>("ratings");
  const ratings = query.data?.data.items ?? [];
  const played = ratings.filter(
    (r) => r.record.games > 0 && builds.some((b) => b.id === r.id),
  );
  const lines = useLines(
    played.map((r) => ({ subject: "build", id: r.id, metric: "game_score" })),
  );
  const within = lines.flatMap(lastTen);
  const rows: Row[] = [
    ...played.flatMap((rated) =>
      builds
        .filter((b) => b.id === rated.id)
        .map((build) => ({ build, rated })),
    ),
    ...builds
      .filter((b) => !played.some((r) => r.id === b.id))
      .map((build) => ({ build })),
  ];
  const players = [...new Map(builds.map((b) => [b.player_id, b.player]))];
  return (
    <Section
      title="Each player's builds"
      note="Best rated first, where 50 is your squad's average. A rating needs 5 games with a full box score. The line is the Game Score of the last ten games."
      query={query}
    >
      {() => (
        <div className="mt-4 grid grid-cols-1 gap-x-12 gap-y-9 lg:grid-cols-2">
          {players.map(([id, name]) => (
            <section key={id} className="min-w-0">
              <h3 className="text-section font-semibold">
                <SquadLink to={`players/${id}`}>{name}</SquadLink>
              </h3>
              <Table<Row>
                label={`Builds of ${name}`}
                rows={rows.filter((r) => r.build.player_id === id)}
                rowKey={(r) => r.build.id}
                columns={[
                  {
                    key: "build",
                    label: "Build",
                    cell: ({ build }) => (
                      <>
                        <SquadLink to={`builds/${build.id}`}>
                          {build.nickname}
                        </SquadLink>
                        <span className="block text-note font-normal text-quiet">
                          {build.position} build
                          {build.archived_at && ", archived"}
                        </span>
                      </>
                    ),
                  },
                  {
                    key: "rating",
                    label: "Rating",
                    numeric: true,
                    cell: ({ rated }) => <Rating rated={rated} />,
                  },
                  {
                    key: "record",
                    label: "Won–lost",
                    numeric: true,
                    cell: ({ rated }) =>
                      rated ? wins(rated.record) : quiet("No games yet"),
                  },
                  {
                    key: "game_score",
                    label: "Game Score",
                    numeric: true,
                    cell: ({ rated }) => {
                      if (!rated) return "";
                      const score = ratingPart(rated, "game_score");
                      if (!score || score.value === null) return null;
                      return (
                        <>
                          {show(score.value, "number")}
                          {score.games !== rated.record.games && (
                            <span className="block text-note text-quiet">
                              in {score.games} of{" "}
                              {gamesLabel(rated.record.games)}
                            </span>
                          )}
                        </>
                      );
                    },
                  },
                  {
                    key: "line",
                    label: "Last 10",
                    cell: ({ rated }) =>
                      rated ? (
                        <div className="min-w-20">
                          <LastTen
                            line={lines[played.indexOf(rated)]}
                            within={within}
                          />
                        </div>
                      ) : (
                        ""
                      ),
                  },
                ]}
              />
            </section>
          ))}
        </div>
      )}
    </Section>
  );
}

function Rating({ rated }: { rated: BuildRating | undefined }) {
  if (rated && rated.rank !== null && rated.rating.overall !== null)
    return (
      <span className="text-section font-semibold">
        {show(rated.rating.overall, "number")}
      </span>
    );
  const full = rated && ratingPart(rated, "game_score")?.games;
  const missing = 5 - (full ?? 0);
  if (missing <= 0) return quiet("Not available");
  return (
    <span className="text-note text-quiet">
      <span className="whitespace-nowrap">Needs {missing}</span>{" "}
      <span className="whitespace-nowrap">
        more {missing === 1 ? "game" : "games"}
      </span>
    </span>
  );
}
