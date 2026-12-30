import { useId, type ReactNode } from "react";

import type { GameDraft, Member, Side, Suggestion } from "../../api/client";
import { Button } from "../../components/Button";
import { leftEarlyOptions } from "../../components/LeftEarly";
import { feet } from "../builds/convert";
import { counts, positions, sides } from "./gameDraft";

type Props = {
  shape: GameDraft;
  texts: Record<string, string>;
  errors: Record<string, string>;
  /** What was there before, by field, for values that were changed. Null means it was empty. */
  before: Map<string, unknown>;
  unsure?: string[];
  members: Pick<Member, "player_id" | "display_name">[];
  suggestions: Suggestion[];
  change: (values: Record<string, string>) => void;
};

type BuildOption = NonNullable<Suggestion["build"]>["options"][number];

export const buildLabel = (o: BuildOption) =>
  [
    `${o.nickname} (${o.position})`,
    o.height_in && feet(o.height_in),
    o.overall && `${o.overall} overall`,
  ]
    .filter(Boolean)
    .join(", ");

/** How a field is called in a message. */
export function gameLabel(texts: Record<string, string>) {
  const names: Record<string, string> = {
    our_score: "Your score",
    opponent_score: "Opponent's score",
    result: "Result",
    ended_early: "Ended early",
    is_ai: "AI player",
    reason: "Reason",
    opponent_name: "Opponent's name",
    participants: "Rows",
    "quarters.ours": "Your quarters",
    "quarters.opponent": "Opponent's quarters",
    gamertag: "Gamertag",
    player_id: "Player",
    build_id: "Build",
    position_played: "Position played",
    left_early: "Left early",
    grade: "Grade",
    ...Object.fromEntries(counts.map((c) => [c.key, c.label])),
  };
  return (field: string) => {
    const row = /^participants\[(\d+)\]/.exec(field);
    const last = field.split(".").at(-1) ?? field;
    if (row) return `${names[last] ?? last}, ${rowName(texts, Number(row[1]))}`;
    const total = /^team_stats\.(ours|opponent)\./.exec(field);
    if (total)
      return `${names[last] ?? last}, ${total[1] === "ours" ? "your" : "opponent's"} total`;
    const quarter = /^quarters\.(ours|opponent)\[(\d+)\]$/.exec(field);
    if (quarter)
      return `Quarter ${Number(quarter[2]) + 1}, ${quarter[1] === "ours" ? "your team" : "opponent"}`;
    return names[field] ?? field;
  };
}

function rowName(texts: Record<string, string>, i: number) {
  const row = `participants[${i}]`;
  return (
    texts[`${row}.gamertag`] ||
    `${texts[`${row}.side`] === "ours" ? "your" : "opponent's"} row ${texts[`${row}.slot`]}`
  );
}

/** Everything that can be entered about a game. Reviewing and correcting use the same fields. */
export function GameFields(props: Props) {
  const { shape, texts, errors, before, unsure = [], change } = props;
  const id = useId();
  const label = gameLabel(texts);

  const note = (field: string) => {
    if (errors[field]) return errors[field];
    if (before.has(field)) {
      const value = before.get(field);
      return value === null || value === undefined
        ? "was empty"
        : `was ${String(value)}`;
    }
    return unsure.includes(field) ? "unsure" : undefined;
  };
  const input = (field: string, name: string, numeric = true) => {
    const text = note(field);
    const value = texts[field] ?? "";
    return (
      <>
        <input
          name={field}
          aria-label={name}
          aria-invalid={errors[field] !== undefined}
          aria-describedby={text && id + field}
          autoComplete="off"
          inputMode={
            numeric && !field.endsWith(".grade") ? "numeric" : undefined
          }
          maxLength={numeric ? 4 : 60}
          placeholder={numeric ? "?" : "Not recorded"}
          value={value}
          onFocus={(e) => e.target.select()}
          onChange={(e) => change({ [field]: e.target.value })}
          className={`min-h-11 w-full rounded-control border bg-ground placeholder:text-quiet aria-invalid:border-danger ${
            numeric ? "min-w-9 px-0.5 text-center" : "min-w-32 px-2"
          } ${value === "" ? "border-dashed border-control" : "border-line"}`}
        />
        {text && (
          <span
            id={id + field}
            className={`block text-center text-note font-normal ${errors[field] ? "text-danger" : "text-accent"}`}
          >
            {text}
          </span>
        )}
      </>
    );
  };
  const pick = (
    field: string,
    name: string,
    options: { value: string; label: string }[],
    none = "Choose",
    values: (value: string) => Record<string, string> = (value) => ({
      [field]: value,
    }),
  ) => (
    <>
      <select
        name={field}
        aria-label={name}
        aria-invalid={errors[field] !== undefined}
        aria-describedby={errors[field] && id + field}
        value={texts[field] ?? ""}
        onChange={(e) => change(values(e.target.value))}
        className={`min-h-11 w-full rounded-control border bg-ground px-2 aria-invalid:border-danger ${
          texts[field] || field.endsWith(".left_early") // empty is an answer there
            ? "border-line"
            : "border-dashed border-control"
        }`}
      >
        <option value="">{none}</option>
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
      {errors[field] && (
        <span id={id + field} className="text-note text-danger">
          {errors[field]}
        </span>
      )}
    </>
  );
  const rows = (side: Side) =>
    shape.participants
      .map((_, i) => i)
      .filter((i) => texts[`participants[${i}].side`] === side);
  const quarters = shape.quarters.ours?.length ?? 0;

  return (
    <div className="grid grid-cols-1 gap-6">
      <section aria-labelledby={`${id}-score`}>
        <h2 id={`${id}-score`} className="text-section">
          Score
        </h2>
        <p className="text-note text-quiet">
          A dashed box is not recorded. Type 0 only when the screenshot shows 0.
        </p>
        <Scroll label="Score by quarter">
          <table>
            <thead className="text-note text-quiet">
              <tr>
                <th scope="col" className="pr-3 text-left font-medium">
                  Team
                </th>
                {Array.from({ length: quarters }, (_, q) => (
                  <th key={q} scope="col" className="px-1 font-medium">
                    {q < 4 ? `Q${q + 1}` : `OT${q - 3}`}
                  </th>
                ))}
                <th scope="col" className="px-1 font-medium">
                  Final
                </th>
              </tr>
            </thead>
            <tbody>
              {sides.map(({ side, label: team }) => (
                <tr key={side}>
                  <th scope="row" className="pr-3 text-left">
                    {team}
                  </th>
                  {Array.from({ length: quarters }, (_, q) => (
                    <td key={q} className="w-14 px-1 py-0.5 align-top">
                      {input(
                        `quarters.${side}[${q}]`,
                        `Quarter ${q + 1}, ${team}`,
                      )}
                    </td>
                  ))}
                  <td className="w-16 px-1 py-0.5 align-top font-bold">
                    {input(
                      side === "ours" ? "our_score" : "opponent_score",
                      `Final score, ${team}`,
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </Scroll>
        <div className="mt-2 flex flex-wrap items-end gap-x-6 gap-y-2">
          <div className="w-36">
            <span className="text-note text-quiet">Result</span>
            {pick("result", "Result", [
              { value: "win", label: "Win" },
              { value: "loss", label: "Loss" },
            ])}
          </div>
          <label className="flex min-h-11 items-center gap-2">
            <input
              type="checkbox"
              name="ended_early"
              checked={texts.ended_early === "true"}
              onChange={(e) =>
                change({ ended_early: e.target.checked ? "true" : "" })
              }
            />
            Ended early, so the score may not decide it
          </label>
          <div className="w-56">
            <span className="text-note text-quiet">Opponent's name</span>
            {input("opponent_name", "Opponent's name", false)}
          </div>
        </div>
      </section>

      <Squad {...props} rows={rows("ours")} pick={pick} />

      {sides.map(({ side, label: team }) => (
        <section key={side} aria-labelledby={id + side}>
          <h2 id={id + side} className="text-section">
            {side === "ours" ? "Your box score" : "Opponent's box score"}
          </h2>
          <Scroll label={`${team} box score`}>
            <table className="w-full">
              <thead className="text-note text-quiet">
                <tr>
                  <th scope="col" className="text-left font-medium">
                    Gamertag
                  </th>
                  <th scope="col" className="font-medium">
                    AI
                  </th>
                  <th scope="col" className="font-medium">
                    Grade
                  </th>
                  {counts.map((c) => (
                    <th key={c.key} scope="col" className="font-medium">
                      <abbr title={c.label} className="no-underline">
                        {c.short}
                      </abbr>
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {rows(side).map((i) => {
                  const row = `participants[${i}]`;
                  const name = rowName(texts, i);
                  return (
                    <tr key={i}>
                      <th scope="row" className="p-0.5 align-top font-semibold">
                        {input(`${row}.gamertag`, `Gamertag, ${name}`, false)}
                      </th>
                      <td className="p-0.5 text-center align-top">
                        <label className="flex min-h-11 min-w-8 items-center justify-center">
                          <input
                            type="checkbox"
                            name={`${row}.is_ai`}
                            aria-label={`AI player, ${name}`}
                            checked={texts[`${row}.is_ai`] === "true"}
                            onChange={(e) =>
                              change(
                                e.target.checked
                                  ? {
                                      [`${row}.is_ai`]: "true",
                                      [`${row}.player_id`]: "",
                                      [`${row}.build_id`]: "",
                                      [`${row}.left_early`]: "",
                                    }
                                  : { [`${row}.is_ai`]: "" },
                              )
                            }
                          />
                        </label>
                      </td>
                      <td className="p-0.5 align-top">
                        {input(`${row}.grade`, `Grade, ${name}`)}
                      </td>
                      {counts.map((c) => (
                        <td key={c.key} className="p-0.5 align-top">
                          {input(
                            `${row}.stats.${c.key}`,
                            `${c.label}, ${name}`,
                          )}
                        </td>
                      ))}
                    </tr>
                  );
                })}
                <tr className="border-t border-line">
                  <th scope="row" colSpan={3} className="text-left">
                    Total on the screen
                  </th>
                  {counts.map((c) => (
                    <td key={c.key} className="p-0.5 align-top">
                      {input(
                        `team_stats.${side}.${c.key}`,
                        label(`team_stats.${side}.${c.key}`),
                      )}
                    </td>
                  ))}
                </tr>
              </tbody>
            </table>
          </Scroll>
        </section>
      ))}
    </div>
  );
}

/** Who played on our side, with which build and where, and the evidence for it. */
function Squad({
  texts,
  members,
  suggestions,
  change,
  rows,
  pick,
}: Props & {
  rows: number[];
  pick: (
    field: string,
    name: string,
    options: { value: string; label: string }[],
    none?: string,
    values?: (value: string) => Record<string, string>,
  ) => ReactNode;
}) {
  const id = useId();
  return (
    <section aria-labelledby={id}>
      <h2 id={id} className="text-section">
        Your players
      </h2>
      <p className="text-note text-quiet">
        Only the exact gamertag chooses a player. Check the build each person
        used; their position alone doesn't prove it.
      </p>
      <ul>
        {rows.map((i) => {
          const row = `participants[${i}]`;
          const name = rowName(texts, i);
          const player = texts[`${row}.player_id`];
          const { match, build } = suggestions[i] ?? {};
          const choose = (value: string) => ({
            [`${row}.player_id`]: value,
            [`${row}.build_id`]: "",
            [`${row}.left_early`]: "",
          });
          if (texts[`${row}.is_ai`] === "true")
            return (
              <li key={i} className="border-t border-line py-3 text-quiet">
                <strong>{name}</strong>: an AI player, left out of your squad's
                statistics
              </li>
            );
          // The exact match is offered again when the gamertag was corrected after reading.
          const people =
            match?.player_id && match.player_id !== player
              ? members
                  .filter((m) => m.player_id === match.player_id)
                  .map((m) => ({ ...m, gamertag: "exact match" }))
              : !player
                ? (match?.candidates ?? []).filter((c) =>
                    members.some((m) => m.player_id === c.player_id),
                  )
                : [];
          return (
            <li key={i} className="border-t border-line py-3">
              <p>
                <strong>{name}</strong>{" "}
                <span className="text-note text-quiet">{match?.reason}</span>
              </p>
              <div className="mt-1 grid gap-2 sm:grid-cols-[1fr_1.5fr_6rem_11.5rem]">
                <div>
                  {pick(
                    `${row}.player_id`,
                    `Player, ${name}`,
                    members.map((m) => ({
                      value: m.player_id,
                      label: m.display_name,
                    })),
                    "Nobody chosen",
                    choose,
                  )}
                </div>
                <div>
                  {pick(
                    `${row}.build_id`,
                    `Build, ${name}`,
                    (build?.options ?? []).map((o) => ({
                      value: o.build_id,
                      label: buildLabel(o),
                    })),
                    player ? "Choose the build" : "Choose the player first",
                  )}
                </div>
                <div>
                  {pick(
                    `${row}.position_played`,
                    `Position played, ${name}`,
                    positions.map((p) => ({ value: p, label: p })),
                    "Position",
                  )}
                </div>
                {player && (
                  <div>
                    {pick(
                      `${row}.left_early`,
                      `Left early, ${name}`,
                      leftEarlyOptions,
                      "Played to the end",
                    )}
                  </div>
                )}
              </div>
              {people.length > 0 && (
                <div className="mt-2 flex flex-wrap items-center gap-2">
                  {people.map((p) => (
                    <Button
                      key={p.player_id}
                      onClick={() => change(choose(p.player_id))}
                    >
                      It is {p.display_name} ({p.gamertag})
                    </Button>
                  ))}
                </div>
              )}
              {build && build.reasons.length > 0 && (
                <p className="mt-1 text-note text-quiet">
                  Evidence: {build.confidence}. {build.reasons.join(". ")}.
                </p>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}

function Scroll({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div
      role="region"
      aria-label={label}
      tabIndex={0}
      className="overflow-x-auto"
    >
      {children}
    </div>
  );
}
