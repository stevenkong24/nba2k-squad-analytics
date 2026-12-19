import type { ComponentProps } from "react";

const looks = {
  main: "bg-accent font-semibold text-on-accent",
  plain: "border border-control hover:bg-raised",
  danger: "border border-danger text-danger hover:bg-raised",
};

export function Button({
  look = "plain",
  className = "",
  ...props
}: ComponentProps<"button"> & { look?: keyof typeof looks }) {
  return (
    <button
      type="button"
      {...props}
      className={`min-h-11 cursor-pointer rounded-control px-4 whitespace-nowrap disabled:cursor-default disabled:border-line disabled:text-quiet ${looks[look]} ${className}`}
    />
  );
}
