import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { MemoryRouter, useLocation } from "react-router";
import { expect, test, vi } from "vitest";

import { ApiError, type Metric } from "../api/client";
import { Dialog } from "./Dialog";
import { Filters } from "./Filters";
import { Form, TextField } from "./Form";
import { MetricValue } from "./MetricValue";
import { Table, type Column } from "./Table";

const metric = (changes: Partial<Metric>): Metric => ({
  value: 0.5412,
  sample_size: 12,
  reliability: "low",
  estimate: false,
  unavailable_reason: null,
  ...changes,
});

test.each<[string, Partial<Metric>, "number" | "percent" | "signed", string]>([
  ["a percentage", {}, "percent", "54.1%12 games, Reliability: Low"],
  ["zero", { value: 0 }, "number", "0.012 games, Reliability: Low"],
  ["a gain", { value: 3 }, "signed", "+3.012 games, Reliability: Low"],
  ["a loss", { value: -4.25 }, "signed", "−4.312 games, Reliability: Low"],
  [
    "an estimate",
    { estimate: true, reliability: "moderate" },
    "percent",
    "54.1% (est.)12 games, Reliability: Moderate",
  ],
  [
    "one game",
    { sample_size: 1, reliability: "insufficient" },
    "percent",
    "54.1%1 game, Reliability: Too few games",
  ],
  [
    "enough games",
    { sample_size: 30, reliability: "high" },
    "percent",
    "54.1%30 games, Reliability: High",
  ],
  [
    "nothing recorded",
    { value: null, sample_size: 0, unavailable_reason: "not_recorded" },
    "number",
    "Not recorded",
  ],
  [
    "no games",
    { value: null, sample_size: 0, unavailable_reason: "no_games" },
    "number",
    "No games yet",
  ],
  [
    "no attempts",
    { value: null, sample_size: 2, unavailable_reason: "no_attempts" },
    "percent",
    "No attempts in 2 games",
  ],
  [
    "an unknown reason",
    { value: null, sample_size: 0, unavailable_reason: "new_reason" },
    "percent",
    "Not available",
  ],
])("a metric shows %s", (_, changes, format, text) => {
  const { container } = render(
    <MetricValue metric={metric(changes)} format={format} />,
  );
  expect(container.textContent).toBe(text);
});

function Address() {
  return <output>{useLocation().search}</output>;
}

const at = (path: string, children: ReactNode) =>
  render(
    <MemoryRouter initialEntries={[path]}>
      {children}
      <Address />
    </MemoryRouter>,
  );

type Row = { id: string; points: number | null };
const columns: Column<Row>[] = [
  { key: "name", label: "Name", cell: (r) => r.id, sort: "ascending" },
  {
    key: "points",
    label: "Points",
    cell: (r) => r.points,
    sort: "descending",
    numeric: true,
  },
  { key: "note", label: "Note", cell: () => "-" },
];

test("a table sorts through the address and returns to the first page", () => {
  at(
    "/?offset=25&result=win",
    <Table label="Rows" columns={columns} rows={[]} rowKey={(r) => r.id} />,
  );
  const search = () => document.querySelector("output")?.textContent;
  const direction = (name: string) =>
    screen
      .getByRole("columnheader", { name: new RegExp(name) })
      .getAttribute("aria-sort");

  fireEvent.click(screen.getByRole("button", { name: "Points" }));
  expect(search()).toBe("?result=win&sort=-points");
  expect(direction("Points")).toBe("descending");
  fireEvent.click(screen.getByRole("button", { name: "Points" }));
  expect(search()).toBe("?result=win&sort=points");
  fireEvent.click(screen.getByRole("button", { name: "Name" }));
  expect(search()).toBe("?result=win&sort=name");
  expect(direction("Points")).toBeNull();
  expect(screen.queryByRole("button", { name: "Note" })).toBeNull();
});

test("a column with a value sorts the rows itself, with missing ones last", () => {
  const rows = [
    { id: "low", points: 2 },
    { id: "none", points: null },
    { id: "high", points: 10 },
    { id: "zero", points: 0 },
  ];
  at(
    "/",
    <Table
      label="Rows"
      columns={columns.map((c) => ({
        ...c,
        ...(c.key === "points" && { value: (r: Row) => r.points }),
      }))}
      rows={rows}
      rowKey={(r) => r.id}
    />,
  );
  const names = () =>
    screen.getAllByRole("rowheader").map((h) => h.textContent);
  expect(names()).toEqual(["low", "none", "high", "zero"]);
  fireEvent.click(screen.getByRole("button", { name: "Points" }));
  expect(names()).toEqual(["high", "low", "zero", "none"]);
  fireEvent.click(screen.getByRole("button", { name: "Points" }));
  expect(names()).toEqual(["zero", "low", "high", "none"]);
});

test("a table keeps zero and missing apart, and pages through the total", () => {
  const rows = Array.from({ length: 25 }, (_, i) => ({
    id: `row ${i}`,
    points: i === 0 ? 0 : null,
  }));
  at(
    "/",
    <Table
      label="Rows"
      columns={columns}
      rows={rows}
      rowKey={(r) => r.id}
      total={60}
    />,
  );
  expect(screen.getByRole("row", { name: "row 0 0 -" })).toBeTruthy();
  expect(
    screen.getByRole("row", { name: "row 1 Not recorded -" }),
  ).toBeTruthy();
  expect(screen.getByText("1–25 of 60")).toBeTruthy();
  const button = (name: string) =>
    screen.getByRole<HTMLButtonElement>("button", { name });
  expect(button("Previous").disabled).toBe(true);
  fireEvent.click(button("Next"));
  expect(document.querySelector("output")?.textContent).toBe("?offset=25");
  expect(screen.getByText("26–50 of 60")).toBeTruthy();
  fireEvent.click(button("Previous"));
  expect(document.querySelector("output")?.textContent).toBe("");
});

test("filters read and write the address", () => {
  const options = [{ value: "win", label: "Wins" }];
  at(
    "/?result=win&offset=25",
    <Filters
      filters={[
        { name: "result", label: "Result", any: "All results", options },
        { name: "other", label: "Other", any: "All", options },
      ]}
    />,
  );
  const search = () => document.querySelector("output")?.textContent;
  const result = screen.getByRole<HTMLSelectElement>("combobox", {
    name: "Result",
  });
  expect(result.value).toBe("win");
  fireEvent.change(screen.getByRole("combobox", { name: "Other" }), {
    target: { value: "win" },
  });
  expect(search()).toBe("?result=win&other=win");
  fireEvent.click(screen.getByRole("button", { name: "Clear filters" }));
  expect(search()).toBe("");
  expect(result.value).toBe("");
});

const form = (save: (v: Record<string, string>) => Promise<unknown>) =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <Form save={save} submit="Save">
        <TextField name="tag" label="Tag" hint="As in the game" />
        <TextField name="bio" label="Bio" defaultValue="Guard" />
      </Form>
    </QueryClientProvider>,
  );

test("a form puts each error where it belongs, keeps the input and recovers", async () => {
  const save = vi
    .fn()
    .mockRejectedValueOnce(
      new ApiError("validation_failed", "Not valid", [
        { field: "tag", code: "taken", message: "Already used" },
        { field: "squad", code: "x", message: "Not in this form" },
      ]),
    )
    .mockRejectedValueOnce(new ApiError("unreachable", "No server"))
    .mockResolvedValueOnce(undefined);
  form(save);
  const tag = screen.getByRole<HTMLInputElement>("textbox", { name: "Tag" });
  fireEvent.change(tag, { target: { value: "One" } });
  const submit = () =>
    fireEvent.click(screen.getByRole("button", { name: "Save" }));

  submit();
  const beside = await screen.findByText("Already used");
  expect(save).toHaveBeenCalledWith(
    { tag: "One", bio: "Guard" },
    expect.anything(),
  );
  expect(tag.getAttribute("aria-describedby")).toContain(beside.id);
  expect(document.activeElement).toBe(tag);
  expect(screen.getByRole("alert").textContent).toBe("squad: Not in this form");
  expect(tag.value).toBe("One");

  submit();
  await waitFor(() =>
    expect(screen.getByRole("alert").textContent).toBe("No server"),
  );
  expect(tag.getAttribute("aria-invalid")).toBe("false");

  submit();
  await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
});

test("a form is sent once, however often it is submitted", async () => {
  const save = vi.fn(() => new Promise(() => {}));
  form(save);
  const button = screen.getByRole("button", { name: "Save" });
  fireEvent.click(button);
  await screen.findByRole("button", { name: "Saving…" });
  fireEvent.click(button);
  expect(save).toHaveBeenCalledOnce();
});

test("a dialog is named by its title and reports being closed", () => {
  const onClose = vi.fn();
  render(
    <Dialog title="Add player" onClose={onClose}>
      Content
    </Dialog>,
  );
  const dialog = screen.getByRole<HTMLDialogElement>("dialog", {
    name: "Add player",
  });
  expect(onClose).not.toHaveBeenCalled();
  dialog.close(); // what Escape does
  expect(onClose).toHaveBeenCalledOnce();
});
