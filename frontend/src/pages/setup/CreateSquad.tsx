import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router";

import { api, type Squad } from "../../api/client";
import { Form, TextField } from "../../components/Form";

/** The first screen of an empty app. */
export function CreateSquad() {
  const queries = useQueryClient();
  const navigate = useNavigate();
  return (
    <div className="max-w-md py-10">
      <title>Create your squad – NBA 2K Squad Analytics</title>
      <h1 className="text-title">Create your squad</h1>
      <p className="mt-2 text-quiet">
        Name it first. Next, you'll add the four players.
      </p>
      <Form
        submit="Create squad"
        save={async (values) => {
          const squad = await api<Squad>("/squads", {
            method: "POST",
            body: values,
          });
          // In this order: once the squad is in the list, the start page would open its overview.
          await navigate(`/squads/${squad.id}/players?view=roster`);
          await queries.invalidateQueries({ queryKey: ["squads"] });
        }}
      >
        <TextField name="name" label="Squad name" />
      </Form>
    </div>
  );
}
