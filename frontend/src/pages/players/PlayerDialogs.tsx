import { useRef } from "react";

import { api, type Player } from "../../api/client";
import { Dialog } from "../../components/Dialog";
import { Form, TextField } from "../../components/Form";

export const currentTag = (player: Player) =>
  player.gamertags.find((g) => g.is_current)?.gamertag;

export const join = (squadId: string, playerId: string) =>
  api(`/squads/${squadId}/members`, {
    method: "POST",
    body: { player_id: playerId },
  });

type Props = {
  onClose: () => void;
  /** Runs after each saved step, even when a later step fails. */
  onSaved: (message: string) => Promise<unknown>;
};

const tagHint = "Exactly as it appears in the game's box score";

export function AddPlayer({
  squadId,
  onClose,
  onSaved,
}: Props & { squadId: string }) {
  // Saving takes two requests. If only the second fails, trying again must not create the player twice.
  const created = useRef<Player>(undefined);
  return (
    <Dialog title="Add player" onClose={onClose}>
      <Form
        submit="Add player"
        onCancel={onClose}
        save={async (values) => {
          created.current ??= await api<Player>("/players", {
            method: "POST",
            body: values,
          });
          const player = created.current;
          try {
            await join(squadId, player.id);
          } catch (error) {
            await onSaved("");
            throw error;
          }
          await onSaved(`${player.display_name} joined the squad.`);
          onClose();
        }}
      >
        <TextField name="display_name" label="Name" />
        <TextField
          name="gamertag"
          label="Gamertag"
          hint={tagHint}
          spellCheck={false}
          autoCapitalize="off"
        />
        <TextField name="bio" label="Notes (optional)" />
      </Form>
    </Dialog>
  );
}

export function EditPlayer({
  player,
  onClose,
  onSaved,
}: Props & { player: Player }) {
  const former = player.gamertags.filter((g) => !g.is_current);
  return (
    <Dialog title={`Edit ${player.display_name}`} onClose={onClose}>
      <Form
        submit="Save changes"
        onCancel={onClose}
        save={async ({ gamertag = "", display_name, bio }) => {
          // The gamertag goes first, because it is the part that another player can already have.
          if (gamertag.trim() !== currentTag(player))
            await api(`/players/${player.id}/gamertags`, {
              method: "POST",
              body: { gamertag },
            });
          try {
            await api(`/players/${player.id}`, {
              method: "PATCH",
              body: { display_name, bio },
            });
          } catch (error) {
            await onSaved("");
            throw error;
          }
          await onSaved("Changes saved.");
          onClose();
        }}
      >
        <TextField
          name="display_name"
          label="Name"
          defaultValue={player.display_name}
        />
        <TextField
          name="gamertag"
          label="Gamertag"
          hint={`${tagHint}. The old one still matches earlier screenshots.`}
          defaultValue={currentTag(player)}
          spellCheck={false}
          autoCapitalize="off"
        />
        {former.length > 0 && (
          <p className="text-note text-quiet">
            Former gamertags: {former.map((g) => g.gamertag).join(", ")}
          </p>
        )}
        <TextField
          name="bio"
          label="Notes (optional)"
          defaultValue={player.bio ?? ""}
        />
      </Form>
    </Dialog>
  );
}
