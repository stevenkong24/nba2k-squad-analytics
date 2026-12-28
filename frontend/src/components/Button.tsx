import type { ComponentProps } from "react";
import { Link } from "react-router";

const looks = {
  main: "bg-fill font-semibold text-ink hover:bg-ink hover:text-on-mark",
  plain: "border border-control hover:border-accent hover:bg-raised",
  danger: "border border-danger text-danger hover:bg-raised",
};

/** A disabled main button looks plain, because quiet text on cobalt cannot be read. */
export function Button({
  look = "plain",
  className = "",
  ...props
}: ComponentProps<"button"> & { look?: keyof typeof looks }) {
  return (
    <button
      type="button"
      {...props}
      className={`min-h-11 cursor-pointer rounded-control px-4 whitespace-nowrap disabled:cursor-default disabled:border-line disabled:text-quiet ${looks[props.disabled && look === "main" ? "plain" : look]} ${className}`}
    />
  );
}

/** A link that looks like a button, for going to another page. */
export function LinkButton({
  look = "plain",
  ...props
}: ComponentProps<typeof Link> & { look?: keyof typeof looks }) {
  return (
    <Link
      {...props}
      className={`inline-flex min-h-11 items-center rounded-control px-4 whitespace-nowrap ${looks[look]}`}
    />
  );
}
