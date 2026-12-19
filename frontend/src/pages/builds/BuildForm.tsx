import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { ReactNode } from "react";
import {
  useNavigate,
  useOutletContext,
  useParams,
  useSearchParams,
} from "react-router";

import {
  api,
  ApiError,
  type Attribute,
  type Build,
  type List,
  type Member,
  type Squad,
} from "../../api/client";
import { LinkButton } from "../../components/Button";
import { Form, SelectField, TextField } from "../../components/Form";
import { Failure, Loading, Notice } from "../../components/states";
import { feet, toBuild } from "./convert";

const edition = "nba2k27"; // the only edition this version supports

const positions = ["PG", "SG", "SF", "PF", "C"].map((p) => ({
  value: p,
  label: p,
}));

export function NewBuild() {
  const squad = useOutletContext<Squad>();
  const [params] = useSearchParams();
  const members = useQuery({
    queryKey: ["members", squad.id],
    queryFn: ({ signal }) =>
      api<List<Member>>(`/squads/${squad.id}/members?limit=100`, { signal }),
  });
  const title = <title>Add build – NBA 2K Squad Analytics</title>;
  if (!members.data)
    return (
      <>
        {title}
        {members.error ? (
          <Failure
            error={members.error}
            onRetry={() => void members.refetch()}
          />
        ) : (
          <Loading what="players" />
        )}
      </>
    );
  if (members.data.items.length === 0)
    return (
      <Notice title="Add your players first">
        {title}
        <p className="mb-4">Every build belongs to a player.</p>
        <LinkButton look="main" to={`/squads/${squad.id}/players`}>
          Go to players
        </LinkButton>
      </Notice>
    );
  return (
    <div className="py-6">
      {title}
      <h1 className="text-title">Add build</h1>
      <Fields
        edition={edition}
        submit="Add build"
        save={({ player_id, ...values }) => {
          const build = toBuild(values);
          if (!player_id)
            throw new ApiError("validation_failed", "No player", [
              { field: "player_id", code: "required", message: "Required" },
            ]);
          return api<Build>(`/players/${player_id}/builds`, {
            method: "POST",
            body: { edition, ...build },
          });
        }}
        done={(b) => `${b.nickname} was added.`}
      >
        <SelectField
          name="player_id"
          label="Player"
          defaultValue={params.get("player") ?? ""}
          options={members.data.items.map((m) => ({
            value: m.player_id,
            label: m.display_name,
          }))}
        />
      </Fields>
    </div>
  );
}

export function EditBuild() {
  const { buildId = "" } = useParams();
  const build = useQuery({
    queryKey: ["build", buildId],
    queryFn: ({ signal }) => api<Build>(`/builds/${buildId}`, { signal }),
    gcTime: 0, // the form copies these values once, so it must never start from an old copy
  });
  const title = <title>Edit build – NBA 2K Squad Analytics</title>;
  if (!build.data)
    return (
      <>
        {title}
        {build.error ? (
          <Failure error={build.error} onRetry={() => void build.refetch()} />
        ) : (
          <Loading what="the build" />
        )}
      </>
    );
  return (
    <div className="py-6">
      {title}
      <h1 className="text-title">Edit {build.data.nickname}</h1>
      <Fields
        key={buildId}
        edition={build.data.edition}
        build={build.data}
        submit="Save changes"
        save={(values) =>
          api<Build>(`/builds/${buildId}`, {
            method: "PATCH",
            body: toBuild(values),
          })
        }
        done={(b) => `${b.nickname} was saved.`}
      />
    </div>
  );
}

function Fields({
  edition,
  build,
  submit,
  save,
  done,
  children,
}: {
  edition: string;
  build?: Build;
  submit: string;
  save: (values: Record<string, string>) => Promise<Build>;
  done: (saved: Build) => string;
  children?: ReactNode;
}) {
  const squad = useOutletContext<Squad>();
  const queries = useQueryClient();
  const navigate = useNavigate();
  const attributes = useQuery({
    queryKey: ["attributes", edition],
    queryFn: ({ signal }) =>
      api<List<Attribute>>(`/editions/${edition}/attributes`, { signal }),
    staleTime: Infinity,
  });
  if (!attributes.data)
    return attributes.error ? (
      <Failure
        error={attributes.error}
        onRetry={() => void attributes.refetch()}
      />
    ) : (
      <Loading what="attributes" />
    );

  const ratings = attributes.data.items;
  const categories = [...new Set(ratings.map((a) => a.category))];
  const list = `/squads/${squad.id}/builds`;
  const number = (value: number | null | undefined) => value ?? "";
  const length = (value: number | null | undefined) =>
    value == null ? "" : feet(value);
  return (
    <Form
      submit={submit}
      onCancel={() => void navigate(list)}
      save={async (values) => {
        const saved = await save(values);
        await queries.invalidateQueries({ queryKey: ["builds"] });
        await navigate(list, { state: { done: done(saved) } });
      }}
    >
      <p className="text-quiet">
        Leave a number empty if you don't know it. It stays unknown and is never
        counted as zero.
      </p>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {children}
        <TextField
          name="nickname"
          label="Build name"
          defaultValue={build?.nickname}
        />
        <SelectField
          name="position"
          label="Build position"
          options={positions}
          defaultValue={build?.position}
        />
        <TextField
          name="overall"
          label="Overall"
          inputMode="numeric"
          defaultValue={number(build?.overall)}
        />
        <TextField
          name="height_in"
          label="Height (feet and inches)"
          placeholder="6'7"
          defaultValue={length(build?.height_in)}
        />
        <TextField
          name="weight_lb"
          label="Weight (pounds)"
          inputMode="numeric"
          defaultValue={number(build?.weight_lb)}
        />
        <TextField
          name="wingspan_in"
          label="Wingspan (feet and inches)"
          placeholder="6'11"
          defaultValue={length(build?.wingspan_in)}
        />
      </div>
      <div className="grid gap-x-6 gap-y-8 border-t border-line pt-4 sm:grid-cols-2 md:grid-cols-3 xl:grid-cols-6">
        {categories.map((category) => (
          <fieldset key={category} className="grid content-start gap-3">
            <legend className="mb-2 text-section font-bold [font-stretch:78%] first-letter:uppercase">
              {category}
            </legend>
            {ratings
              .filter((a) => a.category === category)
              .map((a) => (
                <TextField
                  key={a.key}
                  name={`attributes.${a.key}`}
                  label={a.label}
                  inputMode="numeric"
                  defaultValue={number(build?.attributes[a.key])}
                />
              ))}
          </fieldset>
        ))}
      </div>
    </Form>
  );
}
