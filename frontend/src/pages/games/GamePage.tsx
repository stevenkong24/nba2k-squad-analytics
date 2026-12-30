import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useId, useState } from "react";
import { useLocation, useOutletContext } from "react-router";

import { playerName, useReport, type Story as Told } from "../../api/analytics";
import {
  api,
  type Game,
  type GameEvent,
  type GamePlayer,
  type List,
  type Side,
  type Squad,
  type Stats,
} from "../../api/client";
import { Button, LinkButton } from "../../components/Button";
import { Dialog } from "../../components/Dialog";
import { Form, TextField } from "../../components/Form";
import { LeftEarlyMark } from "../../components/LeftEarly";
import { show } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Failure, Loading, Success } from "../../components/states";
import { Table } from "../../components/Table";
import { readOnly } from "../../published/mode";
import { counts, sides } from "../import/gameDraft";
import { Screenshots } from "../import/review";
import { Matchups } from "./Matchups";
import { changedField, Result, shown, status, useGame, who } from "./parts";

export function GamePage() {
  const { path, game } = useGame();
  return (
    <>
      <title>Game – NBA 2K Squad Analytics</title>
      {game.data ? (
        <Details game={game.data} path={path} />
      ) : game.error ? (
        <Failure error={game.error} onRetry={() => void game.refetch()} />
      ) : (
        <Loading what="the game" />
      )}
    </>
  );
}

function Details({ game, path }: { game: Game; path: string }) {
  const squad = useOutletContext<Squad>();
  const state = useLocation().state as { done?: string } | null;
  const [done, setDone] = useState(state?.done ?? "");
  const [asking, setAsking] = useState(false);
  const voided = game.voided_at !== null;
  return (
    <div className="grid grid-cols-1 gap-6 py-6">
      {/* The line for a message is always there to be announced, but takes no room while empty. */}
      <div className="[&>[role=status]:empty]:my-0 [&>[role=status]:empty]:min-h-0">
        <div className="flex flex-wrap items-end justify-between gap-x-10 gap-y-5 border-b border-line pt-2 pb-6">
          <div className="min-w-0">
            <h1>
              <span className="figure block text-[length:calc(var(--text-display)*0.8)] leading-none">
                <Result game={game} />
              </span>{" "}
              {game.opponent_name && (
                <span className="mt-1 block text-section wrap-anywhere">
                  against {game.opponent_name}
                </span>
              )}
            </h1>
            <p className="mt-2 text-quiet">
              {game.played_at &&
                `Played ${new Date(game.played_at).toLocaleString()}. `}
              Added {new Date(game.created_at).toLocaleString()}. {status(game)}
              .
            </p>
          </div>
          {!readOnly && (
            <div className="flex flex-wrap gap-3">
              {!voided && (
                <LinkButton to={`/squads/${squad.id}/games/${game.id}/correct`}>
                  Correct
                </LinkButton>
              )}
              <Button
                look={voided ? "plain" : "danger"}
                onClick={() => setAsking(true)}
              >
                {voided ? "Restore" : "Void"}
              </Button>
            </div>
          )}
        </div>
        <Success>{done}</Success>
      </div>
      {asking && (
        <VoidDialog
          path={path}
          voided={voided}
          onClose={() => setAsking(false)}
          onDone={(message) => {
            setAsking(false);
            setDone(message);
          }}
        />
      )}
      <div className="grid grid-cols-1 gap-x-12 gap-y-6 xl:grid-flow-col xl:auto-cols-fr">
        {!voided && <Story id={game.id} />}
        <Quarters game={game} />
      </div>
      {sides.map(({ side }) => (
        <BoxScore key={side} game={game} side={side} />
      ))}
      <Matchups game={game} path={path} />
      <History game={game} path={path} />
      {!readOnly && (
        <section>
          <h2 className="mb-2 text-section">Original screenshots</h2>
          <Screenshots ids={game.upload_ids} />
        </section>
      )}
    </div>
  );
}

function VoidDialog({
  path,
  voided,
  onClose,
  onDone,
}: {
  path: string;
  voided: boolean;
  onClose: () => void;
  onDone: (message: string) => void;
}) {
  const queries = useQueryClient();
  return (
    <Dialog
      title={voided ? "Count this game again?" : "Void this game?"}
      onClose={onClose}
    >
      <p className="mt-2 text-quiet">
        {voided
          ? "It counts in every statistic again."
          : "It stays here with its screenshots, but no statistic counts it. You can restore it later."}
      </p>
      <Form
        submit={voided ? "Restore" : "Void"}
        onCancel={onClose}
        save={async ({ reason }) => {
          await api(`${path}/${voided ? "restore" : "void"}`, {
            method: "POST",
            body: { reason },
          });
          await queries.invalidateQueries(); // every statistic may have changed
          onDone(voided ? "The game counts again." : "The game was voided.");
        }}
      >
        <TextField name="reason" label="Reason" maxLength={500} />
      </Form>
    </Dialog>
  );
}

function Story({ id }: { id: string }) {
  const query = useReport<Told>(`games/${id}/story`);
  return (
    <Section title="How it went" query={query}>
      {({ data, names }) =>
        data.sentences.length + data.best.length === 0 ? (
          <p className="text-quiet">Not enough was recorded to tell.</p>
        ) : (
          <p className="max-w-prose">
            {data.sentences.join(" ")}{" "}
            {data.best.length > 0 && (
              <>
                Best line:{" "}
                {data.best
                  .map(
                    ({ player_id, line, game_score }) =>
                      `${playerName(names, player_id)} with ${line.pts} points, ${line.reb} rebounds and ${line.ast} assists (Game Score ${show(game_score, "number")})`,
                  )
                  .join(", tied with ")}
                .
              </>
            )}
          </p>
        )
      }
    </Section>
  );
}

function Quarters({ game }: { game: Game }) {
  const length = Math.max(
    game.quarters.ours?.length ?? 0,
    game.quarters.opponent?.length ?? 0,
  );
  if (length === 0)
    return <p className="text-quiet">The quarters were not recorded.</p>;
  return (
    <section className="min-w-0">
      <h2 className="mb-3 text-section">By quarter</h2>
      <div className="max-w-xl">
        <Table
          label="Points by quarter"
          rows={sides}
          rowKey={(s) => s.side}
          columns={[
            { key: "team", label: "Team", cell: (s) => s.label },
            ...Array.from({ length }, (_, i) => ({
              key: String(i),
              label: i < 4 ? `Q${i + 1}` : `OT${i - 3}`,
              numeric: true,
              cell: (s: { side: Side }) => game.quarters[s.side]?.[i],
            })),
          ]}
        />
      </div>
    </section>
  );
}

type Line = { id: string; stats: Stats; player?: GamePlayer };

function BoxScore({ game, side }: { game: Game; side: Side }) {
  const label = side === "ours" ? "Your box score" : "Opponent's box score";
  const total = game.team_stats[side];
  const rows: Line[] = game.participants
    .filter((p) => p.side === side)
    .map((player) => ({ id: player.id, stats: player.stats, player }));
  if (Object.values(total).some((v) => v !== null))
    rows.push({ id: "total", stats: total });
  return (
    <section className="min-w-0">
      <h2 className="mb-3 text-section">{label}</h2>
      <Table
        label={label}
        rows={rows}
        rowKey={(r) => r.id}
        columns={[
          {
            key: "player",
            label: "Player",
            cell: ({ player }) =>
              player ? (
                <span className="inline-block min-w-40">
                  {player.gamertag ?? "Gamertag not recorded"}
                  <span className="block text-note font-normal text-quiet">
                    {who(player)}
                  </span>
                  <LeftEarlyMark reason={player.left_early} />
                </span>
              ) : (
                "Total on the screen"
              ),
          },
          {
            key: "grade",
            label: "Grade",
            cell: (r) => (r.player ? r.player.grade : ""),
          },
          ...counts.map((c) => ({
            key: c.key,
            label: c.short,
            title: c.label,
            numeric: true,
            cell: (r: Line) => r.stats[c.key],
          })),
        ]}
      />
    </section>
  );
}

const actions = {
  confirmed: "Added",
  imported: "Loaded from the published copy",
  corrected: "Corrected",
  voided: "Voided",
  restored: "Restored",
};

function History({ game, path }: { game: Game; path: string }) {
  const squad = useOutletContext<Squad>();
  const id = useId();
  const history = useQuery({
    queryKey: ["games", squad.id, "history", game.id, game.revision],
    queryFn: ({ signal }) =>
      api<List<GameEvent>>(`${path}/history`, { signal }),
  });
  return (
    <section aria-labelledby={id}>
      <h2 id={id} className="mb-3 text-section">
        History
      </h2>
      {history.data ? (
        <ol>
          {history.data.items.map((e, i) => (
            <li key={i} className="border-t border-line py-2">
              <strong>{actions[e.action]}</strong>{" "}
              <span className="text-quiet">
                {new Date(e.created_at).toLocaleString()}
              </span>
              {e.reason && <p>Reason: {e.reason}</p>}
              {e.action === "corrected" && (
                <ul className="text-quiet">
                  {e.changes.map((c) => (
                    <li key={c.field}>
                      {changedField(c.field, game)}: {shown(c.before, c.field)}{" "}
                      → {shown(c.after, c.field)}
                    </li>
                  ))}
                </ul>
              )}
            </li>
          ))}
        </ol>
      ) : history.error ? (
        <Failure error={history.error} onRetry={() => void history.refetch()} />
      ) : (
        <Loading what="the history" />
      )}
    </section>
  );
}
