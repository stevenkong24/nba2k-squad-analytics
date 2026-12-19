import { afterEach, expect, test, vi } from "vitest";

import { api, ApiError } from "./client";

afterEach(() => vi.unstubAllGlobals());

function respond(status: number, body: string | null, type?: string) {
  const fetch = vi.fn(() =>
    Promise.resolve(
      new Response(body, {
        status,
        headers: type ? { "Content-Type": type } : {},
      }),
    ),
  );
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

const failure = (path: string) =>
  api(path).then(
    () => {
      throw new Error("the request should have failed");
    },
    (e: unknown) => {
      if (!(e instanceof ApiError)) throw e;
      return e;
    },
  );

test("sends JSON and returns the decoded body", async () => {
  const fetch = respond(201, '{"id":"1"}', "application/json");
  await expect(
    api("/squads", { method: "POST", body: { name: "A" } }),
  ).resolves.toEqual({ id: "1" });
  expect(fetch).toHaveBeenCalledWith(
    "/api/v1/squads",
    expect.objectContaining({ method: "POST", body: '{"name":"A"}' }),
  );
});

test("turns a problem response into typed field errors", async () => {
  const errors = [{ field: "name", code: "required", message: "Required" }];
  respond(
    422,
    JSON.stringify({
      type: "validation_failed",
      title: "Not valid",
      status: 422,
      request_id: "R1",
      errors,
    }),
    "application/problem+json",
  );
  expect(await failure("/squads")).toMatchObject({
    type: "validation_failed",
    message: "Not valid",
    fields: errors,
    requestId: "R1",
  });
});

test("an empty success has no body to decode", async () => {
  respond(204, null);
  await expect(api("/x", { method: "DELETE" })).resolves.toBeUndefined();
});

test("a refused connection and a proxy error page both mean unreachable", async () => {
  vi.stubGlobal("fetch", () => Promise.reject(new TypeError("failed")));
  expect((await failure("/squads")).type).toBe("unreachable");
  respond(500, "", "text/plain");
  expect((await failure("/squads")).type).toBe("unreachable");
  respond(200, "<!doctype html>", "text/html");
  expect((await failure("/squads")).type).toBe("unreachable");
});
