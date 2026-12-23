import { useMutation } from "@tanstack/react-query";
import { useEffect, useId, useState } from "react";
import { useNavigate, useOutletContext } from "react-router";

import { api, ApiError, type Ingestion, type Squad } from "../../api/client";
import { Button, LinkButton } from "../../components/Button";
import { edition } from "../builds/queries";

export const most = 4;
export const types = ["image/png", "image/jpeg", "image/webp"];

type Picked = { id: number; file: File };
let lastId = 0;

export function sendImages(
  squad: string,
  kind: "build" | "game",
  files: File[],
) {
  const form = new FormData();
  form.set("kind", kind);
  form.set("edition", edition);
  for (const file of files) form.append("images", file);
  return api<Ingestion>(`/squads/${squad}/ingestions`, {
    method: "POST",
    body: form,
  });
}

/** What to say when an upload was refused. */
export const refusal = (error: Error) =>
  error instanceof ApiError
    ? (error.fields[0]?.message ?? error.message)
    : "Something unexpected went wrong.";

/** Sends the screenshots of one build or game, then opens its review. */
export function ImageForm({
  kind,
  label,
  cancel,
}: {
  kind: "build" | "game";
  label: string;
  cancel?: string;
}) {
  const squad = useOutletContext<Squad>();
  const navigate = useNavigate();
  const id = useId();
  const [picked, setPicked] = useState<Picked[]>([]);
  const [refused, setRefused] = useState<string[]>([]);
  const upload = useMutation({
    mutationFn: () =>
      sendImages(
        squad.id,
        kind,
        picked.map((p) => p.file),
      ),
    onSuccess: (ingestion) =>
      navigate(
        `/squads/${squad.id}/${kind === "build" ? "builds/import" : "import"}/${ingestion.id}`,
        { state: { repeated: ingestion.repeated } },
      ),
  });
  const { reset } = upload;

  const [add] = useState(() => (files: File[]) => {
    if (files.length === 0) return;
    reset();
    const images = files.filter((f) => types.includes(f.type));
    const wrong = files
      .filter((f) => !types.includes(f.type))
      .map((f) => `${f.name}: not a PNG, JPEG or WebP image`);
    const next = images.map((file) => ({ id: ++lastId, file }));
    setRefused(wrong);
    setPicked((old) => [...old, ...next]);
  });
  useEffect(() => {
    const paste = (e: ClipboardEvent) =>
      add([...(e.clipboardData?.files ?? [])]);
    document.addEventListener("paste", paste);
    return () => document.removeEventListener("paste", paste);
  }, [add]);

  const change = (next: Picked[]) => {
    reset();
    setPicked(next);
  };
  const move = (from: number, to: number) => {
    const next = [...picked];
    next.splice(to, 0, ...next.splice(from, 1));
    change(next);
  };
  const problems = [...refused];
  if (picked.length > most)
    problems.push(`At most ${most} images. Remove ${picked.length - most}.`);
  if (upload.error) problems.push(refusal(upload.error));

  return (
    <form
      className="mt-4 grid max-w-prose gap-4"
      onDragOver={(e) => e.preventDefault()}
      onDrop={(e) => {
        e.preventDefault();
        add([...e.dataTransfer.files]);
      }}
      onSubmit={(e) => {
        e.preventDefault();
        if (!upload.isPending && picked.length > 0 && picked.length <= most)
          upload.mutate();
      }}
    >
      <div className="rounded-control border border-dashed border-control p-4">
        <label htmlFor={id} className="font-semibold">
          {label}
        </label>
        <p id={`${id}-hint`} className="text-note text-quiet">
          Choose, drop or paste one to {most} PNG, JPEG or WebP images, at most
          10 MB each.
        </p>
        <input
          id={id}
          type="file"
          multiple
          accept={types.join()}
          aria-describedby={`${id}-hint`}
          onChange={(e) => {
            add([...(e.target.files ?? [])]);
            e.target.value = ""; // so the same file can be chosen again
          }}
          className="mt-2 w-full text-quiet file:mr-3 file:min-h-11 file:cursor-pointer file:rounded-control file:bg-raised file:px-4 file:text-ink"
        />
      </div>
      {picked.length > 0 && (
        <ol aria-label="Chosen images">
          {picked.map(({ id: key, file }, i) => (
            <li
              key={key}
              className="flex flex-wrap items-center gap-2 border-t border-line py-2"
            >
              <span className="min-w-0 flex-1 break-all">
                {i + 1}. {file.name}
              </span>
              {picked.length > 1 && (
                <>
                  <Button
                    disabled={i === 0}
                    aria-label={`Move up: ${file.name}`}
                    onClick={() => move(i, i - 1)}
                  >
                    Up
                  </Button>
                  <Button
                    disabled={i === picked.length - 1}
                    aria-label={`Move down: ${file.name}`}
                    onClick={() => move(i, i + 1)}
                  >
                    Down
                  </Button>
                </>
              )}
              <Button
                aria-label={`Remove: ${file.name}`}
                onClick={() => change(picked.filter((p) => p.id !== key))}
              >
                Remove
              </Button>
            </li>
          ))}
        </ol>
      )}
      {problems.length > 0 && (
        <ul role="alert" className="text-danger">
          {problems.map((text) => (
            <li key={text}>{text}</li>
          ))}
        </ul>
      )}
      <div className="flex gap-3">
        <Button
          type="submit"
          look={picked.length > 0 ? "main" : "plain"}
          disabled={picked.length === 0 || picked.length > most}
          aria-disabled={upload.isPending}
        >
          {upload.isPending ? "Uploading…" : "Upload"}
        </Button>
        {cancel && <LinkButton to={cancel}>Cancel</LinkButton>}
      </div>
    </form>
  );
}
