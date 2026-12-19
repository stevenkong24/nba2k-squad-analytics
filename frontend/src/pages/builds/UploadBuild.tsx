import { useMutation } from "@tanstack/react-query";
import { useId } from "react";
import { useNavigate, useOutletContext } from "react-router";

import { api, ApiError, type Ingestion, type Squad } from "../../api/client";
import { Button, LinkButton } from "../../components/Button";
import { edition } from "./queries";

export function UploadBuild() {
  const squad = useOutletContext<Squad>();
  const navigate = useNavigate();
  const id = useId();
  const upload = useMutation({
    mutationFn: (form: FormData) =>
      api<Ingestion>(`/squads/${squad.id}/ingestions`, {
        method: "POST",
        body: form,
      }),
    onSuccess: (ingestion) =>
      navigate(`/squads/${squad.id}/builds/import/${ingestion.id}`),
  });
  return (
    <div className="max-w-prose py-6">
      <title>Add build from screenshot – NBA 2K Squad Analytics</title>
      <h1 className="text-title">Add build from screenshot</h1>
      <p className="mt-2 text-quiet">
        Use the Attribute Upgrades screen at 1920 × 1080. The screenshot is read
        on this computer, and you check every value before the build is added.
      </p>
      <form
        className="mt-4 grid gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (upload.isPending) return;
          const form = new FormData(e.currentTarget);
          form.set("kind", "build");
          form.set("edition", edition);
          upload.mutate(form);
        }}
      >
        <div>
          <label htmlFor={id} className="font-semibold">
            Screenshots of one build
          </label>
          <p id={`${id}-hint`} className="text-note text-quiet">
            One to four PNG, JPEG or WebP images, at most 10 MB each.
          </p>
          <input
            id={id}
            name="images"
            type="file"
            multiple
            required
            accept="image/png,image/jpeg,image/webp"
            aria-describedby={`${id}-hint`}
            className="mt-1 w-full rounded-control border border-control bg-ground p-2 file:mr-3 file:min-h-11 file:cursor-pointer file:rounded-control file:bg-raised file:px-4"
          />
        </div>
        {upload.error && (
          <p role="alert" className="text-danger">
            {upload.error instanceof ApiError
              ? (upload.error.fields[0]?.message ?? upload.error.message)
              : "Something unexpected went wrong."}
          </p>
        )}
        <div className="flex gap-3">
          <Button type="submit" look="main" aria-disabled={upload.isPending}>
            {upload.isPending ? "Uploading…" : "Upload"}
          </Button>
          <LinkButton to={`/squads/${squad.id}/builds`}>Cancel</LinkButton>
        </div>
      </form>
    </div>
  );
}
