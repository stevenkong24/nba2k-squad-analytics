import { useMutation, useQuery } from "@tanstack/react-query";
import { useRef, useState, type ReactNode } from "react";
import {
  useLocation,
  useNavigate,
  useOutletContext,
  useParams,
} from "react-router";

import {
  api,
  ApiError,
  type FieldError,
  type Ingestion,
  type Squad,
} from "../../api/client";
import { Button, LinkButton } from "../../components/Button";
import { Dialog } from "../../components/Dialog";
import { Form } from "../../components/Form";
import { Failure, Loading, Notice } from "../../components/states";

type Any = Ingestion<unknown, unknown>;
type Texts = Record<string, string>;

const saveDelay = 500; // milliseconds after the last change

/** Everything around the form: waiting for the reader, its failure, and what is already decided. */
export function ReviewStates<I extends Any>({
  noun,
  empty,
  upload,
  finished,
  children,
}: {
  noun: "build" | "game";
  /** The draft to start from when nothing could be read. */
  empty: I["draft"];
  /** Where to upload something else. */
  upload: string;
  finished: (ingestion: I) => { to: string; label: string };
  children: (props: {
    ingestion: I;
    path: string;
    reload: () => Promise<void>;
  }) => ReactNode;
}) {
  const squad = useOutletContext<Squad>();
  const { ingestionId = "" } = useParams();
  const repeated = (useLocation().state as { repeated?: boolean } | null)
    ?.repeated;
  const path = `/squads/${squad.id}/ingestions/${ingestionId}`;
  const [version, setVersion] = useState(0);
  const ingestion = useQuery({
    queryKey: ["ingestion", ingestionId],
    queryFn: ({ signal }) => api<I>(path, { signal }),
    gcTime: 0, // the form copies the draft once, so it must never start from an old copy
    refetchInterval: ({ state }) =>
      state.data?.status === "extracting" ? 1000 : false,
  });
  const now = ingestion.data;
  const byHand = useMutation({
    mutationFn: () =>
      api(`${path}/draft`, {
        method: "PUT",
        body: { revision: now?.revision, draft: now?.draft ?? empty },
      }),
    onSuccess: () => ingestion.refetch(),
  });
  const again = useMutation({
    mutationFn: () => api(`${path}/extractions`, { method: "POST", body: {} }),
    onSuccess: () => ingestion.refetch(),
  });

  const body = () => {
    if (!now)
      return ingestion.error ? (
        <Failure
          error={ingestion.error}
          onRetry={() => void ingestion.refetch()}
        />
      ) : (
        <Loading what="the screenshot" />
      );
    const another = (
      <LinkButton to={upload}>Upload another screenshot</LinkButton>
    );
    switch (now.status) {
      case "extracting":
        return (
          <p role="status" className="py-10 text-quiet">
            Reading the screenshot… This usually takes a few seconds. You can
            leave and come back to this address.
          </p>
        );
      case "extraction_failed": {
        const busy = byHand.isPending || again.isPending;
        return (
          <div className="py-6">
            <h1 className="text-title">The screenshot couldn't be read</h1>
            <p role="alert" className="my-2 max-w-prose text-danger">
              {(byHand.error ?? again.error)?.message ?? now.extraction.error}
            </p>
            <div className="flex flex-wrap gap-3">
              <Button
                look="main"
                aria-disabled={busy}
                onClick={() => {
                  if (!busy) byHand.mutate();
                }}
              >
                Enter the values by hand
              </Button>
              <Button
                aria-disabled={busy}
                onClick={() => {
                  if (!busy) again.mutate();
                }}
              >
                Read it again
              </Button>
              {another}
              <Discard path={path} noun={noun} to={upload} />
            </div>
          </div>
        );
      }
      case "confirmed": {
        const { to, label } = finished(now);
        return (
          <Notice title={`This ${noun} was already added`}>
            <LinkButton look="main" to={to}>
              {label}
            </LinkButton>
          </Notice>
        );
      }
      case "discarded":
        return <Notice title="This screenshot was discarded">{another}</Notice>;
      case "needs_review":
        return (
          <div className="py-6">
            <h1 className="text-title">Check {noun}</h1>
            <div key={version}>
              {children({
                ingestion: now,
                path,
                reload: async () => {
                  await ingestion.refetch();
                  setVersion(version + 1);
                },
              })}
            </div>
          </div>
        );
    }
  };
  return (
    <>
      <title>{`Check ${noun} – NBA 2K Squad Analytics`}</title>
      {repeated && (
        <p role="status" className="pt-4 text-accent">
          You uploaded one of these images before, so this is that earlier
          upload. Nothing new was added.
        </p>
      )}
      {body()}
    </>
  );
}

/**
 * The text of every field, saved as a draft shortly after each change. The revision is the one this page saved, so
 * another person's newer draft is noticed and not replaced.
 */
export function useDraft<I extends Any>(
  path: string,
  ingestion: I,
  start: Texts,
  toDraft: (texts: Texts) => I["draft"],
) {
  const [texts, setTexts] = useState(start);
  const [now, setNow] = useState(ingestion);
  const [failure, setFailure] = useState<ApiError>();
  const saved = useRef({ revision: ingestion.revision, texts: start });
  const latest = useRef(start);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const queue = useRef<Promise<unknown>>(Promise.resolve());

  /** Saves the newest values, one request at a time. */
  const save = () => {
    clearTimeout(timer.current);
    const run = queue.current.then(async () => {
      const values = latest.current;
      if (values === saved.current.texts) return;
      const next = await api<I>(`${path}/draft`, {
        method: "PUT",
        body: { revision: saved.current.revision, draft: toDraft(values) },
      });
      saved.current = { revision: next.revision, texts: values };
      setNow(next);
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
  const change = (values: Texts) => {
    latest.current = { ...latest.current, ...values };
    setTexts(latest.current);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => void save().catch(() => {}), saveDelay);
  };
  const confirm = async <T,>(accepted: string[]) => {
    await save();
    return api<T>(`${path}/confirm`, {
      method: "POST",
      body: {
        revision: saved.current.revision,
        acknowledged_warnings: accepted,
      },
    });
  };
  return { texts, now, failure, change, save, confirm };
}

/** What stands between a draft and confirming it. */
export function useChecks({
  now,
  failure,
}: {
  now: Any;
  failure: ApiError | undefined;
}) {
  const [accepted, setAccepted] = useState("");
  const findings = now.findings ?? [];
  const warnings = findings.filter((f) => f.severity === "warning");
  const codes = warnings.map((f) => `${f.field}:${f.code}`);
  const needed: FieldError[] = [
    ...findings.filter((f) => f.severity === "blocking"),
    ...(failure?.fields ?? []),
  ];
  const unaccepted = warnings.length > 0 && accepted !== codes.join();
  return {
    warnings,
    codes,
    needed,
    errors: Object.fromEntries(needed.map((f) => [f.field, f.message])),
    unaccepted,
    accept: (yes: boolean) => setAccepted(yes ? codes.join() : ""),
    blocked: needed.length > 0 || unaccepted || failure !== undefined,
  };
}

/** Lists the findings, takes the acceptance of warnings, and says when the draft is not saved. */
export function Checks({
  checks,
  failure,
  label,
  save,
  reload,
}: {
  checks: ReturnType<typeof useChecks>;
  failure: ApiError | undefined;
  label: (field: string) => string;
  save: () => Promise<unknown>;
  reload: () => Promise<void>;
}) {
  const { needed, warnings, unaccepted, accept } = checks;
  const item = (f: FieldError) => (
    <li key={f.field + f.code}>
      <button
        type="button"
        onClick={() => document.getElementsByName(f.field)[0]?.focus()}
        className="min-h-6 cursor-pointer text-left underline decoration-control underline-offset-4 hover:decoration-ink"
      >
        {label(f.field)}: {f.message}
      </button>
    </li>
  );
  return (
    <>
      {needed.length > 0 && (
        <div role="status">
          <h2 className="text-section">Needed before adding</h2>
          <ul className="text-danger">{needed.map(item)}</ul>
        </div>
      )}
      {warnings.length > 0 && (
        <div>
          <h2 className="text-section">Please check</h2>
          <ul>{warnings.map(item)}</ul>
          <label className="flex min-h-11 items-center gap-2">
            <input
              type="checkbox"
              checked={!unaccepted}
              onChange={(e) => accept(e.target.checked)}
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
    </>
  );
}

const zooms = [100, 200, 300, 400];

/** The screenshots, which can be enlarged in place and scrolled with the keyboard. */
export function Screenshots({ ids }: { ids: string[] }) {
  const { squadId } = useParams(); // not the page's context, because Add game shows them above the page
  const [zoom, setZoom] = useState(0);
  return (
    <div className="grid min-w-0 gap-2">
      <div className="flex items-center gap-2">
        <Button disabled={zoom === 0} onClick={() => setZoom(zoom - 1)}>
          Smaller
        </Button>
        <Button
          disabled={zoom === zooms.length - 1}
          onClick={() => setZoom(zoom + 1)}
        >
          Larger
        </Button>
        <span role="status" className="text-note text-quiet tabular-nums">
          {zooms[zoom]}%
        </span>
      </div>
      {ids.map((id, i) => {
        const image = `/api/v1/squads/${squadId}/uploads/${id}/image`;
        return (
          <div key={id}>
            <div
              role="region"
              aria-label={`Screenshot ${i + 1}`}
              tabIndex={0}
              className="max-h-[70vh] overflow-auto border border-line"
            >
              <img
                src={image}
                alt={`Screenshot ${i + 1}`}
                style={{ width: `${zooms[zoom]}%` }}
                className="max-w-none"
              />
            </div>
            <a
              href={image}
              target="_blank"
              rel="noreferrer"
              className="text-note text-accent underline underline-offset-4"
            >
              Open screenshot {i + 1} in full size
            </a>
          </div>
        );
      })}
    </div>
  );
}

export function Discard({
  path,
  noun,
  to,
}: {
  path: string;
  noun: string;
  to: string;
}) {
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
            No {noun} is added, and your changes can't be opened again.
          </p>
          <Form
            submit="Discard"
            onCancel={() => setOpen(false)}
            save={async () => {
              await api(`${path}/discard`, { method: "POST" });
              await navigate(to, {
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
