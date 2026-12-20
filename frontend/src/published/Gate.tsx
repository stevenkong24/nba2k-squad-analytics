import { useState, type ReactNode } from "react";

import { ApiError } from "../api/client";
import { Form, TextField } from "../components/Form";
import { load } from "./answers";
import { unseal } from "./bundle";

/** Asks for the password before anything else. Nothing is readable without it, because the data is encrypted with it. */
export function Gate({ children }: { children: ReactNode }) {
  const [open, setOpen] = useState(false);
  if (open) return children;
  return (
    <main className="mx-auto max-w-sm px-4 py-16">
      <title>NBA 2K Squad Analytics</title>
      <h1 className="text-title">NBA 2K Squad Analytics</h1>
      <p className="mt-2 text-quiet">
        These statistics are private. Enter the squad's password.
      </p>
      <Form
        submit="Open"
        working="Opening…"
        save={async ({ password = "" }) => {
          const bundle = await unseal(await download(), password);
          if (!bundle)
            throw new ApiError("wrong_password", "", [
              {
                field: "password",
                code: "wrong",
                message: "That is not the password.",
              },
            ]);
          load(bundle);
          setOpen(true);
        }}
      >
        <TextField
          name="password"
          label="Password"
          type="password"
          autoComplete="current-password"
          autoFocus
        />
      </Form>
    </main>
  );
}

async function download() {
  const failed = new ApiError(
    "unreachable",
    "The statistics didn't download. Check your connection, then try again.",
  );
  const response = await fetch(`${import.meta.env.BASE_URL}data.bin`, {
    cache: "no-cache",
  }).catch(() => {
    throw failed;
  });
  if (!response.ok) throw failed;
  return response.arrayBuffer();
}
