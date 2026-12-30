import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useNavigate, useOutletContext } from "react-router";

import {
  api,
  ApiError,
  type FieldError,
  type Game,
  type GameDraft,
  type Member,
  type Squad,
} from "../../api/client";
import { Button, LinkButton } from "../../components/Button";
import { Failure, Loading, Notice } from "../../components/states";
import { useBuilds, useMembers, type SquadBuild } from "../builds/queries";
import { toDraft, toTexts, withQuarters } from "../import/gameDraft";
import { GameFields, gameLabel } from "../import/GameFields";
import { Screenshots } from "../import/review";
import { shown, useGame } from "./parts";

export function CorrectGame() {
  const squad = useOutletContext<Squad>();
  const { path, game } = useGame();
  const members = useMembers(squad.id);
  const builds = useBuilds(squad.id);
  const [version, setVersion] = useState(0);
  const body = () => {
    for (const query of [game, members, builds])
      if (query.error && !query.data)
        return (
          <Failure error={query.error} onRetry={() => void query.refetch()} />
        );
    if (!game.data || !members.data || !builds.data)
      return <Loading what="the game" />;
    if (game.data.voided_at)
      return (
        <Notice title="This game is voided">
          Restore it before you correct it.
        </Notice>
      );
    return (
      <Editor
        key={version}
        path={path}
        game={game.data}
        members={withFormer(members.data.items, game.data)}
        builds={builds.data}
        reload={async () => {
          await game.refetch();
          setVersion(version + 1);
        }}
      />
    );
  };
  return (
    <>
      <title>Correct game – NBA 2K Squad Analytics</title>
      {body()}
    </>
  );
}

type Person = Pick<Member, "player_id" | "display_name">;

/** Somebody who left the squad still played in this game. */
function withFormer(members: Person[], game: Game): Person[] {
  const former = game.participants.flatMap((p) =>
    p.player_id && !members.some((m) => m.player_id === p.player_id)
      ? [{ player_id: p.player_id, display_name: p.player_name ?? "" }]
      : [],
  );
  return [...members, ...former];
}

/** What can be entered about a game, without the rest of what the API says about it. */
const editable = (g: Game): GameDraft =>
  withQuarters({
    our_score: g.our_score,
    opponent_score: g.opponent_score,
    result: g.result,
    ended_early: g.ended_early,
    opponent_name: g.opponent_name,
    quarters: g.quarters,
    team_stats: g.team_stats,
    participants: g.participants.map((p) => ({
      side: p.side,
      slot: p.slot,
      gamertag: p.gamertag,
      is_ai: p.is_ai,
      player_id: p.player_id,
      build_id: p.build_id,
      position_played: p.position_played,
      left_early: p.left_early,
      grade: p.grade,
      stats: p.stats,
    })),
  });

function Editor({
  path,
  game,
  members,
  builds,
  reload,
}: {
  path: string;
  game: Game;
  members: Person[];
  builds: SquadBuild[];
  reload: () => Promise<void>;
}) {
  const squad = useOutletContext<Squad>();
  const queries = useQueryClient();
  const navigate = useNavigate();
  const id = useId();
  const [revision] = useState(game.revision); // of the game these edits started from
  const [shape] = useState(() => editable(game));
  const [start] = useState(() => toTexts(shape));
  const [texts, setTexts] = useState(start);
  const [reason, setReason] = useState("");
  const [accepted, setAccepted] = useState<string[]>([]);
  const page = `/squads/${squad.id}/games/${game.id}`;
  const save = useMutation({
    mutationFn: async () => {
      if (reason.trim() === "")
        throw new ApiError("validation_failed", "", [
          {
            field: "reason",
            code: "required",
            message: "Say why you change this game",
          },
        ]);
      await api(path, {
        method: "PUT",
        body: {
          revision,
          reason,
          acknowledged_warnings: accepted,
          game: toDraft(shape, texts),
        },
      });
      await queries.invalidateQueries(); // every statistic may have changed
      await navigate(page, { state: { done: "The correction was saved." } });
    },
  });
  const error = save.error instanceof ApiError ? save.error : undefined;
  const warnings =
    error?.type === "unacknowledged_warnings" ? error.fields : [];
  const problems = error && warnings.length === 0 ? error.fields : [];
  const codes = (list: FieldError[]) => list.map((f) => `${f.field}:${f.code}`);

  const change = (values: Record<string, string>) => {
    setTexts((old) => ({ ...old, ...values }));
    setAccepted([]); // a later value can make an accepted warning mean something else
    save.reset();
  };
  const label = gameLabel(texts);
  const changed = Object.keys(texts).filter((f) => texts[f] !== start[f]);
  const value = (field: string, text: string | undefined) => {
    if (field.endsWith(".player_id"))
      return text
        ? members.find((m) => m.player_id === text)?.display_name
        : "nobody";
    if (field.endsWith(".build_id"))
      return builds.find((b) => b.id === text)?.nickname ?? "no build";
    if (field === "ended_early" || field.endsWith(".is_ai"))
      return text ? "yes" : "no";
    return shown(text, field);
  };
  const suggestions = shape.participants.map((p, i) => {
    const player = texts[`participants[${i}].player_id`];
    return {
      match: {
        status: "",
        player_id: null,
        reason: "",
        candidates: [],
      },
      build: {
        build_id: null,
        confidence: "low" as const,
        reasons: [],
        options: builds
          .filter(
            (b) =>
              b.player_id === player &&
              b.edition === game.edition &&
              (!b.archived_at || b.id === p.build_id),
          )
          .map((b) => ({ ...b, build_id: b.id, games: 0 })),
      },
    };
  });
  return (
    <div className="py-6">
      <h1 className="text-title">Correct game</h1>
      <div className="mt-4 grid grid-cols-1 items-start gap-6 2xl:grid-cols-[1fr_2fr]">
        <div className="min-w-0 2xl:sticky 2xl:top-4">
          <Screenshots ids={game.upload_ids} />
        </div>
        <form
          noValidate
          className="grid min-w-0 grid-cols-1 gap-6"
          onSubmit={(e) => {
            e.preventDefault();
            if (!save.isPending && changed.length > 0) save.mutate();
          }}
        >
          <GameFields
            shape={shape}
            texts={texts}
            errors={Object.fromEntries(
              problems.map((f) => [f.field, f.message]),
            )}
            before={
              new Map(
                changed
                  .filter((f) => !/\.(player_id|build_id)$/.test(f))
                  .map((f) => [f, start[f] || null]),
              )
            }
            members={members}
            suggestions={suggestions}
            change={change}
          />
          <section aria-labelledby={`${id}-changes`}>
            <h2 id={`${id}-changes`} className="text-section">
              Your changes
            </h2>
            {changed.length > 0 ? (
              <ul>
                {changed.map((f) => (
                  <li key={f}>
                    {label(f)}: {value(f, start[f])} → {value(f, texts[f])}
                  </li>
                ))}
              </ul>
            ) : (
              <p className="text-quiet">Nothing is changed yet.</p>
            )}
          </section>
          <div className="max-w-prose">
            <label htmlFor={id} className="font-semibold">
              Reason
            </label>
            <p id={`${id}-hint`} className="text-note text-quiet">
              It is kept in the game's history.
            </p>
            <input
              id={id}
              name="reason"
              autoComplete="off"
              maxLength={500}
              value={reason}
              onChange={(e) => {
                setReason(e.target.value);
                if (problems.length > 0) save.reset();
              }}
              aria-invalid={problems.some((f) => f.field === "reason")}
              aria-describedby={`${id}-hint`}
              className="mt-1 min-h-11 w-full rounded-control border border-control bg-ground px-3 hover:border-accent aria-invalid:border-danger"
            />
          </div>
          {save.error && warnings.length === 0 && (
            <div role="alert" className="text-danger">
              <p>Not saved. {problems.length === 0 && save.error.message}</p>
              <ul>
                {problems.map((f) => (
                  <li key={f.field + f.code}>
                    {label(f.field)}: {f.message}
                  </li>
                ))}
              </ul>
              {error?.type === "revision_conflict" && (
                <div className="mt-2 grid justify-items-start gap-2 text-ink">
                  <p>
                    Your edits are still here. Compare them with the{" "}
                    <a
                      href={page}
                      target="_blank"
                      rel="noreferrer"
                      className="text-accent underline underline-offset-4"
                    >
                      game as it is now
                    </a>{" "}
                    before you start again.
                  </p>
                  <Button onClick={() => void reload()}>
                    Drop my edits and load the newer game
                  </Button>
                </div>
              )}
            </div>
          )}
          {warnings.length > 0 && (
            <div role="alert">
              <h2 className="text-section">Not saved yet. Please check</h2>
              <ul>
                {warnings.map((f) => (
                  <li key={f.field + f.code}>
                    {label(f.field)}: {f.message}
                  </li>
                ))}
              </ul>
              <label className="flex min-h-11 items-center gap-2">
                <input
                  type="checkbox"
                  checked={codes(warnings).every((c) => accepted.includes(c))}
                  onChange={(e) =>
                    setAccepted(e.target.checked ? codes(warnings) : [])
                  }
                />
                I checked these, and they can stay as they are
              </label>
            </div>
          )}
          <div className="flex gap-3">
            <Button
              type="submit"
              look={changed.length > 0 ? "main" : "plain"}
              disabled={changed.length === 0}
              aria-disabled={save.isPending}
            >
              {save.isPending ? "Saving…" : "Save correction"}
            </Button>
            <LinkButton to={page}>Cancel</LinkButton>
          </div>
        </form>
      </div>
    </div>
  );
}
