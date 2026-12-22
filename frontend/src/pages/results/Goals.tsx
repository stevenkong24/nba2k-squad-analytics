import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useOutletContext } from "react-router";

import { useReport, type Goal, type Goals } from "../../api/analytics";
import { api, ApiError, type Squad } from "../../api/client";
import { Notes, SquadLink } from "../../components/analytics";
import { Button } from "../../components/Button";
import { Dialog } from "../../components/Dialog";
import { Form, SelectField, TextField } from "../../components/Form";
import { MetricValue, Reliability, show } from "../../components/MetricValue";
import { Section } from "../../components/Section";
import { Table } from "../../components/Table";
import { gamesLabel, wins } from "../../components/WinRange";
import { metric, teamMetrics } from "../../metrics";
import { readOnly } from "../../published/mode";

const isPercent = (key: string) => metric(key).format === "percent";

/** One game's value or a target. Most are whole counts. */
const plain = (key: string, value: number) =>
  isPercent(key)
    ? show(value, "percent")
    : Number.isInteger(value)
      ? String(value).replace("-", "−")
      : show(value, "number");

const directions = { at_most: "at most", at_least: "at least" };

const goalLabel = (g: Goal) =>
  `${metric(g.metric).label}: ${directions[g.direction]} ${plain(g.metric, g.target)}`;

/** The form's text as a request. A percentage is typed as 45 and sent as 0.45. */
export function toGoal({
  metric: key = "",
  direction = "",
  target = "",
}: Record<string, string>) {
  const text = target.trim().replace(",", ".").replace(/%$/, "").trim();
  if (!/^[-−]?\d+(\.\d+)?$/.test(text))
    throw new ApiError("validation_failed", "Some values are not valid", [
      { field: "target", code: "not_a_number", message: "Must be a number" },
    ]);
  const value = Number(text.replace("−", "-"));
  return {
    metric: key,
    direction,
    target: isPercent(key) ? Number((value / 100).toFixed(6)) : value,
  };
}

type Open =
  { kind: "add"; goal?: Goal } | { kind: "change" | "archive"; goal: Goal };

/** What the squad wants to reach in each game, and whether it does. */
export function SquadGoals() {
  const squad = useOutletContext<Squad>();
  const queries = useQueryClient();
  const query = useReport<Goals>("goals");
  const [open, setOpen] = useState<Open>();
  const [saved, setSaved] = useState("");
  const close = () => setOpen(undefined);
  const start = (next: Open) => {
    setSaved("");
    setOpen(next);
  };
  const send = async (
    path: string,
    method: string,
    body: object,
    message: string,
  ) => {
    await api(`/squads/${squad.id}/goals${path}`, { method, body });
    await queries.invalidateQueries({
      queryKey: ["analytics", squad.id, "goals"],
    });
    setSaved(message);
    close();
  };
  return (
    <div>
      <Section
        title="Goals"
        note="Automatic goals are what you reach in at least half of your wins and clearly less often in losses. They follow your games, so they can move after each one. All of this shows what happened together, not what caused it."
        query={query}
      >
        {({ data }) => (
          <>
            <Waiting data={data} />
            {data.items.length > 0 && (
              <Table
                label="Goals"
                rows={data.items}
                rowKey={(g) => g.id}
                columns={[
                  {
                    key: "goal",
                    label: "Goal",
                    cell: (g) => (
                      <>
                        {goalLabel(g)}
                        <span className="block text-note font-normal text-quiet">
                          {g.automatic ? "Automatic" : "Set by you"}
                        </span>
                      </>
                    ),
                  },
                  {
                    key: "met",
                    label: "Met",
                    numeric: true,
                    cell: (g) => (
                      <>
                        <MetricValue metric={g.met} format="percent" />
                        {g.missing_games > 0 && (
                          <span className="block text-note text-quiet">
                            {gamesLabel(g.missing_games)} without a value
                          </span>
                        )}
                      </>
                    ),
                  },
                  ...(
                    [
                      ["when_met", "Won–lost when met"],
                      ["when_missed", "Won–lost when missed"],
                    ] as const
                  ).map(([key, label]) => ({
                    key,
                    label,
                    numeric: true,
                    cell: (g: Goals["items"][number]) => (
                      <>
                        {wins(g[key])}
                        <span className="block text-note text-quiet">
                          {gamesLabel(g[key].games)},{" "}
                          <Reliability tier={g[key].win_rate.reliability} />
                        </span>
                      </>
                    ),
                  })),
                  {
                    key: "last",
                    label: "Last 10 games, newest first",
                    cell: (g) =>
                      g.last.length === 0 ? (
                        <span className="text-quiet">No games yet</span>
                      ) : (
                        <ol className="flex gap-3">
                          {g.last.map((game) => (
                            <li key={game.game_id} className="text-center">
                              <SquadLink to={`games/${game.game_id}`}>
                                {game.value === null
                                  ? "Not recorded"
                                  : plain(g.metric, game.value)}
                              </SquadLink>
                              {game.met !== null && (
                                <span className="block text-note text-quiet">
                                  {game.met ? "Met" : "Missed"}
                                </span>
                              )}
                            </li>
                          ))}
                        </ol>
                      ),
                  },
                  ...(readOnly
                    ? []
                    : [
                        {
                          key: "edit",
                          label: "Edit",
                          cell: (goal: Goals["items"][number]) =>
                            goal.automatic ? (
                              <Button
                                aria-label={`Set your own instead of ${goalLabel(goal)}`}
                                onClick={() => start({ kind: "add", goal })}
                              >
                                Set your own
                              </Button>
                            ) : (
                              <span className="flex gap-3">
                                {(["change", "archive"] as const).map(
                                  (kind) => (
                                    <Button
                                      key={kind}
                                      aria-label={`${kind === "change" ? "Change" : "Archive"} ${goalLabel(goal)}`}
                                      onClick={() => start({ kind, goal })}
                                    >
                                      {kind === "change" ? "Change" : "Archive"}
                                    </Button>
                                  ),
                                )}
                              </span>
                            ),
                        },
                      ]),
                ]}
              />
            )}
            {data.items.length > 0 && (
              <Notes guests={data.guest_games} early={data.ended_early_games} />
            )}
          </>
        )}
      </Section>
      {!readOnly && (
        <Button className="mt-3" onClick={() => start({ kind: "add" })}>
          Add goal
        </Button>
      )}
      <p role="status" className="mt-2">
        {saved}
      </p>
      {open?.kind === "add" && (
        <GoalDialog
          title="Add a goal"
          submit="Add goal"
          goal={open.goal}
          onClose={close}
          save={(body) => send("", "POST", body, "The goal was added.")}
        />
      )}
      {open?.kind === "change" && (
        <GoalDialog
          title="Change the goal"
          submit="Save changes"
          goal={open.goal}
          onClose={close}
          save={(body) =>
            send(`/${open.goal.id}`, "PATCH", body, "The goal was changed.")
          }
        />
      )}
      {open?.kind === "archive" && (
        <Dialog title="Archive this goal?" onClose={close}>
          <p className="mt-2">{goalLabel(open.goal)}</p>
          <p className="text-quiet">
            It disappears from this page. No game changes, and you can add the
            same goal again.
          </p>
          <Form
            submit="Archive goal"
            onCancel={close}
            save={() =>
              send(
                `/${open.goal.id}`,
                "PATCH",
                { archived: true },
                "The goal was archived.",
              )
            }
          >
            {null}
          </Form>
        </Dialog>
      )}
    </div>
  );
}

/** Why there are no automatic goals. */
function Waiting({ data }: { data: Goals }) {
  if (data.items.some((g) => g.automatic)) return null;
  const waiting = data.wins < data.needed || data.losses < data.needed;
  return (
    <p className="py-3 text-quiet">
      {waiting
        ? `Automatic goals start at ${data.needed} wins and ${data.needed} losses. You have ${data.wins} and ${data.losses}.`
        : "No statistic without a goal of your own separates your wins from your losses clearly enough for an automatic one."}
    </p>
  );
}

function GoalDialog({
  title,
  submit,
  goal,
  onClose,
  save,
}: {
  title: string;
  submit: string;
  goal?: Goal | undefined;
  onClose: () => void;
  save: (body: object) => Promise<unknown>;
}) {
  return (
    <Dialog title={title} onClose={onClose}>
      <Form
        submit={submit}
        onCancel={onClose}
        save={(values) => save(toGoal(values))}
      >
        <SelectField
          name="metric"
          label="Statistic"
          options={teamMetrics
            .filter((key) => key !== "margin") // it is the result itself
            .map((key) => ({ value: key, label: metric(key).label }))}
          defaultValue={goal?.metric}
        />
        <SelectField
          name="direction"
          label="Aim for"
          options={[
            { value: "at_most", label: "At most" },
            { value: "at_least", label: "At least" },
          ]}
          defaultValue={goal?.direction}
        />
        <TextField
          name="target"
          label="Number"
          hint="For one game. Write 45 for 45%. The number itself counts as met, so fewer than 10 is at most 9."
          defaultValue={
            goal &&
            String(
              isPercent(goal.metric)
                ? Number((goal.target * 100).toFixed(4))
                : goal.target,
            )
          }
        />
      </Form>
    </Dialog>
  );
}
