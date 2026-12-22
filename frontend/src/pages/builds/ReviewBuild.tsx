import { useQueryClient } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { useNavigate, useOutletContext } from "react-router";

import {
  type Attribute,
  type Build,
  type BuildDraft,
  type BuildPayload,
  type Ingestion,
  type Member,
  type Squad,
} from "../../api/client";
import { Form, SelectField } from "../../components/Form";
import { Failure, Loading } from "../../components/states";
import {
  Checks,
  Discard,
  ReviewStates,
  Screenshots,
  useChecks,
  useDraft,
} from "../import/review";
import { BuildFields } from "./BuildForm";
import { toDraft, toTexts } from "./convert";
import { edition, useAttributes, useMembers } from "./queries";

const emptyDraft: BuildDraft = {
  player_id: null,
  nickname: null,
  position: null,
  height_in: null,
  weight_lb: null,
  wingspan_in: null,
  overall: null,
  attributes: null,
};

export function ReviewBuild() {
  const squad = useOutletContext<Squad>();
  const members = useMembers(squad.id);
  const attributes = useAttributes(edition);
  return (
    <ReviewStates<Ingestion>
      noun="build"
      empty={emptyDraft}
      upload={`/squads/${squad.id}/builds/import`}
      finished={() => ({
        to: `/squads/${squad.id}/builds?view=list`,
        label: "Go to builds",
      })}
    >
      {(props) => {
        for (const query of [members, attributes])
          if (query.error && !query.data)
            return (
              <Failure
                error={query.error}
                onRetry={() => void query.refetch()}
              />
            );
        if (!members.data || !attributes.data)
          return <Loading what="players and attributes" />;
        return (
          <Review
            {...props}
            members={members.data.items}
            ratings={attributes.data.items}
          />
        );
      }}
    </ReviewStates>
  );
}

function Review({
  path,
  ingestion,
  members,
  ratings,
  reload,
}: {
  path: string;
  ingestion: Ingestion;
  members: Member[];
  ratings: Attribute[];
  reload: () => Promise<void>;
}) {
  const squad = useOutletContext<Squad>();
  const queries = useQueryClient();
  const navigate = useNavigate();
  const builds = `/squads/${squad.id}/builds?view=list`;
  const [start] = useState((): Record<string, string> => {
    const draft = ingestion.draft ?? emptyDraft;
    return { ...toTexts(draft), player_id: draft.player_id ?? "" };
  });
  const draft = useDraft(path, ingestion, start, toDraft);
  const checks = useChecks(draft);
  const change = (e: FormEvent) => {
    const { name, value } = e.target as HTMLInputElement;
    if (name) draft.change({ [name]: value });
  };

  const { payload } = ingestion.extraction;
  const read = payload && readTexts(payload);
  const note = (field: string) => {
    const seen = read?.[field];
    if (!seen) return undefined;
    const check = (message: string) => (
      <strong className="text-ink">Check: {message}</strong>
    );
    const conflict = checks.warnings.find(
      (f) => f.field === field && f.code === "conflict",
    );
    if ((draft.texts[field] ?? "").trim() !== seen.text)
      return seen.text ? `Edited. Read as ${seen.text}` : "Typed by you";
    if (conflict) return check(conflict.message);
    if (!seen.text) return check("not readable");
    return { low: check("unsure"), medium: "Fairly sure", high: undefined }[
      seen.confidence
    ];
  };
  const labels: Record<string, string> = {
    player_id: "Player",
    nickname: "Build name",
    name: "Build name",
    gamertag: "Gamertag",
    position: "Build position",
    height_in: "Height",
    weight_lb: "Weight",
    wingspan_in: "Wingspan",
    overall: "Overall",
    ...Object.fromEntries(ratings.map((a) => [`attributes.${a.key}`, a.label])),
  };

  return (
    <div className="mt-4 grid items-start gap-6 lg:grid-cols-2">
      <div className="grid min-w-0 gap-3 lg:sticky lg:top-4">
        <Screenshots ids={ingestion.upload_ids} />
        {payload?.gamertag.value && (
          <p>
            Gamertag on the screenshot:{" "}
            <strong>{payload.gamertag.value}</strong>
          </p>
        )}
        {payload?.notes?.map((text) => (
          <p key={text} className="text-quiet">
            {text}
          </p>
        ))}
      </div>
      <div onChange={change}>
        <Form
          submit="Add build"
          errors={checks.errors}
          blocked={checks.blocked}
          save={async () => {
            const build = await draft.confirm<Build>(checks.codes);
            await queries.invalidateQueries({ queryKey: ["builds"] });
            await navigate(builds, {
              state: { done: `${build.nickname} was added.` },
            });
          }}
        >
          <p className="text-quiet">
            Compare every value with the screenshot. Changes are saved as you
            type, and the build is added only when you press the button.
          </p>
          <BuildFields ratings={ratings} texts={start} note={note}>
            <SelectField
              name="player_id"
              label="Player"
              defaultValue={start.player_id}
              options={members.map((m) => ({
                value: m.player_id,
                label: m.display_name,
              }))}
            />
          </BuildFields>
          <Checks
            checks={checks}
            failure={draft.failure}
            label={(field) => labels[field] ?? field}
            save={draft.save}
            reload={reload}
          />
        </Form>
        <div className="mt-3">
          <Discard path={path} noun="build" to={builds} />
        </div>
      </div>
    </div>
  );
}

/** What the reader saw, as the form would show it. */
function readTexts(p: BuildPayload) {
  const { name, position, height_in, weight_lb, wingspan_in, overall } = p;
  const attributes = Object.entries(p.attributes);
  const texts = toTexts({
    nickname: name.value,
    position: position.value,
    height_in: height_in.value,
    weight_lb: weight_lb.value,
    wingspan_in: wingspan_in.value,
    overall: overall.value,
    attributes: Object.fromEntries(attributes.map(([k, f]) => [k, f.value])),
  });
  const fields = {
    nickname: name,
    position,
    height_in,
    weight_lb,
    wingspan_in,
    overall,
    ...Object.fromEntries(attributes.map(([k, f]) => [`attributes.${k}`, f])),
  };
  return Object.fromEntries(
    Object.entries(fields).map(([field, { confidence }]) => [
      field,
      { text: texts[field] ?? "", confidence },
    ]),
  );
}
