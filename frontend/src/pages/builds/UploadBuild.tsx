import { useOutletContext } from "react-router";

import type { Squad } from "../../api/client";
import { ImageForm } from "../import/ImageForm";

export function UploadBuild() {
  const squad = useOutletContext<Squad>();
  return (
    <div className="py-6">
      <title>Add build from screenshot – NBA 2K Squad Analytics</title>
      <h1 className="text-title">Add build from screenshot</h1>
      <p className="mt-2 max-w-prose text-quiet">
        Use your Attribute Upgrades screen, or the first page of a teammate's 2K
        Card, at 1920 × 1080. The screenshot is read on this computer, and you
        check every value before the build is added.
      </p>
      <ImageForm
        kind="build"
        label="Screenshots of one build"
        cancel={`/squads/${squad.id}/builds?view=list`}
      />
    </div>
  );
}
