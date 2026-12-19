import { useSearchParams } from "react-router";

/** Rows per page, which is also the API's default. */
export const pageSize = 25;

/**
 * Filters, sorting and the page offset, kept in the address. An empty value removes a key, and any change except to the
 * offset returns to the first page.
 */
export function useUrlState() {
  const [params, setParams] = useSearchParams();
  const set = (changes: Record<string, string>) =>
    setParams((old) => {
      const next = new URLSearchParams(old);
      next.delete("offset");
      for (const [key, value] of Object.entries(changes))
        if (value === "" || (key === "offset" && value === "0"))
          next.delete(key);
        else next.set(key, value);
      return next;
    });
  return [params, set] as const;
}
