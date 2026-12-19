import { ApiError, type FieldError } from "../../api/client";

/** Inches as the game shows them, such as 6'7. */
export const feet = (inches: number) =>
  `${Math.floor(inches / 12)}'${inches % 12}`;

/** Reads 6'7, 6'7", 6 7 or 6' as inches. Returns undefined for anything else. */
function inches(text: string) {
  const match = /^(\d)\s*(?:['’′]\s*|\s)(?:(\d{1,2})\s*(?:["”″]|'')?)?$/.exec(
    text,
  );
  const rest = Number(match?.[2] ?? 0);
  return match && rest < 12 ? Number(match[1]) * 12 + rest : undefined;
}

const wholeNumber = (text: string) =>
  /^\d{1,9}$/.test(text) ? Number(text) : undefined;

/** Turns the text of the build form into an API request. Empty means unknown, so it becomes null and never zero. */
export function toBuild(values: Record<string, string>) {
  const bad: FieldError[] = [];
  const read = (
    field: string,
    parse: (text: string) => number | undefined,
    message: string,
  ) => {
    const text = (values[field] ?? "").trim();
    if (text === "") return null;
    const value = parse(text);
    if (value === undefined) bad.push({ field, code: "not_a_number", message });
    return value ?? null;
  };
  const number = (field: string) =>
    read(field, wholeNumber, "Must be a whole number");
  const length = (field: string) =>
    read(field, inches, "Write feet and inches, such as 6'7");

  const attributes: Record<string, number | null> = {};
  for (const field of Object.keys(values))
    if (field.startsWith("attributes."))
      attributes[field.slice("attributes.".length)] = number(field);
  const build = {
    nickname: values.nickname ?? "",
    position: values.position ?? "",
    height_in: length("height_in"),
    weight_lb: number("weight_lb"),
    wingspan_in: length("wingspan_in"),
    overall: number("overall"),
    attributes,
  };
  if (bad.length > 0)
    throw new ApiError("validation_failed", "Some values are not valid", bad);
  return build;
}
