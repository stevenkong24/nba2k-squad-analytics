import { useQuery } from "@tanstack/react-query";
import { useOutletContext } from "react-router";

import { api, ApiError, type Squad } from "../../api/client";
import { Button } from "../../components/Button";
import { Dialog } from "../../components/Dialog";
import { Form } from "../../components/Form";
import { Failure, Loading } from "../../components/states";

/** Shows the exact message for a session, and posts it when asked. */
export function DiscordRecap({
  sessionId,
  onClose,
  onDone,
}: {
  sessionId: string;
  onClose: () => void;
  onDone: () => void;
}) {
  const squad = useOutletContext<Squad>();
  const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const path = `/squads/${squad.id}/analytics/sessions/${sessionId}/recap?${new URLSearchParams({ tz })}`;
  const recap = useQuery({
    queryKey: ["recap", path],
    queryFn: ({ signal }) =>
      api<{ text: string; ready: boolean }>(path, { signal }),
    gcTime: 0, // always the newest numbers
  });
  return (
    <Dialog title="Post to Discord" onClose={onClose}>
      {!recap.data ? (
        recap.error ? (
          <Failure error={recap.error} onRetry={() => void recap.refetch()} />
        ) : (
          <Loading what="the recap" />
        )
      ) : (
        <>
          <pre
            aria-label="Message"
            className="mt-3 rounded-control border border-line bg-ground p-2 text-note whitespace-pre-wrap"
          >
            {recap.data.text}
          </pre>
          {recap.data.ready ? (
            <Form
              submit="Post"
              working="Posting…"
              onCancel={onClose}
              save={async () => {
                try {
                  await api(path, {
                    method: "POST",
                    body: { text: recap.data.text },
                  });
                } catch (error) {
                  if (
                    error instanceof ApiError &&
                    error.type === "revision_conflict"
                  )
                    await recap.refetch();
                  throw error;
                }
                onDone();
              }}
            >
              <p className="text-quiet">
                Everybody in the channel will see this.
              </p>
            </Form>
          ) : (
            <div className="mt-4 grid gap-4">
              <p>
                No channel is set up yet. In Discord, open the channel's
                settings, then Integrations and Webhooks, and copy a webhook's
                link. Put it in the file .env as DISCORD_WEBHOOK_URL and start
                the API again. Keep the link secret: whoever has it can post.
              </p>
              <div>
                <Button onClick={onClose}>Close</Button>
              </div>
            </div>
          )}
        </>
      )}
    </Dialog>
  );
}
