import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState, type ReactNode } from "react";

import {
  api,
  ApiError,
  type Assignments,
  type Defender,
  type Game,
  type GamePlayer,
} from "../../api/client";
import { Button } from "../../components/Button";
import { Section } from "../../components/Section";
import { readOnly } from "../../published/mode";

/** What a person says about one defender: the opponents, that nobody knows, or nothing. */
type Answer = string[] | "unknown" | undefined;

const stored = (d: Defender): Answer =>
  d.reason === "marked_unknown"
    ? "unknown"
    : d.classification === "confirmed"
      ? (d.opponent_ids ?? [])
      : undefined;

const same = (a: Answer, b: Answer) =>
  Array.isArray(a) && Array.isArray(b)
    ? a.length === b.length && a.every((id) => b.includes(id))
    : a === b;

const why: Record<string, string> = {
  position_missing: "the position played was not recorded",
  nobody_at_position: "no opponent is recorded at the same position",
  several_at_position: "several opponents are recorded at the same position",
};

export function Matchups({ game, path }: { game: Game; path: string }) {
  const query = useQuery({
    queryKey: ["games", "assignments", game.id, game.revision],
    queryFn: ({ signal }) =>
      api<Assignments>(`${path}/assignments`, { signal }),
  });
  return (
    <Section
      title="Who guarded whom"
      note={
        readOnly
          ? "Without an answer, the opponent at the same position is assumed."
          : "Without an answer, the opponent at the same position is assumed. Choose somebody else if that is wrong, or choose the assumed one to confirm it."
      }
      query={query}
    >
      {(data) =>
        data.defenders.length === 0 ? (
          <p className="text-quiet">None of your players are in this game.</p>
        ) : (
          <Editor
            key={query.dataUpdatedAt}
            game={game}
            path={path}
            saved={data}
          />
        )
      }
    </Section>
  );
}

function Editor({
  game,
  path,
  saved,
}: {
  game: Game;
  path: string;
  saved: Assignments;
}) {
  const queries = useQueryClient();
  const [answers, setAnswers] = useState<Record<string, Answer>>(() =>
    Object.fromEntries(
      saved.defenders.map((d) => [d.participant_id, stored(d)]),
    ),
  );
  const [state, setState] = useState<{ saving?: boolean; error?: string }>({});
  const opponents = game.participants.filter((p) => p.side === "opponent");
  const changed = saved.defenders.filter(
    (d) => !same(stored(d), answers[d.participant_id]),
  );
  const voided = game.voided_at !== null;

  const save = async () => {
    setState({ saving: true });
    try {
      await api(`${path}/assignments`, {
        method: "PUT",
        body: {
          game_revision: saved.game_revision,
          entries: Object.entries(answers).flatMap(([id, answer]) =>
            answer === undefined
              ? []
              : {
                  participant_id: id,
                  status: answer === "unknown" ? "unavailable" : "confirmed",
                  opponent_ids: answer === "unknown" ? [] : answer,
                },
          ),
        },
      });
      await queries.invalidateQueries(); // every matchup statistic may have changed
    } catch (error) {
      setState({
        error:
          error instanceof ApiError
            ? error.message
            : "Something unexpected went wrong.",
      });
    }
  };

  return (
    <>
      {saved.defenders.map((d) => (
        <Row
          key={d.participant_id}
          defender={d}
          player={game.participants.find((p) => p.id === d.participant_id)}
          opponents={opponents}
          answer={answers[d.participant_id]}
          changed={changed.includes(d)}
          disabled={readOnly || voided || state.saving === true}
          onAnswer={(answer) =>
            setAnswers((old) => ({ ...old, [d.participant_id]: answer }))
          }
        />
      ))}
      {readOnly ? null : voided ? (
        <p className="text-quiet">Restore the game to change its matchups.</p>
      ) : (
        <div className="flex flex-wrap items-center gap-3 border-t border-line pt-3">
          <Button
            look="main"
            disabled={changed.length === 0 || state.saving}
            onClick={() => void save()}
          >
            Save matchups
          </Button>
          {changed.length > 0 && (
            <Button
              onClick={() =>
                setAnswers(
                  Object.fromEntries(
                    saved.defenders.map((d) => [d.participant_id, stored(d)]),
                  ),
                )
              }
            >
              Undo changes
            </Button>
          )}
          <p role="status">
            {changed.length > 0
              ? `${changed.length} unsaved ${changed.length === 1 ? "change" : "changes"}`
              : ""}
          </p>
        </div>
      )}
      {state.error && (
        <p role="alert" className="mt-2 text-danger">
          {state.error}
        </p>
      )}
    </>
  );
}

const opponentName = (p: GamePlayer) =>
  p.gamertag ?? (p.is_ai ? "AI player" : `Row ${p.slot}`);

function Row({
  defender: d,
  player,
  opponents,
  answer,
  changed,
  disabled,
  onAnswer,
}: {
  defender: Defender;
  player: GamePlayer | undefined;
  opponents: GamePlayer[];
  answer: Answer;
  changed: boolean;
  disabled: boolean;
  onAnswer: (answer: Answer) => void;
}) {
  const id = useId();
  const chosen = Array.isArray(answer) ? answer : [];
  const assumed = d.classification === "assumed" ? d.opponent_ids?.[0] : null;
  const marked = opponents.find((o) => o.id === d.marked_opponent_id);
  const status =
    answer === "unknown"
      ? "Not known"
      : chosen.length > 0
        ? "Confirmed"
        : assumed
          ? "Assumed"
          : // After an answer is taken back, the server decides again what can be assumed.
            stored(d) !== undefined
            ? "Back to what can be assumed"
            : `Unavailable: ${why[d.reason] ?? "nothing is recorded"}`;
  const option = (
    label: ReactNode,
    checked: boolean,
    onChange: () => void,
    key: string,
  ) => (
    <label
      key={key}
      className="flex min-h-11 cursor-pointer items-center gap-2 rounded-control border border-control px-2 py-1 text-note leading-tight wrap-anywhere transition-colors hover:border-accent has-checked:border-accent has-checked:bg-raised has-disabled:cursor-default has-focus-visible:outline-2 has-focus-visible:outline-accent"
    >
      <input
        type="checkbox"
        checked={checked}
        disabled={disabled}
        onChange={onChange}
        className="shrink-0 accent-accent"
      />
      <span className="min-w-0">{label}</span>
    </label>
  );
  return (
    <div
      role="group"
      aria-labelledby={id}
      className="grid grid-cols-1 items-center gap-x-6 gap-y-2 border-t border-line py-2.5 xl:grid-cols-[11rem_minmax(0,1fr)]"
    >
      <p id={id}>
        <strong>{player?.player_name}</strong>{" "}
        {player?.position_played && (
          <span className="text-quiet">at {player.position_played}</span>
        )}{" "}
        · {status}
        {changed && <span className="text-accent"> · not saved yet</span>}
      </p>
      <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 2xl:grid-cols-6">
        {opponents.map((o) =>
          option(
            <>
              {opponentName(o)}{" "}
              <span className="text-quiet">
                {o.position_played && `(${o.position_played})`}
                {o.id === assumed && " assumed"}
              </span>
            </>,
            chosen.includes(o.id),
            () => {
              const next = chosen.includes(o.id)
                ? chosen.filter((id) => id !== o.id)
                : [...chosen, o.id];
              onAnswer(next.length > 0 ? next : undefined);
            },
            o.id,
          ),
        )}
        {option(
          "Can't tell",
          answer === "unknown",
          () => onAnswer(answer === "unknown" ? undefined : "unknown"),
          "unknown",
        )}
      </div>
      {!readOnly &&
        marked &&
        marked.id !== assumed &&
        !chosen.includes(marked.id) && (
          <p className="flex flex-wrap items-center gap-3 text-quiet xl:col-start-2">
            The arrow on the screenshot marks {opponentName(marked)}.
            <Button disabled={disabled} onClick={() => onAnswer([marked.id])}>
              Use {opponentName(marked)}
            </Button>
          </p>
        )}
    </div>
  );
}
