import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useOutletContext } from "react-router";

import {
  playerName,
  type Evaluated,
  type Evaluation,
  type Evidence as EvidenceKind,
  type Names,
  type Recommended,
  type Report,
  type Scores,
} from "../../api/analytics";
import { api, ApiError, type Squad } from "../../api/client";
import { courtMembers, placeLabel } from "../../components/analytics";
import { Button } from "../../components/Button";
import { Court } from "../../components/Court";
import { show, type formats } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Failure, Loading } from "../../components/states";
import { Table } from "../../components/Table";
import { gamesLabel, wins } from "../../components/Record";
import { readOnly } from "../../published/mode";
import { useUrlState } from "../../urlState";
import { useBuilds, useMembers } from "../builds/queries";
import { positions } from "../import/gameDraft";
import { selectLook } from "../../components/select";

const slots = [1, 2, 3, 4];

const parts: Record<string, { label: string; format: keyof typeof formats }> = {
  win_rate: { label: "Win rate", format: "percent" },
  margin: { label: "Scoring margin", format: "signed" },
  offence: { label: "Points scored", format: "number" },
  defence: { label: "Points conceded", format: "number" },
  efficiency: { label: "Members' true shooting", format: "percent" },
  turnovers: { label: "Turnovers", format: "number" },
  rebounding: { label: "Rebound margin", format: "signed" },
  assists: { label: "Assists", format: "number" },
  compatibility: { label: "Build pairs' win rate", format: "percent" },
};
const part = (key: string) =>
  parts[key] ?? { label: key, format: "number" as const };

const evidence: Record<EvidenceKind, { label: string; mark: string }> = {
  historical: { label: "Played result", mark: "bg-win text-on-accent" },
  projection: { label: "Estimate from pairs", mark: "border border-ink" },
  insufficient_evidence: {
    label: "Not enough games",
    mark: "border border-dashed border-control text-quiet",
  },
};

type Setup = {
  components: string[];
  presets: Record<string, Record<string, number>>;
};

const list = (value: string | null) => (value ?? "").split(",").filter(Boolean);

/**
 * The whole question is in the address: p1 to p4 are players, b1 to b4 builds and s1 to s4 positions.
 * The published copy has answers only for players and a preset, so it ignores the rest.
 */
export function OptimiserPage() {
  const squad = useOutletContext<Squad>();
  const [params, setUrl] = useUrlState();
  const members = useMembers(squad.id);
  const builds = useBuilds(squad.id);
  const setup = useQuery({
    queryKey: ["optimiser", "setup"],
    queryFn: ({ signal }) => api<Setup>("/optimiser/setup", { signal }),
    staleTime: Infinity,
  });
  // A changed question clears its old answer.
  const set = (changes: Record<string, string>) =>
    setUrl({ run: "", ...changes });

  const limit = (name: string) => (readOnly ? null : params.get(name));
  const choices = slots.map((n) => ({
    n,
    player: params.get(`p${n}`) ?? "",
    builds: list(limit(`b${n}`)),
    positions: list(limit(`s${n}`)),
  }));
  const weights = limit("weights");
  const preset = params.get("preset") ?? "balanced";
  const opponents = list(limit("vs"));
  const run = params.get("run");

  const complete = choices.every((c) => c.player);
  const exact =
    complete &&
    choices.every((c) => c.builds.length === 1 && c.positions.length === 1);

  const goal = {
    ...(weights !== null && setup.data
      ? {
          weights: Object.fromEntries(
            setup.data.components.map((key, i) => [
              key,
              Number(weights.split(",")[i]) || 0,
            ]),
          ),
        }
      : { preset }),
    opponent_positions: opponents,
  };
  const ready = setup.data !== undefined;
  const ask = <T,>(name: string, body: object) => ({
    queryKey: ["analytics", squad.id, "optimiser", name, body],
    queryFn: ({ signal }: { signal: AbortSignal }) =>
      api<Report<T>>(`/squads/${squad.id}/optimiser/${name}`, {
        method: "POST",
        body,
        signal,
      }),
  });
  const recommended = useQuery({
    ...ask<Recommended>("recommend", {
      ...goal,
      members: choices.map((c) => ({
        player_id: c.player,
        build_ids: c.builds,
        positions: c.positions,
      })),
    }),
    enabled: run === "recommend" && complete && ready,
  });
  const evaluated = useQuery({
    ...ask<Evaluated>("evaluate", {
      ...goal,
      members: choices.map((c) => ({
        player_id: c.player,
        build_id: c.builds[0],
        position: c.positions[0],
      })),
    }),
    enabled: run === "evaluate" && exact && ready,
  });

  const failed = members.error ?? builds.error ?? setup.error;
  const title = <title>Optimiser – NBA 2K Squad Analytics</title>;
  if (!members.data || !builds.data || !setup.data)
    return (
      <>
        {title}
        {failed ? (
          <Failure
            error={failed}
            onRetry={() =>
              void Promise.all([
                members.refetch(),
                builds.refetch(),
                setup.refetch(),
              ])
            }
          />
        ) : (
          <Loading what="the optimiser" />
        )}
      </>
    );
  const toggle = (name: string, values: string[], value: string) =>
    set({
      [name]: (values.includes(value)
        ? values.filter((v) => v !== value)
        : [...values, value]
      ).join(","),
    });

  return (
    <div className="grid grid-cols-1 gap-9 py-6">
      {title}
      <div>
        <h1 className="text-title">Optimiser</h1>
        <p className="mt-1 max-w-prose text-quiet">
          {readOnly
            ? "Choose who plays. Every active build and position is allowed. Your own weights, limits on builds or positions, and opponents need the app itself."
            : "Choose who plays and what each is willing to play. Ticking nothing allows everything."}{" "}
          The answer uses only your own games.
        </p>
      </div>
      {members.data.items.length < slots.length && (
        <p>
          A lineup needs four players, and this squad has{" "}
          {members.data.items.length}.
          {!readOnly && " Add the others on the Players page."}
        </p>
      )}
      <section>
        <div className="grid gap-x-8 gap-y-6 sm:grid-cols-2 lg:grid-cols-4">
          {choices.map((c) => (
            <fieldset key={c.n} className="min-w-0">
              <legend className="sr-only">Player {c.n}</legend>
              <label>
                <span className="block text-note text-quiet">Player {c.n}</span>
                <select
                  className={`${selectLook} w-full`}
                  value={c.player}
                  onChange={(e) =>
                    set({ [`p${c.n}`]: e.target.value, [`b${c.n}`]: "" })
                  }
                >
                  <option value="">Choose a player</option>
                  {members.data.items
                    .filter(
                      (m) =>
                        m.player_id === c.player ||
                        !choices.some((o) => o.player === m.player_id),
                    )
                    .map((m) => (
                      <option key={m.player_id} value={m.player_id}>
                        {m.display_name}
                      </option>
                    ))}
                </select>
              </label>
              {!readOnly && (
                <Ticks
                  label="Positions"
                  options={positions.map((p) => ({ value: p, label: p }))}
                  chosen={c.positions}
                  onToggle={(v) => toggle(`s${c.n}`, c.positions, v)}
                />
              )}
              {!readOnly && c.player && (
                <Ticks
                  label="Builds"
                  options={builds.data
                    .filter((b) => b.player_id === c.player && !b.archived_at)
                    .map((b) => ({
                      value: b.id,
                      label: `${b.nickname} (${b.position})`,
                    }))}
                  chosen={c.builds}
                  onToggle={(v) => toggle(`b${c.n}`, c.builds, v)}
                />
              )}
            </fieldset>
          ))}
        </div>
      </section>
      <section className="grid gap-4">
        <div className="flex flex-wrap items-end gap-3">
          <label>
            <span className="block text-note text-quiet">What matters</span>
            <select
              className={selectLook}
              value={weights === null ? preset : "custom"}
              onChange={(e) =>
                set(
                  e.target.value === "custom"
                    ? {
                        weights: setup.data.components
                          .map((k) => setup.data.presets[preset]?.[k] ?? 0)
                          .join(","),
                      }
                    : {
                        weights: "",
                        preset:
                          e.target.value === "balanced" ? "" : e.target.value,
                      },
                )
              }
            >
              <option value="balanced">Balanced</option>
              <option value="offence">Offence</option>
              <option value="defence">Defence</option>
              {!readOnly && <option value="custom">Your own weights</option>}
            </select>
          </label>
          {(readOnly ? [] : slots.slice(0, 2)).map((n) => (
            <label key={n}>
              <span className="block text-note text-quiet">
                {n === 1 ? "Against a" : "and another"}
              </span>
              <select
                className={selectLook}
                value={opponents[n - 1] ?? ""}
                disabled={n > opponents.length + 1}
                onChange={(e) => {
                  const next = [...opponents];
                  next[n - 1] = e.target.value;
                  set({ vs: next.filter(Boolean).join(",") });
                }}
              >
                <option value="">Any team</option>
                {positions.map((p) => (
                  <option key={p} value={p}>
                    {p}
                  </option>
                ))}
              </select>
            </label>
          ))}
        </div>
        {weights !== null && (
          <Weights
            key={weights}
            components={setup.data.components}
            values={weights.split(",")}
            onChange={(next) => set({ weights: next.join(",") })}
            onReset={() => set({ weights: "" })}
          />
        )}
      </section>
      <div className="flex flex-wrap items-center gap-3">
        <Button
          look="main"
          disabled={!complete}
          onClick={() => setUrl({ run: "recommend" })}
        >
          Find the best lineups
        </Button>
        {!readOnly && (
          <Button disabled={!exact} onClick={() => setUrl({ run: "evaluate" })}>
            Rate this exact lineup
          </Button>
        )}
        <p className="text-note text-quiet">
          {!complete
            ? "Choose four players first."
            : !readOnly &&
              !exact &&
              "To rate one lineup, tick one build and one position for each player."}
        </p>
      </div>
      {run === "recommend" && complete && (
        <Section
          title="Recommendations"
          query={recommended}
          key={`r${params.toString()}`}
        >
          {(r) => <Recommendations report={r} />}
        </Section>
      )}
      {run === "evaluate" && exact && (
        <Section title="This lineup" query={evaluated}>
          {({ data, names }) => (
            <>
              <About basis={data} />
              <Details evaluation={data.evaluation} names={names} />
            </>
          )}
        </Section>
      )}
      <Refusal error={recommended.error ?? evaluated.error} />
    </div>
  );
}

/** Says what each refused field needs. The section above already says that the request failed. */
function Refusal({ error }: { error: Error | null }) {
  if (!(error instanceof ApiError) || error.fields.length === 0) return null;
  return (
    <ul className="text-danger">
      {error.fields.map((f) => {
        const n = /^members\[(\d)\]/.exec(f.field)?.[1];
        return (
          <li key={f.field}>
            {n !== undefined && `Player ${Number(n) + 1}: `}
            {f.message}
          </li>
        );
      })}
    </ul>
  );
}

function Ticks({
  label,
  options,
  chosen,
  onToggle,
}: {
  label: string;
  options: { value: string; label: string }[];
  chosen: string[];
  onToggle: (value: string) => void;
}) {
  return (
    <fieldset className="mt-3">
      <legend className="text-note text-quiet">
        {label}
        {chosen.length === 0 && options.length > 0 && ": all allowed"}
      </legend>
      {options.length === 0 && (
        <p className="text-quiet">None yet. Add one on the Builds page.</p>
      )}
      <div className="flex flex-wrap gap-1.5">
        {options.map((o) => (
          <label
            key={o.value}
            className="flex min-h-11 cursor-pointer items-center gap-1.5 rounded-control border border-control px-2 has-checked:border-accent has-checked:bg-raised has-focus-visible:outline-2 has-focus-visible:outline-accent"
          >
            <input
              type="checkbox"
              className="accent-accent"
              checked={chosen.includes(o.value)}
              onChange={() => onToggle(o.value)}
            />
            {o.label}
          </label>
        ))}
      </div>
    </fieldset>
  );
}

function Weights({
  components,
  values,
  onChange,
  onReset,
}: {
  components: string[];
  values: string[];
  onChange: (values: string[]) => void;
  onReset: () => void;
}) {
  const [texts, setTexts] = useState(values);
  const wrong = (t: string) => !/^\d{1,3}$/.test(t) || Number(t) > 100;
  const save = () => {
    if (!texts.some(wrong) && texts.join() !== values.join()) onChange(texts);
  };
  return (
    <fieldset>
      <legend className="text-note text-quiet">
        Weights from 0 to 100. Only their proportions matter.
      </legend>
      <div className="flex flex-wrap items-end gap-3">
        {components.map((key, i) => (
          <label key={key} className="w-28">
            <span className="block text-note text-quiet">
              {part(key).label}
            </span>
            <input
              type="number"
              min={0}
              max={100}
              value={texts[i] ?? "0"}
              aria-invalid={wrong(texts[i] ?? "0")}
              onChange={(e) =>
                setTexts(texts.map((t, n) => (n === i ? e.target.value : t)))
              }
              onBlur={save}
              onKeyDown={(e) => e.key === "Enter" && save()}
              className="min-h-11 w-full rounded-control border border-control bg-panel px-3 aria-invalid:border-danger"
            />
          </label>
        ))}
        <Button onClick={onReset}>Reset to preset</Button>
      </div>
      {texts.some(wrong) && (
        <p role="alert" className="mt-1 text-danger">
          Each weight must be a whole number from 0 to 100.
        </p>
      )}
    </fieldset>
  );
}

const About = ({ basis }: { basis: Evaluated | Recommended }) => (
  <p className="mb-3 max-w-prose text-quiet">
    Based on {gamesLabel(basis.games)} of your squad
    {basis.opponents &&
      ` against teams with ${basis.opponents.positions.join(" and ")}. ${gamesLabel(basis.opponents.unknown_games)} left out, because an opponent's position is unknown. Opponents' builds are never known`}
    . 50 is your squad's average.
  </p>
);

const EvidenceMark = ({ kind }: { kind: EvidenceKind }) => (
  <span
    className={`inline-block rounded-mark px-2 py-0.5 text-note font-semibold whitespace-nowrap ${evidence[kind].mark}`}
  >
    {evidence[kind].label}
  </span>
);

const scoresOf = (e: Evaluation): Scores | null => e.historical ?? e.projection;

function Recommendations({
  report: { data, names },
}: {
  report: Report<Recommended>;
}) {
  const all = [...data.historical, ...data.projections];
  const [at, setAt] = useState(0);
  const current = all[at];
  if (!current)
    return (
      <>
        <About basis={data} />
        <EvidenceMark kind="insufficient_evidence" />
        <p className="mt-2 max-w-prose">{data.reason}</p>
        <p className="max-w-prose text-quiet">
          {readOnly
            ? "Play more games together with the same builds and positions."
            : "Play more games together, or allow builds and positions you have already played."}
        </p>
      </>
    );
  const group = (
    title: string,
    note: string,
    items: Evaluation[],
    total: number,
    first: number,
  ) =>
    items.length > 0 && (
      <fieldset>
        <legend className="font-semibold">{title}</legend>
        <p className="mb-2 text-note text-quiet">
          {note}{" "}
          {total > items.length && `The best ${items.length} of ${total}.`}
        </p>
        {items.map((e, i) => (
          <label
            key={i}
            className="flex cursor-pointer items-center justify-between gap-3 border-t border-line px-3 py-2.5 hover:bg-panel has-checked:rounded-control has-checked:border-transparent has-checked:bg-raised has-focus-visible:outline-2 has-focus-visible:outline-accent"
          >
            <input
              type="radio"
              name="recommendation"
              className="sr-only"
              checked={at === first + i}
              onChange={() => setAt(first + i)}
            />
            <span>
              {e.members.map((m) => placeLabel(names, m)).join(", ")}
              <span className="block text-note text-quiet">
                {e.evidence === "historical"
                  ? `${gamesLabel(e.games)}, ${wins(e.record)}`
                  : `${gamesLabel(e.games)} like this, pairs have at least ${gamesLabel(Math.min(...e.pairs.map((p) => p.games)))}`}
              </span>
            </span>
            <span className="text-section font-bold tabular-nums">
              {scoresOf(e)?.overall?.toFixed(1)}
              {e.evidence === "projection" && (
                <span className="text-note font-normal text-quiet">
                  {" "}
                  (est.)
                </span>
              )}
            </span>
          </label>
        ))}
      </fieldset>
    );
  return (
    <>
      <About basis={data} />
      <p className="mb-4 max-w-prose text-quiet">
        Of {data.candidates} possible{" "}
        {data.candidates === 1 ? "lineup" : "lineups"},{" "}
        {data.insufficient_total}{" "}
        {data.insufficient_total === 1 ? "has" : "have"} too few games to judge.
      </p>
      <div className="grid gap-x-8 gap-y-6 lg:grid-cols-[minmax(0,8fr)_minmax(20rem,5fr)]">
        <Court members={courtMembers(current, names)} />
        <div className="grid content-start gap-6">
          {group(
            "Played results",
            "At least 5 games with exactly this lineup.",
            data.historical,
            data.historical_total,
            0,
          )}
          {group(
            "Estimates",
            "Too few games like this, so their six pairs are averaged.",
            data.projections,
            data.projection_total,
            data.historical.length,
          )}
        </div>
      </div>
      <div aria-live="polite" className="mt-6">
        <Details evaluation={current} names={names} />
      </div>
    </>
  );
}

function Details({
  evaluation: e,
  names,
}: {
  evaluation: Evaluation;
  names: Names;
}) {
  const scores = scoresOf(e);
  type Row = Scores["components"][number];
  const reasons = (
    title: string,
    items: Evaluation["strengths"],
    none: string,
  ) => (
    <div>
      <h3 className="font-semibold">{title}</h3>
      {items.length === 0 ? (
        <p className="text-quiet">{none}</p>
      ) : (
        <ul>
          {items.map((s) => (
            <li key={s.component} className="border-t border-line py-1.5">
              {s.text}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
  return (
    <div className="grid grid-cols-1 gap-6">
      <div>
        <p className="mb-1">
          <EvidenceMark kind={e.evidence} />
        </p>
        <p className="text-title font-bold [font-stretch:78%]">
          {scores?.overall != null
            ? `Scores ${scores.overall.toFixed(1)}${e.evidence === "projection" ? " (est.)" : ""}`
            : "No overall score"}
        </p>
        <p className="text-quiet">
          {e.members.map((m) => placeLabel(names, m)).join(", ")}.{" "}
          {e.games > 0
            ? `Played ${gamesLabel(e.games)}: ${wins(e.record)}${e.record.win_rate.value !== null ? `, ${show(e.record.win_rate.value, "percent")} won` : ""}.`
            : "Never played like this."}
        </p>
        {e.explanation.map((text) => (
          <p key={text} className="max-w-prose">
            {text}
          </p>
        ))}
      </div>
      {scores ? (
        <>
          <div className="grid gap-6 md:grid-cols-2">
            {reasons(
              "Strengths",
              e.strengths,
              "Nothing is clearly above your average.",
            )}
            {reasons(
              "Weaknesses",
              e.weaknesses,
              "Nothing is clearly below your average.",
            )}
          </div>
          <div>
            <h3 className="font-semibold">How the score is made</h3>
            <Table<Row>
              label="Components"
              rows={scores.components}
              rowKey={(c) => c.key}
              columns={[
                { key: "part", label: "Part", cell: (c) => part(c.key).label },
                {
                  key: "score",
                  label: "Score",
                  numeric: true,
                  cell: (c) =>
                    c.score === null ? (
                      <span className="text-quiet">
                        Unknown, {gamesLabel(c.games)}
                      </span>
                    ) : (
                      <span className="font-semibold">
                        {c.score.toFixed(1)}
                      </span>
                    ),
                },
                ...(
                  [
                    ["value", e.evidence === "projection" ? "Pairs" : "Lineup"],
                    ["adjusted", "Adjusted"],
                    ["average", "Squad average"],
                  ] as const
                ).map(([key, label]) => ({
                  key,
                  label,
                  numeric: true,
                  cell: (c: Row) =>
                    c[key] === null ? (
                      <span className="text-quiet">Unknown</span>
                    ) : (
                      show(c[key], part(c.key).format)
                    ),
                })),
                {
                  key: "games",
                  label: "Games",
                  numeric: true,
                  cell: (c) => c.games,
                },
                {
                  key: "weight",
                  label: "Weight",
                  numeric: true,
                  cell: (c) => `${Math.round(c.weight * 100)}%`,
                },
              ]}
            />
            <p className="max-w-prose text-note text-quiet">
              Adjusted means pulled towards the squad's average when there are
              few games. Fewer points conceded and turnovers score higher.
            </p>
          </div>
        </>
      ) : null}
      {e.evidence !== "historical" && (
        <div>
          <h3 className="font-semibold">Games of each pair</h3>
          <ul className="max-w-xl">
            {e.pairs.map((p, i) => (
              <li
                key={i}
                className="flex justify-between gap-4 border-t border-line py-1.5"
              >
                <span>
                  {p.members
                    .map(
                      (m) => `${playerName(names, m.player_id)} ${m.position}`,
                    )
                    .join(" and ")}
                </span>
                <span className="whitespace-nowrap tabular-nums">
                  {gamesLabel(p.games)}
                  {p.games < 5 && (
                    <span className="text-quiet">
                      , {5 - p.games} more needed
                    </span>
                  )}
                </span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}
