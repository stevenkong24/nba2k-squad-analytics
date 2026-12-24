import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { Link, useLocation, useOutletContext } from "react-router";

import type { Names } from "../../api/analytics";
import { api, ApiError, type Squad } from "../../api/client";
import { Button, LinkButton } from "../../components/Button";
import { Filters } from "../../components/Filters";
import { Failure, Loading, Success } from "../../components/states";
import { Table, type Column } from "../../components/Table";
import { Tabs } from "../../components/Tabs";
import { readOnly } from "../../published/mode";
import { useUrlState } from "../../urlState";
import { positions } from "../import/gameDraft";
import { Ranking } from "../players/parts";
import { ByPlayer } from "./ByPlayer";
import { feet } from "./convert";
import { Ratings } from "./Ratings";
import { Shooting } from "./Shooting";
import { useBuilds, type SquadBuild as Row } from "./queries";

export function BuildsPage() {
  const squad = useOutletContext<Squad>();
  const queries = useQueryClient();
  const [params] = useUrlState();
  // The form leaves its success message here.
  const state = useLocation().state as { done?: string } | null;
  const [done, setDone] = useState(state?.done ?? "");

  const builds = useBuilds(squad.id);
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
  const kept = (b: { player_id: string; position: string }) =>
    (!params.has("player_id") || b.player_id === params.get("player_id")) &&
    (!params.has("position") || b.position === params.get("position"));
  const rows = builds.data.filter(
    (b) => (showArchived || !b.archived_at) && kept(b),
  );
  const keep = (id: string, names: Names) => {
    const build = names.builds[id];
    return (
      build !== undefined && (showArchived || !build.archived) && kept(build)
    );
  };
  const columns: Column<Row>[] = [
    {
      key: "nickname",
      label: "Build",
      cell: (b) => (
        <>
          <Link
            to={`/squads/${squad.id}/builds/${b.id}`}
            className="inline-flex min-h-11 items-center text-section font-bold underline decoration-control underline-offset-4 [font-stretch:78%] hover:decoration-accent"
          >
            {b.nickname}
          </Link>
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

  const nothing = (
    <p className="border-t border-line py-6 text-quiet">
      {params.has("player_id") || params.has("position")
        ? "No builds match these filters."
        : "Only archived builds."}
    </p>
  );
  const list =
    rows.length > 0 ? (
      <Table
        label="Squad builds"
        columns={columns.filter((c) => !readOnly || c.key !== "actions")}
        rows={rows}
        rowKey={(b) => b.id}
      />
    ) : (
      nothing
    );
  const filtered = (content: ReactNode) => (
    <>
      <Filters
        filters={[
          {
            name: "player_id",
            label: "Player",
            any: "All players",
            options: [
              ...new Map(builds.data.map((b) => [b.player_id, b.player])),
            ].map(([value, label]) => ({ value, label })),
          },
          {
            name: "position",
            label: "Build position",
            any: "All positions",
            options: positions.map((p) => ({ value: p, label: p })),
          },
          ...(builds.data.some((b) => b.archived_at)
            ? [
                {
                  name: "archived",
                  label: "Show",
                  any: "Without archived builds",
                  options: [{ value: "true", label: "With archived builds" }],
                },
              ]
            : []),
        ]}
      />
      {content}
    </>
  );

  return (
    <div className="py-6">
      {title}
      <div className="flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-title">Builds</h1>
        {!readOnly && (
          <div className="flex flex-wrap items-end gap-3">
            <LinkButton to={`/squads/${squad.id}/builds/import`}>
              Add from screenshot
            </LinkButton>
            <LinkButton look="main" to={`/squads/${squad.id}/builds/new`}>
              Add build
            </LinkButton>
          </div>
        )}
      </div>
      <Success>{done}</Success>
      {archive.error && (
        <p role="alert" className="text-danger">
          {archive.error instanceof ApiError
            ? archive.error.message
            : "Something unexpected went wrong."}
        </p>
      )}
      {builds.data.length === 0 ? (
        <p className="border-t border-line py-6 text-quiet">
          No builds yet. Add one for each character your squad plays.
        </p>
      ) : (
        <div>
          <Tabs
            label="Builds"
            keep={["player_id", "position", "archived", "metric"]}
            tabs={[
              {
                view: "players",
                label: "By player",
                content: filtered(
                  rows.length > 0 ? <ByPlayer builds={rows} /> : nothing,
                ),
              },
              {
                view: "rating",
                label: "Rating",
                content: filtered(<Ratings keep={keep} />),
              },
              {
                view: "performance",
                label: "Performance",
                content: filtered(<Ranking kind="builds" keep={keep} />),
              },
              {
                view: "shooting",
                label: "Shooting",
                content: filtered(<Shooting keep={keep} />),
              },
              { view: "list", label: "All builds", content: filtered(list) },
            ]}
          />
        </div>
      )}
    </div>
  );
}
