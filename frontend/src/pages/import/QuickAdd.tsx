import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useId, useState, type ReactNode } from "react";
import { useNavigate } from "react-router";

import type { Overview, Report } from "../../api/analytics";
import {
  api,
  type Game,
  type GameIngestion,
  type IngestionSummary,
  type List,
  type Squad,
} from "../../api/client";
import { Button, LinkButton } from "../../components/Button";
import { Dialog } from "../../components/Dialog";
import { Form } from "../../components/Form";
import { leftEarlyOptions } from "../../components/LeftEarly";
import { selectLook } from "../../components/select";
import { Failure, Loading } from "../../components/states";
import {
  emptyGame,
  isNumber,
  positions,
  toDraft,
  toTexts,
  withQuarters,
} from "./gameDraft";
import { buildLabel, gameLabel } from "./GameFields";
import { most, refusal, sendImages, types } from "./ImageForm";
import { Checks, Screenshots, useChecks, useDraft } from "./review";

type Texts = Record<string, string>;

/** The button in the header, and the panel that adds a game without leaving the page. */
export function QuickAdd({ squad }: { squad: Squad }) {
  const queries = useQueryClient();
  const [open, setOpen] = useState(false);
  const waiting = useQuery({
    queryKey: ["ingestions", squad.id, "waiting"],
    queryFn: ({ signal }) =>
      api<List<IngestionSummary>>(
        `/squads/${squad.id}/ingestions?status=open&limit=1`,
        { signal },
      ),
  });
  const count = waiting.data?.total ?? 0;
  return (
    <>
      <Button
        look="main"
        aria-label={count > 0 ? `Add game, ${count} waiting` : undefined}
        onClick={() => setOpen(true)}
      >
        {count > 0 ? `Add game (${count})` : "Add game"}
      </Button>
      {open && (
        <Panel
          squad={squad}
          waiting={count}
          close={() => {
            setOpen(false);
            void queries.invalidateQueries({ queryKey: ["ingestions"] });
          }}
        />
      )}
    </>
  );
}

function Panel({
  squad,
  waiting,
  close,
}: {
  squad: Squad;
  waiting: number;
  close: () => void;
}) {
  const queries = useQueryClient();
  const [id, setId] = useState<string>();
  const [added, setAdded] = useState<Game>();
  return (
    <Dialog
      title="Add a game"
      wide={id !== undefined && !added}
      onClose={close}
    >
      {added ? (
        <Added
          squad={squad}
          game={added}
          close={close}
          next={() => {
            setId(undefined);
            setAdded(undefined);
          }}
        />
      ) : id ? (
        <Read
          squad={squad}
          id={id}
          close={close}
          added={(game) => {
            setAdded(game);
            void queries.invalidateQueries(); // the page behind shows the game at once
          }}
        />
      ) : (
        <Choose
          squad={squad}
          waiting={waiting}
          close={close}
          uploaded={setId}
        />
      )}
    </Dialog>
  );
}

/** The heading of a step takes the focus, because the button that led here is gone. */
const focus = (heading: HTMLElement | null) => heading?.focus();

function Step({ children }: { children: ReactNode }) {
  return (
    <h3 ref={focus} tabIndex={-1} className="mt-2 text-section outline-none">
      {children}
    </h3>
  );
}

// Xbox names a file after the moment it was taken. The server reads the time of the game from it.
const dated = /\d{4}_\d\d_\d\d-\d\d_\d\d_\d\d\.[a-z]+$/i;

function Choose({
  squad,
  waiting,
  close,
  uploaded,
}: {
  squad: Squad;
  waiting: number;
  close: () => void;
  uploaded: (id: string) => void;
}) {
  const id = useId();
  const queries = useQueryClient();
  const [refused, setRefused] = useState("");
  const [undated, setUndated] = useState<File[]>([]);
  const { mutate, reset, isPending, error } = useMutation({
    mutationFn: (files: File[]) => sendImages(squad.id, "game", files),
    onSuccess: (ingestion) => {
      uploaded(ingestion.id);
      return queries.invalidateQueries({ queryKey: ["ingestions"] });
    },
  });
  const take = (files: File[]) => {
    if (files.length === 0 || isPending) return;
    reset();
    setUndated([]);
    const wrong = files.filter((f) => !types.includes(f.type));
    if (wrong.length > 0)
      return setRefused(
        `${wrong.map((f) => f.name).join(", ")}: not a PNG, JPEG or WebP image`,
      );
    if (files.length > most)
      return setRefused(`At most ${most} images of the same game.`);
    setRefused("");
    if (files.some((f) => dated.test(f.name))) mutate(files);
    else setUndated(files);
  };
  useEffect(() => {
    const paste = (e: ClipboardEvent) =>
      take([...(e.clipboardData?.files ?? [])]);
    document.addEventListener("paste", paste);
    return () => document.removeEventListener("paste", paste);
  });
  const problem = refused || (error && refusal(error));

  return (
    <div
      onDragOver={(e) => e.preventDefault()}
      onDrop={(e) => {
        e.preventDefault();
        take([...e.dataTransfer.files]);
      }}
    >
      <div className="mt-4 rounded-control border border-dashed border-control p-4">
        <label htmlFor={id} className="font-semibold">
          Paste, drop or choose the box score
        </label>
        <p id={`${id}-hint`} className="text-note text-quiet">
          Reading starts at once. Choose several screenshots together only when
          they show the same game.
        </p>
        <input
          id={id}
          type="file"
          multiple
          accept={types.join()}
          aria-describedby={`${id}-hint`}
          aria-disabled={isPending}
          onChange={(e) => {
            take([...(e.target.files ?? [])]);
            e.target.value = ""; // so the same file can be chosen again
          }}
          className="mt-2 w-full text-quiet file:mr-3 file:min-h-11 file:cursor-pointer file:rounded-control file:bg-raised file:px-4 file:text-ink"
        />
      </div>
      <p role="status" className="mt-2 text-quiet">
        {isPending && "Uploading…"}
      </p>
      {problem && (
        <p role="alert" className="text-danger">
          {problem}
        </p>
      )}
      {undated.length > 0 && !isPending && (
        <div role="alert" className="mb-3">
          <p>
            This file's name doesn't say when the game was played, so the game
            would be missing from sessions and date ranges. Choose or drop the
            original Xbox file instead of a copied picture.
          </p>
          <Button className="mt-2" onClick={() => mutate(undated)}>
            Add without a date
          </Button>
        </div>
      )}
      <div className="flex flex-wrap items-center gap-3">
        <Button onClick={close}>Close</Button>
        {waiting > 0 && (
          <LinkButton to={`/squads/${squad.id}/import`}>
            {waiting === 1
              ? "1 screenshot waiting"
              : `${waiting} screenshots waiting`}
          </LinkButton>
        )}
      </div>
    </div>
  );
}

function Read({
  squad,
  id,
  close,
  added,
}: {
  squad: Squad;
  id: string;
  close: () => void;
  added: (game: Game) => void;
}) {
  const path = `/squads/${squad.id}/ingestions/${id}`;
  const review = `/squads/${squad.id}/import/${id}`;
  const [version, setVersion] = useState(0);
  const ingestion = useQuery({
    // Not the key of the full review, which must start from the saved draft and never from this copy.
    queryKey: ["quick-ingestion", id],
    queryFn: ({ signal }) => api<GameIngestion>(path, { signal }),
    gcTime: 0,
    refetchInterval: ({ state }) =>
      state.data?.status === "extracting" ? 1000 : false,
  });
  const now = ingestion.data;
  if (!now)
    return ingestion.error ? (
      <Failure
        error={ingestion.error}
        onRetry={() => void ingestion.refetch()}
      />
    ) : (
      <Loading what="the screenshot" />
    );
  if (now.status === "extracting")
    return (
      <>
        <Step>Reading the screenshot…</Step>
        <p className="my-3 text-quiet">
          This usually takes a few seconds. You can close this and keep looking
          around. The screenshot then waits for you under Add game.
        </p>
        <Button onClick={close}>Close</Button>
      </>
    );
  if (now.status === "confirmed")
    return (
      <>
        <Step>This game was already added</Step>
        <div className="mt-4 flex flex-wrap gap-3">
          <LinkButton
            look="main"
            to={`/squads/${squad.id}/games/${now.game_id}`}
            onClick={close}
          >
            Open the game
          </LinkButton>
          <Button onClick={close}>Close</Button>
        </div>
      </>
    );
  const reason =
    now.status === "needs_review"
      ? needsFullReview(now)
      : "The screenshot couldn't be read.";
  if (reason)
    return (
      <>
        <Step>This one needs the full review</Step>
        <p className="my-3 max-w-prose">{reason}</p>
        <div className="flex flex-wrap gap-3">
          <LinkButton look="main" to={review}>
            Open the full review
          </LinkButton>
          <Button onClick={close}>Close</Button>
        </div>
      </>
    );
  return (
    <Check
      key={version}
      path={path}
      review={review}
      ingestion={now}
      close={close}
      added={added}
      reload={async () => {
        await ingestion.refetch();
        setVersion(version + 1);
      }}
    />
  );
}

// Only the full review can change these.
const fullOnly = /(^|\.)(player_id|is_ai|side|slot|ended_early)$/;

/** Why a game can't be checked by its doubtful values alone. */
export function needsFullReview(now: GameIngestion): string | undefined {
  const rows = now.draft?.participants ?? [];
  const findings = now.findings ?? [];
  if (!now.extraction.payload) return "The screenshot couldn't be read.";
  if (findings.some((f) => f.code === "side_unread"))
    return "It isn't clear which team is yours.";
  for (const side of ["ours", "opponent"])
    if (rows.filter((p) => p.side === side).length !== 5)
      return "A team doesn't have five rows.";
  if ((now.duplicates ?? []).length > 0)
    return "This game may already be recorded.";
  const stranger = rows.find((p, i) => {
    const known = now.suggestions?.[i]?.match.player_id;
    return p.side === "ours" && !p.is_ai && (!known || known !== p.player_id);
  });
  if (stranger)
    return `${stranger.gamertag ?? "A row without a gamertag"} isn't recognised as one of your players.`;
  const texts = toTexts(withQuarters(now.draft ?? emptyGame));
  const other = findings.find(
    (f) =>
      f.severity === "blocking" &&
      (!(f.field in texts) || fullOnly.test(f.field)),
  );
  return other?.message;
}

/** The values to look at, in the order of the screen: doubtful, blank, or part of a finding. */
export function valuesToCheck(now: GameIngestion, texts: Texts): string[] {
  const wanted = new Set([
    ...(now.unsure ?? []),
    ...(now.findings ?? []).map((f) => f.field),
  ]);
  return Object.keys(texts).filter(
    (field) =>
      !fullOnly.test(field) &&
      !/\.(build_id|position_played|left_early)$/.test(field) && // these have their own controls
      (wanted.has(field) ||
        (texts[field] === "" &&
          (field === "result" ||
            (isNumber.test(field) && !field.startsWith("team_stats"))))),
  );
}

function Check({
  path,
  review,
  ingestion,
  close,
  added,
  reload,
}: {
  path: string;
  review: string;
  ingestion: GameIngestion;
  close: () => void;
  added: (game: Game) => void;
  reload: () => Promise<void>;
}) {
  const id = useId();
  const navigate = useNavigate();
  const [shape] = useState(() => withQuarters(ingestion.draft ?? emptyGame));
  const [start] = useState(() => toTexts(shape));
  const draft = useDraft(path, ingestion, start, (texts) =>
    toDraft(shape, texts),
  );
  const { now, texts, change } = draft;
  const checks = useChecks(draft);
  const [fields, setFields] = useState(() => valuesToCheck(ingestion, start));
  // A box stays when it is filled in, and a new finding adds one.
  const more = valuesToCheck(now, texts).filter((f) => !fields.includes(f));
  if (more.length > 0) setFields([...fields, ...more]);
  const label = gameLabel(texts);
  const reason = needsFullReview(now);
  const blank = fields.filter((f) => texts[f] === "").length;
  const score = [texts.our_score, texts.opponent_score].map((s) => s || "?");
  const result = { win: "Win, ", loss: "Loss, " }[texts.result ?? ""] ?? "";

  /** Gamertags of opponents and AI players repeat, so the position tells the rows apart. */
  const name = (field: string) => {
    const row = /^participants\[\d+\]/.exec(field)?.[0];
    if (!row) return label(field);
    const opponent = texts[`${row}.side`] === "opponent";
    if (!opponent && texts[`${row}.is_ai`] !== "true") return label(field);
    const place = [opponent && "opponent", texts[`${row}.position_played`]];
    return `${label(field)} (${place.filter(Boolean).join(" ")})`;
  };
  const note = (field: string) =>
    checks.errors[field] ??
    checks.warnings.find((w) => w.field === field)?.message ??
    (texts[field] === ""
      ? "Not read"
      : now.unsure?.includes(field)
        ? "Unsure"
        : undefined);

  return (
    <>
      <Step>
        {result}
        {score.join("–")}
      </Step>
      <div className="mt-3 grid items-start gap-6 lg:grid-cols-2">
        <div className="min-w-0 lg:sticky lg:top-0">
          <Screenshots ids={ingestion.upload_ids} />
        </div>
        <div className="min-w-0">
          <Form
            submit="Add game"
            working="Adding…"
            blocked={checks.blocked || reason !== undefined}
            save={async () => added(await draft.confirm<Game>(checks.codes))}
          >
            <fieldset className="min-w-0">
              <legend className="font-semibold">
                Position, build and who left early
              </legend>
              <ul>
                {shape.participants.map((p, i) => {
                  if (p.side !== "ours" || p.is_ai) return null;
                  const row = `participants[${i}]`;
                  const build = now.suggestions?.[i]?.build;
                  const select = (
                    field: string,
                    what: string,
                    options: { value: string; label: string }[],
                    none = "Choose",
                  ) => (
                    <select
                      name={field}
                      aria-label={`${what}, ${p.gamertag}`}
                      aria-invalid={checks.errors[field] !== undefined}
                      value={texts[field] ?? ""}
                      onChange={(e) => change({ [field]: e.target.value })}
                      className={`${selectLook} w-full`}
                    >
                      <option value="">{none}</option>
                      {options.map((o) => (
                        <option key={o.value} value={o.value}>
                          {o.label}
                        </option>
                      ))}
                    </select>
                  );
                  return (
                    <li key={row} className="border-t border-line py-2">
                      <p className="break-all">{p.gamertag}</p>
                      <div className="mt-1 grid grid-cols-[6rem_minmax(0,1fr)] gap-2">
                        {select(
                          `${row}.position_played`,
                          "Position played",
                          positions.map((v) => ({ value: v, label: v })),
                        )}
                        {select(
                          `${row}.build_id`,
                          "Build",
                          (build?.options ?? []).map((o) => ({
                            value: o.build_id,
                            label: buildLabel(o),
                          })),
                        )}
                        <div className="col-span-2">
                          {select(
                            `${row}.left_early`,
                            "Left early",
                            leftEarlyOptions,
                            "Played to the end",
                          )}
                        </div>
                      </div>
                      {build && build.reasons.length > 0 && (
                        <p className="mt-1 text-note text-quiet">
                          Evidence: {build.confidence}.{" "}
                          {build.reasons.join(". ")}.
                        </p>
                      )}
                    </li>
                  );
                })}
              </ul>
            </fieldset>
            <fieldset className="min-w-0">
              <legend className="font-semibold">
                {fields.length === 0
                  ? "Every value was read clearly"
                  : fields.length === 1
                    ? "1 value to check"
                    : `${fields.length} values to check`}
              </legend>
              <div className="mt-1 grid gap-3 sm:grid-cols-2">
                {fields.map((field) => {
                  const text = note(field);
                  const props = {
                    id: id + field,
                    name: field,
                    "aria-invalid": checks.errors[field] !== undefined,
                    "aria-describedby": text && `${id + field}-note`,
                    value: texts[field] ?? "",
                  };
                  return (
                    <div key={field}>
                      <label
                        htmlFor={id + field}
                        className="text-note break-words text-quiet"
                      >
                        {name(field)}
                      </label>
                      {field === "result" ? (
                        <select
                          {...props}
                          onChange={(e) => change({ result: e.target.value })}
                          className={`${selectLook} w-full`}
                        >
                          <option value="">Choose</option>
                          <option value="win">Win</option>
                          <option value="loss">Loss</option>
                        </select>
                      ) : (
                        <input
                          {...props}
                          autoComplete="off"
                          inputMode={
                            isNumber.test(field) ? "numeric" : undefined
                          }
                          maxLength={isNumber.test(field) ? 4 : 60}
                          onFocus={(e) => e.target.select()}
                          onChange={(e) => {
                            const { value } = e.target;
                            if (!isNumber.test(field) || /^\d*$/.test(value))
                              change({ [field]: value });
                          }}
                          className={`min-h-11 w-full rounded-control border bg-ground px-3 aria-invalid:border-danger ${
                            texts[field] === ""
                              ? "border-dashed border-control"
                              : "border-line"
                          }`}
                        />
                      )}
                      {text && (
                        <p
                          id={`${id + field}-note`}
                          className={`text-note ${checks.errors[field] ? "text-danger" : "text-accent"}`}
                        >
                          {text}
                        </p>
                      )}
                    </div>
                  );
                })}
              </div>
              {blank > 0 && (
                <p className="mt-2 text-note text-quiet">
                  {blank} still blank. Leave a value blank when the screenshot
                  doesn't show it. It is then not recorded, which isn't 0.
                </p>
              )}
            </fieldset>
            <Checks
              checks={checks}
              failure={draft.failure}
              label={name}
              save={draft.save}
              reload={reload}
            />
            {reason && (
              <p role="alert" className="text-danger">
                {reason} Open the full review to add it.
              </p>
            )}
          </Form>
          <div className="mt-3 flex flex-wrap gap-3">
            <Button
              look={reason ? "main" : "plain"}
              onClick={() => {
                // Failing to save keeps the panel open, where Checks says so.
                draft.save().then(
                  () => navigate(review),
                  () => {},
                );
              }}
            >
              {reason ? "Open the full review" : "See every value"}
            </Button>
            <Button
              onClick={() => {
                draft.save().then(close, () => {});
              }}
            >
              Finish later
            </Button>
          </div>
        </div>
      </div>
    </>
  );
}

function Added({
  squad,
  game,
  close,
  next,
}: {
  squad: Squad;
  game: Game;
  close: () => void;
  next: () => void;
}) {
  // All games, whatever dates the page behind shows.
  const overview = useQuery({
    queryKey: ["analytics", squad.id, "overview", "all games"],
    queryFn: ({ signal }) =>
      api<Report<Overview>>(`/squads/${squad.id}/analytics/overview`, {
        signal,
      }),
    gcTime: 0,
  });
  const record = overview.isFetching ? undefined : overview.data?.data.record;
  return (
    <>
      <Step>
        Added: {game.result === "win" ? "win" : "loss"}, {game.our_score}–
        {game.opponent_score}
      </Step>
      <p role="status" className="my-3 min-h-6 text-win">
        {record && `You're now ${record.wins}–${record.losses}.`}
      </p>
      <div className="flex flex-wrap gap-3">
        <Button look="main" onClick={next}>
          Add the next game
        </Button>
        <LinkButton to={`/squads/${squad.id}/games/${game.id}`} onClick={close}>
          Open the game
        </LinkButton>
        <Button onClick={close}>Close</Button>
      </div>
    </>
  );
}
