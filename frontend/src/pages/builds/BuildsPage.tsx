import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useLocation, useOutletContext } from "react-router";

import {
  api,
  ApiError,
  type Build,
  type List,
  type Member,
  type Squad,
} from "../../api/client";
import { Button, LinkButton } from "../../components/Button";
import { Filters } from "../../components/Filters";
import { Failure, Loading, Success } from "../../components/states";
import { Table, type Column } from "../../components/Table";
import { useUrlState } from "../../urlState";
import { feet } from "./convert";

type Row = Build & { player: string };

export function BuildsPage() {
  const squad = useOutletContext<Squad>();
  const queries = useQueryClient();
  const [params] = useUrlState();
  // The form leaves its success message here.
  const state = useLocation().state as { done?: string } | null;
  const [done, setDone] = useState(state?.done ?? "");

  // shortcut: at most 100 builds for each player, add paging when somebody has more.
  const builds = useQuery({
    queryKey: ["builds", squad.id],
    queryFn: async ({ signal }) => {
      const members = await api<List<Member>>(
        `/squads/${squad.id}/members?limit=100`,
        { signal },
      );
      const rows = await Promise.all(
        members.items.map(async (m) => {
          const { items } = await api<List<Build>>(
            `/players/${m.player_id}/builds?include_archived=true&limit=100`,
            { signal },
          );
          return items.map((b): Row => ({ ...b, player: m.display_name }));
        }),
      );
      return rows.flat();
    },
  });
  const archive = useMutation({
    mutationFn: async ({
      build,
      archived,
    }: {
      build: Row;
      archived: boolean;
    }) => {
      await api(`/builds/${build.id}`, { method: "PATCH", body: { archived } });
      setDone(`${build.nickname} was ${archived ? "archived" : "restored"}.`);
      await queries.invalidateQueries({ queryKey: ["builds"] });
    },
    onMutate: () => setDone(""),
    // The pressed button can disappear with its row.
    onSuccess: () => document.getElementById("content")?.focus(),
  });

  const title = <title>Builds – NBA 2K Squad Analytics</title>;
  if (!builds.data)
    return (
      <>
        {title}
        {builds.error ? (
          <Failure error={builds.error} onRetry={() => void builds.refetch()} />
        ) : (
          <Loading what="builds" />
        )}
      </>
    );

  const showArchived = params.get("archived") === "true";
  const rows = builds.data.filter((b) => showArchived || !b.archived_at);
  const columns: Column<Row>[] = [
    {
      key: "nickname",
      label: "Build",
      cell: (b) => (
        <>
          <span className="text-section font-bold [font-stretch:78%]">
            {b.nickname}
          </span>
          {b.archived_at && (
            <span className="ml-2 text-note font-normal text-quiet">
              Archived
            </span>
          )}
        </>
      ),
    },
    { key: "player", label: "Player", cell: (b) => b.player },
    { key: "position", label: "Build position", cell: (b) => b.position },
    {
      key: "overall",
      label: "Overall",
      cell: (b) => b.overall,
      numeric: true,
    },
    {
      key: "height",
      label: "Height",
      cell: (b) => b.height_in && feet(b.height_in),
      numeric: true,
    },
    {
      key: "weight",
      label: "Weight",
      cell: (b) => b.weight_lb && `${b.weight_lb} lb`,
      numeric: true,
    },
    {
      key: "wingspan",
      label: "Wingspan",
      cell: (b) => b.wingspan_in && feet(b.wingspan_in),
      numeric: true,
    },
    {
      key: "actions",
      label: "Actions",
      numeric: true,
      cell: (b) => {
        const label = b.archived_at ? "Restore" : "Archive";
        return (
          <div className="flex justify-end gap-2">
            {!b.archived_at && (
              <LinkButton
                to={`/squads/${squad.id}/builds/${b.id}/edit`}
                aria-label={`Edit: ${b.nickname}, ${b.player}`}
              >
                Edit
              </LinkButton>
            )}
            <Button
              aria-label={`${label}: ${b.nickname}, ${b.player}`}
              aria-disabled={archive.isPending}
              onClick={() => {
                if (!archive.isPending)
                  archive.mutate({ build: b, archived: !b.archived_at });
              }}
            >
              {label}
            </Button>
          </div>
        );
      },
    },
  ];

  return (
    <div className="py-6">
      {title}
      <div className="flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-title">Builds</h1>
        <div className="flex flex-wrap items-end gap-3">
          {builds.data.some((b) => b.archived_at) && (
            <Filters
              filters={[
                {
                  name: "archived",
                  label: "Show",
                  any: "Without archived builds",
                  options: [{ value: "true", label: "With archived builds" }],
                },
              ]}
            />
          )}
          <LinkButton to={`/squads/${squad.id}/builds/import`}>
            Add from screenshot
          </LinkButton>
          <LinkButton look="main" to={`/squads/${squad.id}/builds/new`}>
            Add build
          </LinkButton>
        </div>
      </div>
      <Success>{done}</Success>
      {archive.error && (
        <p role="alert" className="text-danger">
          {archive.error instanceof ApiError
            ? archive.error.message
            : "Something unexpected went wrong."}
        </p>
      )}
      {rows.length > 0 ? (
        <Table
          label="Squad builds"
          columns={columns}
          rows={rows}
          rowKey={(b) => b.id}
        />
      ) : (
        <p className="border-t border-line py-6 text-quiet">
          {builds.data.length > 0
            ? "Only archived builds."
            : "No builds yet. Add one for each character your squad plays."}
        </p>
      )}
    </div>
  );
}
