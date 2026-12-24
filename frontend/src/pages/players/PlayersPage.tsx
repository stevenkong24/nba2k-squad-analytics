import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { Link, useOutletContext } from "react-router";

import {
  api,
  ApiError,
  type List,
  type Member,
  type Player,
  type Squad,
} from "../../api/client";
import { Button } from "../../components/Button";
import { Filters } from "../../components/Filters";
import { Failure, Loading, Success } from "../../components/states";
import { Table, type Column } from "../../components/Table";
import { Tabs } from "../../components/Tabs";
import { readOnly } from "../../published/mode";
import { useUrlState } from "../../urlState";
import { Ranking } from "./parts";
import { Steadiness } from "./Steadiness";
import { Trends } from "./Trends";
import { AddPlayer, currentTag, EditPlayer, join } from "./PlayerDialogs";

const squadSize = 4; // the fifth slot is the AI player

export function PlayersPage() {
  const squad = useOutletContext<Squad>();
  const queries = useQueryClient();
  const [params, set] = useUrlState();
  const [open, setOpen] = useState<string>();
  const [done, setDone] = useState("");

  // shortcut: one page of 100 for each list, add paging when an installation tracks more players.
  const members = useQuery({
    queryKey: ["members", squad.id],
    queryFn: ({ signal }) =>
      api<List<Member>>(`/squads/${squad.id}/members?limit=100`, { signal }),
  });
  const players = useQuery({
    queryKey: ["players"],
    queryFn: ({ signal }) =>
      api<List<Player>>("/players?include_archived=true&limit=100", { signal }),
  });

  const saved = (message: string) => {
    setDone(message);
    return Promise.all([
      queries.invalidateQueries({ queryKey: ["members"] }),
      queries.invalidateQueries({ queryKey: ["players"] }),
    ]);
  };
  const action = useMutation({
    mutationFn: async (a: { run: () => Promise<unknown>; done: string }) => {
      await a.run();
      await saved(a.done);
    },
    onMutate: () => setDone(""),
    // The row moves to another table and takes the pressed button with it.
    onSuccess: () => document.getElementById("content")?.focus(),
  });

  const title = <title>Players – NBA 2K Squad Analytics</title>;
  const failed = members.error ?? players.error;
  if (failed)
    return (
      <>
        {title}
        <Failure
          error={failed}
          onRetry={() =>
            void Promise.all([members.refetch(), players.refetch()])
          }
        />
      </>
    );
  if (!members.data || !players.data)
    return (
      <>
        {title}
        <Loading what="players" />
      </>
    );

  const inSquad = new Set(members.data.items.map((m) => m.player_id));
  const roster = players.data.items.filter((p) => inSquad.has(p.id));
  const others = players.data.items.filter((p) => !inSquad.has(p.id));
  const showArchived = params.get("archived") === "true";
  const editing = players.data.items.find((p) => p.id === open);
  const missing = squadSize - roster.length;

  const act = (
    label: string,
    p: Player,
    done: string,
    run: () => Promise<unknown>,
  ) => (
    <Button
      aria-label={`${label}: ${p.display_name}`}
      aria-disabled={action.isPending}
      onClick={() => {
        if (!action.isPending) action.mutate({ run, done });
      }}
    >
      {label}
    </Button>
  );
  const archive = (p: Player, archived: boolean) => () =>
    api(`/players/${p.id}`, { method: "PATCH", body: { archived } });

  const columns = (actions: (p: Player) => ReactNode): Column<Player>[] =>
    (
      [
        {
          key: "display_name",
          label: "Name",
          cell: (p) => (
            <>
              <Link
                to={`/squads/${squad.id}/players/${p.id}`}
                className="inline-flex min-h-11 items-center text-section font-bold underline decoration-control underline-offset-4 [font-stretch:78%] hover:decoration-accent"
              >
                {p.display_name}
              </Link>
              {p.archived_at && (
                <span className="ml-2 text-note font-normal text-quiet">
                  Archived
                </span>
              )}
            </>
          ),
        },
        { key: "gamertag", label: "Gamertag", cell: currentTag },
        {
          key: "former",
          label: "Former gamertags",
          cell: (p) =>
            p.gamertags
              .filter((g) => !g.is_current)
              .map((g) => g.gamertag)
              .join(", ") || <span className="text-quiet">None</span>,
        },
        {
          key: "bio",
          label: "Notes",
          cell: (p) => p.bio ?? <span className="text-quiet">None</span>,
        },
        {
          key: "actions",
          label: "Actions",
          numeric: true,
          cell: (p) => (
            <div className="flex justify-end gap-2">{actions(p)}</div>
          ),
        },
      ] satisfies Column<Player>[]
    ).filter((c) => !readOnly || c.key !== "actions");
  const edit = (p: Player) => (
    <Button
      aria-label={`Edit: ${p.display_name}`}
      onClick={() => {
        setDone("");
        setOpen(p.id);
      }}
    >
      Edit
    </Button>
  );

  return (
    <div className="py-6">
      {title}
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-title">Players</h1>
          <p className="text-quiet">
            {!readOnly && missing > 0
              ? `A Rec squad has ${squadSize} players. Add ${missing} more.`
              : "Games are matched to these players by gamertag."}
          </p>
        </div>
        {!readOnly && (
          <Button
            look="main"
            onClick={() => {
              setDone("");
              setOpen("add");
            }}
          >
            Add player
          </Button>
        )}
      </div>

      <Success>{done}</Success>
      {action.error && (
        <p role="alert" className="text-danger">
          {action.error instanceof ApiError
            ? action.error.message
            : "Something unexpected went wrong."}
        </p>
      )}

      <div className="mt-6">
        <Tabs
          label="Players"
          keep={["metric", "bucket", "archived"]}
          tabs={[
            {
              view: "performance",
              label: "Performance",
              content: <Ranking kind="players" />,
            },
            {
              view: "trends",
              label: "Trends",
              content: <Trends players={roster} />,
            },
            {
              view: "consistency",
              label: "Consistency",
              content: <Steadiness />,
            },
            {
              view: "roster",
              label: "Roster",
              content: (
                <>
                  <div>
                    {roster.length > 0 ? (
                      <Table
                        label="Squad players"
                        rows={roster}
                        rowKey={(p) => p.id}
                        columns={columns((p) => (
                          <>
                            {edit(p)}
                            {act(
                              "Remove from squad",
                              p,
                              `${p.display_name} left the squad. Their games are kept.`,
                              () =>
                                api(`/squads/${squad.id}/members/${p.id}`, {
                                  method: "DELETE",
                                }),
                            )}
                          </>
                        ))}
                      />
                    ) : (
                      <p className="border-t border-line py-6 text-quiet">
                        Nobody is in this squad yet.
                      </p>
                    )}
                  </div>
                  {others.length > 0 && (
                    <section>
                      <div className="mb-2 flex flex-wrap items-end justify-between gap-4">
                        <h2 className="text-section">Not in this squad</h2>
                        <Filters
                          filters={[
                            {
                              name: "archived",
                              label: "Show",
                              any: "Without archived players",
                              options: [
                                {
                                  value: "true",
                                  label: "With archived players",
                                },
                              ],
                            },
                          ]}
                        />
                      </div>
                      {others.some((p) => showArchived || !p.archived_at) ? (
                        <Table
                          label="Players not in this squad"
                          rows={others.filter(
                            (p) => showArchived || !p.archived_at,
                          )}
                          rowKey={(p) => p.id}
                          columns={columns((p) =>
                            p.archived_at ? (
                              act(
                                "Restore",
                                p,
                                `${p.display_name} was restored.`,
                                archive(p, false),
                              )
                            ) : (
                              <>
                                {edit(p)}
                                {act(
                                  "Add to squad",
                                  p,
                                  `${p.display_name} joined the squad.`,
                                  () => join(squad.id, p.id),
                                )}
                                {act(
                                  "Archive",
                                  p,
                                  `${p.display_name} was archived.`,
                                  archive(p, true),
                                )}
                              </>
                            ),
                          )}
                        />
                      ) : (
                        <p className="text-quiet">Only archived players.</p>
                      )}
                    </section>
                  )}
                </>
              ),
            },
          ]}
        />
      </div>

      {open === "add" && (
        <AddPlayer
          squadId={squad.id}
          onClose={() => setOpen(undefined)}
          onSaved={(message) => {
            // Shows the new player, also when another tab was open.
            if (params.get("view") !== "roster") set({ view: "roster" });
            return saved(message);
          }}
        />
      )}
      {editing && (
        <EditPlayer
          player={editing}
          onClose={() => setOpen(undefined)}
          onSaved={saved}
        />
      )}
    </div>
  );
}
