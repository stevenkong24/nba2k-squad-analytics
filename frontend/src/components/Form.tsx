import { useMutation } from "@tanstack/react-query";
import {
  createContext,
  useContext,
  useEffect,
  useId,
  useRef,
  useState,
  type ComponentProps,
  type ReactNode,
} from "react";

import { ApiError } from "../api/client";
import { Button } from "./Button";

const FieldErrors = createContext<Record<string, string>>({});

/**
 * Sends its named fields to save, as text. Errors that name a field appear beside it and the rest above the button.
 * The server checks the values. save may also throw an ApiError for text that cannot be converted.
 */
export function Form({
  save,
  submit,
  working = "Saving…",
  onCancel,
  errors = {},
  blocked = false,
  children,
}: {
  save: (values: Record<string, string>) => Promise<unknown>;
  submit: string;
  /** What the button says while save runs. */
  working?: string;
  onCancel?: () => void;
  /** Problems that are known before submitting, by field. */
  errors?: Record<string, string>;
  /** Makes submitting impossible. Say why nearby. */
  blocked?: boolean;
  children: ReactNode;
}) {
  const ref = useRef<HTMLFormElement>(null);
  const [beside, setBeside] = useState<Record<string, string>>({});
  const [above, setAbove] = useState<string[]>([]);
  const mutation = useMutation({
    mutationFn: save,
    onMutate: () => {
      setBeside({});
      setAbove([]);
    },
    onError: (error) => {
      const fields = error instanceof ApiError ? error.fields : [];
      const shown = fields.filter((f) =>
        ref.current?.elements.namedItem(f.field),
      );
      setBeside(Object.fromEntries(shown.map((f) => [f.field, f.message])));
      if (fields.length > 0)
        setAbove(
          fields
            .filter((f) => !shown.includes(f))
            .map((f) => `${f.field}: ${f.message}`),
        );
      else
        setAbove([
          error instanceof ApiError
            ? error.message
            : "Something unexpected went wrong.",
        ]);
    },
  });
  useEffect(() => {
    ref.current
      ?.querySelector<HTMLInputElement>("[aria-invalid=true]")
      ?.focus();
  }, [beside]);

  return (
    <form
      ref={ref}
      noValidate
      className="mt-4 grid grid-cols-1 gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        if (mutation.isPending || blocked) return;
        const values: Record<string, string> = {};
        for (const [name, value] of new FormData(e.currentTarget))
          if (typeof value === "string") values[name] = value;
        mutation.mutate(values);
      }}
    >
      <FieldErrors value={{ ...errors, ...beside }}>{children}</FieldErrors>
      {above.length > 0 && (
        <ul role="alert" className="text-danger">
          {above.map((message) => (
            <li key={message}>{message}</li>
          ))}
        </ul>
      )}
      <div className="flex gap-3">
        <Button
          type="submit"
          look="main"
          disabled={blocked}
          aria-disabled={mutation.isPending}
        >
          {mutation.isPending ? working : submit}
        </Button>
        {onCancel && <Button onClick={onCancel}>Cancel</Button>}
      </div>
    </form>
  );
}

type FieldProps = { name: string; label: string; hint?: ReactNode };

/** The label, hint and error around one control of a Form. */
function Field({
  name,
  label,
  hint,
  control,
}: FieldProps & {
  control: (
    props: Pick<
      ComponentProps<"input">,
      "id" | "name" | "aria-invalid" | "aria-describedby" | "className"
    >,
  ) => ReactNode;
}) {
  const id = useId();
  const error = useContext(FieldErrors)[name];
  const notes = [hint && `${id}-hint`, error && `${id}-error`].filter(Boolean);
  return (
    <div>
      <label htmlFor={id} className="font-semibold">
        {label}
      </label>
      {hint && (
        <p id={`${id}-hint`} className="text-note text-quiet">
          {hint}
        </p>
      )}
      {control({
        id,
        name,
        "aria-invalid": error !== undefined,
        "aria-describedby": notes.join(" ") || undefined,
        className:
          "mt-1 min-h-11 w-full rounded-control border border-control bg-ground px-3 hover:border-accent aria-invalid:border-danger",
      })}
      {error && (
        <p id={`${id}-error`} className="mt-1 text-note text-danger">
          {error}
        </p>
      )}
    </div>
  );
}

/** A labelled text input inside a Form. Its name is the field name in the API. */
export function TextField({
  name,
  label,
  hint,
  ...props
}: ComponentProps<"input"> & FieldProps) {
  return (
    <Field
      {...{ name, label }}
      {...(hint ? { hint } : {})}
      control={(field) => <input autoComplete="off" {...props} {...field} />}
    />
  );
}

/** A labelled choice inside a Form. It starts empty unless there is a default. */
export function SelectField({
  name,
  label,
  hint,
  options,
  defaultValue = "",
}: FieldProps & {
  options: { value: string; label: string }[];
  defaultValue?: string | undefined;
}) {
  return (
    <Field
      {...{ name, label }}
      {...(hint ? { hint } : {})}
      control={(field) => (
        <select {...field} defaultValue={defaultValue}>
          <option value="">Choose</option>
          {options.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
      )}
    />
  );
}
