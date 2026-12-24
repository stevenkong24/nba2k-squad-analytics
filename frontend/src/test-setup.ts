import { cleanup, configure } from "@testing-library/react";
import { afterEach } from "vitest";

afterEach(cleanup);

// The standard second is too short for the larger pages when every file runs at once.
configure({ asyncUtilTimeout: 4000 });

// jsdom has no modal dialogs. The browser tests cover the real ones.
HTMLDialogElement.prototype.showModal = function () {
  this.open = true;
};
HTMLDialogElement.prototype.close = function () {
  this.open = false;
  this.dispatchEvent(new Event("close"));
};
