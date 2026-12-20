import { useId } from "react";

import { useUrlState } from "../urlState";
import { Button } from "./Button";
import { selectLook } from "./select";

export type Filter = {
  /** The key in the address and in the API. */
  name: string;
  label: string;
  /** What choosing nothing means, such as "All players". */
  any: string;
  options: { value: string; label: string }[];
  /** Another key that a new choice removes from the address. */
  clears?: string;
};

/** Choices that narrow a list. They live in the address, so a link or the back button restores them. */
export function Filters({ filters }: { filters: Filter[] }) {
  const id = useId();
  const [params, set] = useUrlState();
  return (
    <div
      role="group"
      aria-label="Filters"
      className="flex flex-wrap items-end gap-3"
    >
      {filters.map((f) => (
        <div key={f.name}>
          <label htmlFor={id + f.name} className="block text-note text-quiet">
            {f.label}
          </label>
          <select
            id={id + f.name}
            value={params.get(f.name) ?? ""}
            onChange={(e) =>
              set({
                [f.name]: e.target.value,
                ...(f.clears && { [f.clears]: "" }),
              })
            }
            className={selectLook}
          >
            <option value="">{f.any}</option>
            {f.options.map((o) => (
              <option key={o.value} value={o.value}>
                {o.label}
              </option>
            ))}
          </select>
        </div>
      ))}
      {filters.length > 1 && filters.some((f) => params.has(f.name)) && (
        <Button
          onClick={() =>
            set(Object.fromEntries(filters.map((f) => [f.name, ""])))
          }
        >
          Clear filters
        </Button>
      )}
    </div>
  );
}
