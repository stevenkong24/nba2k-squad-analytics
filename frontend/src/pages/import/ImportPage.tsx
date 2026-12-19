import { useQuery } from "@tanstack/react-query";
import { useLocation, useOutletContext } from "react-router";

import {
  api,
  type IngestionSummary,
  type List,
  type Squad,
} from "../../api/client";
import { LinkButton } from "../../components/Button";
import { Failure, Loading, Success } from "../../components/states";
import { Table } from "../../components/Table";
import { pageSize, useUrlState } from "../../urlState";
import { ImageForm } from "./ImageForm";

const states: Partial<Record<IngestionSummary["status"], string>> = {
  extracting: "Being read",
  extraction_failed: "Could not be read",
  needs_review: "Ready to check",
};

export function ImportPage() {
  const squad = useOutletContext<Squad>();
  const [params] = useUrlState();
  const state = useLocation().state as { done?: string } | null;
  const offset = params.get("offset") ?? "0";
  const waiting = useQuery({
    queryKey: ["ingestions", squad.id, offset],
    queryFn: ({ signal }) =>
      api<List<IngestionSummary>>(
        `/squads/${squad.id}/ingestions?status=open&limit=${pageSize}&offset=${offset}`,
        { signal },
      ),
    refetchOnMount: "always",
    refetchInterval: ({ state }) =>
      state.data?.items.some((i) => i.status === "extracting") ? 2000 : false,
  });
  return (
    <div className="py-6">
      <title>Import – NBA 2K Squad Analytics</title>
      <h1 className="text-title">Import a game</h1>
      <Success>{state?.done}</Success>
      <p className="max-w-prose text-quiet">
        Use the box score at 1920 × 1080. Several screenshots of the same game
        fill each other's gaps. They are read on this computer, and you check
        every value before the game counts.
      </p>
      <ImageForm kind="game" label="Screenshots of one game" />
      <h2 className="mt-8 text-section">Waiting for you</h2>
      {waiting.data ? (
        waiting.data.total > 0 ? (
          <Table
            label="Waiting screenshots"
            rows={waiting.data.items}
            rowKey={(i) => i.id}
            total={waiting.data.total}
            columns={[
              {
                key: "created_at",
                label: "Uploaded",
                cell: (i) => new Date(i.created_at).toLocaleString(),
              },
              {
                key: "kind",
                label: "What",
                cell: (i) => (i.kind === "game" ? "Game" : "Build"),
              },
              {
                key: "images",
                label: "Images",
                numeric: true,
                cell: (i) => i.upload_ids.length,
              },
              {
                key: "status",
                label: "Status",
                cell: (i) => states[i.status],
              },
              {
                key: "open",
                label: "Action",
                numeric: true,
                cell: (i) => (
                  <LinkButton
                    to={`/squads/${squad.id}/${i.kind === "game" ? "import" : "builds/import"}/${i.id}`}
                    aria-label={`Open: ${i.kind} from ${new Date(i.created_at).toLocaleString()}`}
                  >
                    Open
                  </LinkButton>
                ),
              },
            ]}
          />
        ) : (
          <p className="py-4 text-quiet">
            Nothing is waiting. Uploaded screenshots stay here until you add or
            discard them.
          </p>
        )
      ) : waiting.error ? (
        <Failure error={waiting.error} onRetry={() => void waiting.refetch()} />
      ) : (
        <Loading what="waiting screenshots" />
      )}
    </div>
  );
}
