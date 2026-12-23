import { publishedAt } from "../../published/answers";
import { readOnly } from "../../published/mode";

/** Whether the season was over when its games were read. The published copy knows only those from before it was published. */
export const isOver = (end: string, readAt: number) =>
  (readOnly ? Date.parse(publishedAt() ?? "") : readAt) >= Date.parse(end);
