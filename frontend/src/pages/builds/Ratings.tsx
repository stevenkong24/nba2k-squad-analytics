import { useReport, type BuildRating, type Names } from "../../api/analytics";
import { BuildLink } from "../../components/analytics";
import { show } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table, type Column } from "../../components/Table";
import { gamesLabel, wins } from "../../components/Record";
import { Rank } from "../players/parts";
import { metric } from "../../metrics";

const parts: Record<
  string,
  { label: string; title?: string; format: "number" | "percent" | "signed" }
> = {
  game_score: { label: metric("game_score").label, format: "number" },
  defence: { label: "Opponent's points", format: "number" },
  defence_ts: {
    label: "Opponent's TS",
    title: "Opponent's true shooting",
    format: "percent",
  },
  win_rate: { label: "Win rate", format: "percent" },
  margin: { label: "Scoring margin", format: "signed" },
};

const quiet = (text: string) => <span className="text-quiet">{text}</span>;

/** Builds by their combined rating. Those with too few games follow in their own table, without a rank. */
export function Ratings({
  keep,
}: {
  keep: (id: string, names: Names) => boolean;
}) {
  const query = useReport<{ items: BuildRating[] }>("ratings");
  const columns = (
    names: Names,
    first?: BuildRating,
  ): Column<BuildRating>[] => [
    {
      key: "rated_build",
      label: "Build",
      sort: "ascending",
      value: (b) => names.builds[b.id]?.nickname,
      cell: (b) => <BuildLink names={names} id={b.id} />,
    },
    {
      key: "rating",
      label: "Rating",
      numeric: true,
      sort: "descending",
      value: (b) => b.rating.overall,
      cell: (b) => (
        <span className="inline-block">
          <span className="figure text-section">
            {b.rating.overall === null
              ? quiet("Not available")
              : show(b.rating.overall, "number")}
          </span>
          <span className="block text-note whitespace-nowrap text-quiet">
            {gamesLabel(b.record.games)}, {wins(b.record)}
          </span>
        </span>
      ),
    },
    ...(first?.rating.components ?? []).map(
      ({ key, weight }): Column<BuildRating> => ({
        key: `rating_${key}`,
        label: `${parts[key]?.label ?? key} (${Math.round(weight * 100)}%)`,
        ...(parts[key]?.title && { title: parts[key].title }),
        numeric: true,
        sort: "descending",
        value: (b) => ratingPart(b, key)?.score,
        cell: (b) => {
          const p = ratingPart(b, key);
          if (!p || p.value === null || p.score === null)
            return quiet("Not recorded");
          return (
            <span className="inline-block">
              <span className="tabular-nums">
                {show(p.value, parts[key]?.format ?? "number")}
              </span>
              {key.startsWith("defence") && b.matchups.assumed > 0 && (
                <span className="text-note text-quiet"> (est.)</span>
              )}
              <span className="block text-note text-quiet">
                Scores {show(p.score, "number")}
                {p.games !== b.record.games && ` in ${gamesLabel(p.games)}`}
              </span>
              {key === "defence" && (
                <span className="block text-note text-quiet">
                  {b.matchups.confirmed} confirmed, {b.matchups.assumed} assumed
                </span>
              )}
            </span>
          );
        },
      }),
    ),
  ];
  const ranks: Column<BuildRating>[] = [
    {
      key: "rating_rank",
      label: "Rank",
      numeric: true,
      sort: "ascending",
      value: (b) => b.rank,
      cell: (b) => <Rank>{b.rank}</Rank>,
    },
    {
      key: "rating_position",
      label: "At its position",
      numeric: true,
      sort: "ascending",
      value: (b) => b.position_rank,
      cell: (b) => `${b.position_rank} of ${b.position_total} ${b.position}`,
    },
  ];
  return (
    <Section
      title="Build rating"
      note="Combines every recorded statistic into one score, where 50 is your squad's average. Each part is pulled towards that average while games are few. Opponent's points and true shooting are compared with what your squad allows at the same position; help defence isn't visible. A rating includes the person who played the build."
      query={query}
    >
      {({ data, names }) => {
        const items = data.items.filter((b) => keep(b.id, names));
        const ranked = items.filter((b) => b.rank !== null);
        const rest = items.filter((b) => b.rank === null && b.record.games > 0);
        const [name, ...others] = columns(names, items[0]);
        if (!name || ranked.length + rest.length === 0)
          return (
            <p className="py-3 text-quiet">
              No games yet, so there is nothing to rate.
            </p>
          );
        return (
          <>
            {ranked.length > 0 && (
              <Table
                label="Rated builds"
                rows={ranked}
                rowKey={(b) => b.id}
                columns={[
                  name,
                  ...ranks.slice(
                    0,
                    ranked.some((b) => b.position_total > 1) ? 2 : 1,
                  ),
                  ...others,
                ]}
              />
            )}
            {rest.length > 0 && (
              <>
                <h3 className="mt-4 font-semibold">
                  Fewer than 5 complete box scores, so not ranked
                </h3>
                <Table
                  label="Builds without a rank"
                  rows={rest}
                  rowKey={(b) => b.id}
                  columns={[name, ...others]}
                />
              </>
            )}
          </>
        );
      }}
    </Section>
  );
}

export const ratingPart = (b: BuildRating, key: string) =>
  b.rating.components.find((c) => c.key === key);
