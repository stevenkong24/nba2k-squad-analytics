import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useNavigate, useOutletContext } from "react-router";

import { api, type Squad } from "../../api/client";
import { Button } from "../../components/Button";
import { Dialog } from "../../components/Dialog";
import { Form, TextField } from "../../components/Form";

export function SettingsPage() {
  const squad = useOutletContext<Squad>();
  const queries = useQueryClient();
  const navigate = useNavigate();
  const [saved, setSaved] = useState("");
  const [adding, setAdding] = useState(false);
  const refresh = () => queries.invalidateQueries({ queryKey: ["squads"] });
  return (
    <div className="max-w-md py-6">
      <title>Settings – NBA 2K Squad Analytics</title>
      <h1 className="text-title">Settings</h1>
      <section className="mt-6">
        <h2 className="text-section">This squad</h2>
        <Form
          key={squad.id}
          submit="Save name"
          save={async (values) => {
            setSaved("");
            await api(`/squads/${squad.id}`, { method: "PATCH", body: values });
            await refresh();
            setSaved("The name was saved.");
          }}
        >
          <TextField name="name" label="Squad name" defaultValue={squad.name} />
        </Form>
        <p role="status" className="mt-2">
          {saved}
        </p>
      </section>
      <section className="mt-6">
        <h2 className="text-section">Another squad</h2>
        <p className="text-quiet">
          Players and their builds can belong to several squads. Games and
          statistics stay separate.
        </p>
        <Button className="mt-4" onClick={() => setAdding(true)}>
          Add a squad
        </Button>
        {adding && (
          <Dialog title="Add a squad" onClose={() => setAdding(false)}>
            <Form
              submit="Create squad"
              onCancel={() => setAdding(false)}
              save={async (values) => {
                const created = await api<Squad>("/squads", {
                  method: "POST",
                  body: values,
                });
                await refresh();
                await navigate(`/squads/${created.id}/players?view=roster`);
              }}
            >
              <TextField name="name" label="Name of the new squad" />
            </Form>
          </Dialog>
        )}
      </section>
    </div>
  );
}
