import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef, useState, type FormEvent } from "react";
import { useNavigate, useOutletContext, useParams } from "react-router";

import {
  api,
  ApiError,
  type Attribute,
  type Build,
  type BuildDraft,
  type BuildPayload,
  type Ingestion,
  type Member,
  type Squad,
} from "../../api/client";
import { Button, LinkButton } from "../../components/Button";
import { Dialog } from "../../components/Dialog";
import { Form, SelectField } from "../../components/Form";
import { Failure, Loading, Notice } from "../../components/states";
import { BuildFields } from "./BuildForm";
import { toDraft, toTexts } from "./convert";
import { useAttributes, useMembers } from "./queries";

const saveDelay = 500; // milliseconds after the last change

const emptyDraft: BuildDraft = {
  player_id: null,
  nickname: null,
  position: null,
  height_in: null,
  weight_lb: null,
  wingspan_in: null,
  overall: null,
  attributes: null,
};

export function ReviewBuild() {
  const squad = useOutletContext<Squad>();
  const { ingestionId = "" } = useParams();
  const path = `/squads/${squad.id}/ingestions/${ingestionId}`;
  const [version, setVersion] = useState(0);
  const ingestion = useQuery({
    queryKey: ["ingestion", ingestionId],
    queryFn: ({ signal }) => api<Ingestion>(path, { signal }),
    gcTime: 0, // the form copies the draft once, so it must never start from an old copy
    refetchInterval: ({ state }) =>
      state.data?.status === "extracting" ? 1000 : false,
  });
  const byHand = useMutation({
    mutationFn: () =>
      api(`${path}/draft`, {
        method: "PUT",
        body: {
          revision: ingestion.data?.revision,
          draft: ingestion.data?.draft ?? emptyDraft,
        },
      }),
    onSuccess: () => ingestion.refetch(),
  });
  const members = useMembers(squad.id);
  const attributes = useAttributes(ingestion.data?.edition ?? "nba2k27");
  const title = <title>Check build – NBA 2K Squad Analytics</title>;
  const builds = `/squads/${squad.id}/builds`;

  for (const query of [ingestion, members, attributes])
    if (query.error && !query.data)
      return (
        <>
          {title}
          <Failure error={query.error} onRetry={() => void query.refetch()} />
        </>
      );
  if (!ingestion.data || !members.data || !attributes.data)
    return (
      <>
        {title}
        <Loading what="the screenshot" />
      </>
    );

  switch (ingestion.data.status) {
    case "extracting":
      return (
        <>
          {title}
          <p role="status" className="py-10 text-quiet">
            Reading the screenshot… This usually takes a few seconds. You can
            leave and come back to this address.
          </p>
        </>
      );
    case "extraction_failed":
      return (
        <div className="py-6">
          {title}
          <h1 className="text-title">The screenshot couldn't be read</h1>
          <p role="alert" className="my-2 max-w-prose text-danger">
            {byHand.error?.message ?? ingestion.data.extraction.error}
          </p>
          <div className="flex flex-wrap gap-3">
            <Button
              look="main"
              aria-disabled={byHand.isPending}
              onClick={() => {
                if (!byHand.isPending) byHand.mutate();
              }}
            >
              Enter the values by hand
            </Button>
            <LinkButton to={`${builds}/import`}>
              Upload another screenshot
            </LinkButton>
            <Discard path={path} />
          </div>
        </div>
      );
    case "confirmed":
      return (
        <Notice title="This build was already added">
          {title}
          <LinkButton look="main" to={builds}>
            Go to builds
          </LinkButton>
        </Notice>
      );
    case "discarded":
      return (
        <Notice title="This screenshot was discarded">
          {title}
          <LinkButton look="main" to={`${builds}/import`}>
            Upload another screenshot
          </LinkButton>
        </Notice>
      );
  }
  return (
    <div className="py-6">
      {title}
      <h1 className="text-title">Check build</h1>
      <Review
        key={version}
        path={path}
        ingestion={ingestion.data}
        members={members.data.items}
        ratings={attributes.data.items}
        reload={async () => {
          await ingestion.refetch();
          setVersion(version + 1);
        }}
      />
    </div>
  );
}

function Review({
  path,
  ingestion,
  members,
  ratings,
  reload,
}: {
  path: string;
  ingestion: Ingestion;
  members: Member[];
  ratings: Attribute[];
  reload: () => Promise<void>;
}) {
  const squad = useOutletContext<Squad>();
  const queries = useQueryClient();
  const navigate = useNavigate();
  const draft = ingestion.draft ?? emptyDraft;
  const [start] = useState(() => ({
    ...toTexts(draft),
    player_id: draft.player_id ?? "",
  }));
  const [texts, setTexts] = useState<Record<string, string>>(start);
  const [findings, setFindings] = useState(ingestion.findings ?? []);
  const [failure, setFailure] = useState<ApiError>();
  const [accepted, setAccepted] = useState("");

  // The revision is the one this page saved, so another person's newer draft is noticed and not replaced.
  const saved = useRef({
    revision: ingestion.revision,
    texts: start as typeof texts,
  });
  const latest = useRef<Record<string, string>>(start);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const queue = useRef<Promise<unknown>>(Promise.resolve());

  /** Saves the newest values, one request at a time. */
  const save = () => {
    clearTimeout(timer.current);
    const run = queue.current.then(async () => {
      const values = latest.current;
      if (values === saved.current.texts) return;
      const next = await api<Ingestion>(`${path}/draft`, {
        method: "PUT",
        body: { revision: saved.current.revision, draft: toDraft(values) },
      });
      saved.current = { revision: next.revision, texts: values };
      setFindings(next.findings ?? []);
      setFailure(undefined);
    });
    queue.current = run.catch((error: unknown) =>
      setFailure(
        error instanceof ApiError
          ? error
          : new ApiError("unexpected", "Something unexpected went wrong."),
      ),
    );
    return run;
  };
  const change = (e: FormEvent) => {
    const { name, value } = e.target as HTMLInputElement;
    if (!name) return;
    latest.current = { ...latest.current, [name]: value };
    setTexts(latest.current);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => void save().catch(() => {}), saveDelay);
  };

  const { payload } = ingestion.extraction;
  const read = payload && readTexts(payload);
  const note = (field: string) => {
    const seen = read?.[field];
    if (!seen) return undefined;
    const check = (message: string) => (
      <strong className="text-ink">Check: {message}</strong>
    );
    const conflict = findings.find(
      (f) => f.field === field && f.code === "conflict",
    );
    if ((texts[field] ?? "").trim() !== seen.text)
      return seen.text ? `Edited. Read as ${seen.text}` : "Typed by you";
    if (conflict) return check(conflict.message);
    if (!seen.text) return check("not readable");
    return { low: check("unsure"), medium: "Fairly sure", high: undefined }[
      seen.confidence
    ];
  };

  const blocking = findings.filter((f) => f.severity === "blocking");
  const warnings = findings.filter((f) => f.severity === "warning");
  const codes = warnings.map((f) => `${f.field}:${f.code}`);
  const labels: Record<string, string> = {
    player_id: "Player",
    nickname: "Build name",
    name: "Build name",
    gamertag: "Gamertag",
    position: "Build position",
    height_in: "Height",
    weight_lb: "Weight",
    wingspan_in: "Wingspan",
    overall: "Overall",
    ...Object.fromEntries(ratings.map((a) => [`attributes.${a.key}`, a.label])),
  };
  const needed = [...blocking, ...(failure?.fields ?? [])];
  const errors = Object.fromEntries(needed.map((f) => [f.field, f.message]));
  const unaccepted = warnings.length > 0 && accepted !== codes.join();

  return (
    <div className="mt-4 grid items-start gap-6 lg:grid-cols-2">
      <div className="grid gap-3 lg:sticky lg:top-4">
        {ingestion.upload_ids.map((id, i) => {
          const image = `/api/v1/squads/${squad.id}/uploads/${id}/image`;
          return (
            <a key={id} href={image} target="_blank" rel="noreferrer">
              <img
                src={image}
                alt={`Screenshot ${i + 1}`}
                className="w-full border border-line"
              />
              <span className="text-note text-accent underline underline-offset-4">
                Open screenshot {i + 1} in full size
              </span>
            </a>
          );
        })}
        {payload?.gamertag.value && (
          <p>
            Gamertag on the screenshot:{" "}
            <strong>{payload.gamertag.value}</strong>
          </p>
        )}
        {payload?.notes?.map((text) => (
          <p key={text} className="text-quiet">
            {text}
          </p>
        ))}
      </div>
      <div onChange={change}>
        <Form
          submit="Add build"
          errors={errors}
          blocked={blocking.length > 0 || unaccepted || failure !== undefined}
          save={async () => {
            await save();
            const build = await api<Build>(`${path}/confirm`, {
              method: "POST",
              body: {
                revision: saved.current.revision,
                acknowledged_warnings: codes,
              },
            });
            await queries.invalidateQueries({ queryKey: ["builds"] });
            await navigate(`/squads/${squad.id}/builds`, {
              state: { done: `${build.nickname} was added.` },
            });
          }}
        >
          <p className="text-quiet">
            Compare every value with the screenshot. Changes are saved as you
            type, and the build is added only when you press the button.
          </p>
          <BuildFields ratings={ratings} texts={start} note={note}>
            <SelectField
              name="player_id"
              label="Player"
              defaultValue={start.player_id}
              options={members.map((m) => ({
                value: m.player_id,
                label: m.display_name,
              }))}
            />
          </BuildFields>
          {needed.length > 0 && (
            <div role="status">
              <h2 className="text-section">Needed before adding</h2>
              <ul className="text-danger">
                {needed.map((f) => (
                  <li key={f.field + f.code}>
                    {labels[f.field] ?? f.field}: {f.message}
                  </li>
                ))}
              </ul>
            </div>
          )}
          {warnings.length > 0 && (
            <div>
              <h2 className="text-section">Please check</h2>
              <ul>
                {warnings.map((f) => (
                  <li key={f.field + f.code}>
                    {labels[f.field] ?? f.field}: {f.message}
                  </li>
                ))}
              </ul>
              <label className="flex min-h-11 items-center gap-2">
                <input
                  type="checkbox"
                  checked={!unaccepted}
                  onChange={(e) =>
                    setAccepted(e.target.checked ? codes.join() : "")
                  }
                />
                I checked these, and they can stay as they are
              </label>
            </div>
          )}
          {failure && failure.fields.length === 0 && (
            <div role="alert">
              <p className="text-danger">Not saved. {failure.message}</p>
              {failure.type === "revision_conflict" ? (
                <Button onClick={() => void reload()}>
                  Load the newer draft instead of mine
                </Button>
              ) : (
                <Button onClick={() => void save().catch(() => {})}>
                  Save again
                </Button>
              )}
            </div>
          )}
        </Form>
        <div className="mt-3">
          <Discard path={path} />
        </div>
      </div>
    </div>
  );
}

/** What the reader saw, as the form would show it. */
function readTexts(p: BuildPayload) {
  const { name, position, height_in, weight_lb, wingspan_in, overall } = p;
  const attributes = Object.entries(p.attributes);
  const texts = toTexts({
    nickname: name.value,
    position: position.value,
    height_in: height_in.value,
    weight_lb: weight_lb.value,
    wingspan_in: wingspan_in.value,
    overall: overall.value,
    attributes: Object.fromEntries(attributes.map(([k, f]) => [k, f.value])),
  });
  const fields = {
    nickname: name,
    position,
    height_in,
    weight_lb,
    wingspan_in,
    overall,
    ...Object.fromEntries(attributes.map(([k, f]) => [`attributes.${k}`, f])),
  };
  return Object.fromEntries(
    Object.entries(fields).map(([field, { confidence }]) => [
      field,
      { text: texts[field] ?? "", confidence },
    ]),
  );
}

function Discard({ path }: { path: string }) {
  const squad = useOutletContext<Squad>();
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button look="danger" onClick={() => setOpen(true)}>
        Discard
      </Button>
      {open && (
        <Dialog title="Discard this screenshot?" onClose={() => setOpen(false)}>
          <p className="mt-2 text-quiet">
            No build is added, and your changes can't be opened again.
          </p>
          <Form
            submit="Discard"
            onCancel={() => setOpen(false)}
            save={async () => {
              await api(`${path}/discard`, { method: "POST" });
              await navigate(`/squads/${squad.id}/builds`, {
                state: { done: "The screenshot was discarded." },
              });
            }}
          >
            {null}
          </Form>
        </Dialog>
      )}
    </>
  );
}
