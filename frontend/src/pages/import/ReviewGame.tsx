import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Link, useNavigate, useOutletContext } from "react-router";

import type { GameIngestion, Member, Squad } from "../../api/client";
import { Button } from "../../components/Button";
import { Form } from "../../components/Form";
import { Failure, Loading } from "../../components/states";
import { useMembers } from "../builds/queries";
import {
  emptyGame,
  swapSides,
  toDraft,
  toTexts,
  withQuarters,
} from "./gameDraft";
import { GameFields, gameLabel } from "./GameFields";
import {
  Checks,
  Discard,
  ReviewStates,
  Screenshots,
  useChecks,
  useDraft,
} from "./review";

export function ReviewGame() {
  const squad = useOutletContext<Squad>();
  const members = useMembers(squad.id);
  return (
    <ReviewStates<GameIngestion>
      noun="game"
      empty={emptyGame}
      upload={`/squads/${squad.id}/import`}
      finished={(i) => ({
        to: `/squads/${squad.id}/games/${i.game_id}`,
        label: "Open the game",
      })}
    >
      {(props) =>
        members.data ? (
          <Review {...props} members={members.data.items} />
        ) : members.error ? (
          <Failure
            error={members.error}
            onRetry={() => void members.refetch()}
          />
        ) : (
          <Loading what="players" />
        )
      }
    </ReviewStates>
  );
}

function Review({
  path,
  ingestion,
  members,
  reload,
}: {
  path: string;
  ingestion: GameIngestion;
  members: Member[];
  reload: () => Promise<void>;
}) {
  const squad = useOutletContext<Squad>();
  const queries = useQueryClient();
  const navigate = useNavigate();
  const [shape] = useState(() => withQuarters(ingestion.draft ?? emptyGame));
  const [start] = useState(() => toTexts(shape));
  const draft = useDraft(path, ingestion, start, (texts) =>
    toDraft(shape, texts),
  );
  const { now, texts, change } = draft;
  const checks = useChecks(draft);
  const home = `/squads/${squad.id}`;

  return (
    <div className="mt-4 grid items-start gap-6 2xl:grid-cols-[1fr_2fr]">
      <div className="grid min-w-0 gap-3 2xl:sticky 2xl:top-4">
        <Screenshots ids={ingestion.upload_ids} />
        {ingestion.extraction.payload?.notes?.map((text) => (
          <p key={text} className="text-quiet">
            {text}
          </p>
        ))}
      </div>
      <div className="min-w-0">
        <p className="text-quiet">
          Compare every value with the screenshot. Changes are saved as you
          type, and the game counts only when you press the button.
        </p>
        <div className="mt-2">
          <Button onClick={() => change(swapSides(texts))}>
            Swap the two teams
          </Button>
        </div>
        <Form
          submit="Add game"
          blocked={checks.blocked}
          save={async () => {
            const game = await draft.confirm<{ id: string }>(checks.codes);
            await queries.invalidateQueries({ queryKey: ["games"] });
            await navigate(`${home}/games/${game.id}`, {
              state: { done: "The game was added." },
            });
          }}
        >
          <GameFields
            shape={shape}
            texts={texts}
            errors={checks.errors}
            before={
              new Map((now.changes ?? []).map((c) => [c.field, c.before]))
            }
            unsure={now.unsure ?? []}
            members={members}
            suggestions={now.suggestions ?? []}
            change={change}
          />
          {now.duplicates?.map((d) => (
            <p key={d.game_id}>
              {d.exact ? "Already recorded: " : "Maybe the same: "}
              <Link
                to={`${home}/games/${d.game_id}`}
                className="text-accent underline underline-offset-4"
              >
                game added {new Date(d.created_at).toLocaleString()}
              </Link>
            </p>
          ))}
          <Checks
            checks={checks}
            failure={draft.failure}
            label={gameLabel(texts)}
            save={draft.save}
            reload={reload}
          />
        </Form>
        <div className="mt-3">
          <Discard path={path} noun="game" to={`${home}/import`} />
        </div>
      </div>
    </div>
  );
}
