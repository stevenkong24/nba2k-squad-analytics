import type { ReactNode } from "react";
import { BrowserRouter } from "react-router";

/**
 * Without transitions a change of the address is on the page before the next key press or click. With them the page
 * may still show the old address then, and the next change overwrites this one.
 */
export const AppRouter = ({ children }: { children: ReactNode }) => (
  <BrowserRouter basename={import.meta.env.BASE_URL} useTransitions={false}>
    {children}
  </BrowserRouter>
);
