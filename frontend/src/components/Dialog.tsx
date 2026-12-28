import { useId, useLayoutEffect, useRef, type ReactNode } from "react";

/** A modal dialog, open for as long as it is rendered. The browser traps focus, and Escape calls onClose. */
export function Dialog({
  title,
  onClose,
  wide = false,
  children,
}: {
  title: string;
  onClose: () => void;
  /** Room for a picture beside the controls. */
  wide?: boolean;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const heading = useId();
  // A layout effect closes the dialog before React removes it, which returns focus to the button that opened it.
  useLayoutEffect(() => {
    const dialog = ref.current;
    dialog?.showModal();
    return () => dialog?.close();
  }, []);
  return (
    <dialog
      ref={ref}
      aria-labelledby={heading}
      // React's development mode closes and reopens the dialog once; only a real close counts.
      onClose={(e) => {
        if (!e.currentTarget.open) onClose();
      }}
      className={`m-auto ${wide ? "w-[min(72rem,calc(100vw-2rem))]" : "w-[min(30rem,calc(100vw-2rem))]"} rounded-control border border-control bg-panel p-5 text-ink transition-transform duration-200 ease-out backdrop:bg-ground/80 starting:open:translate-y-3`}
    >
      <h2 id={heading} className="text-title">
        {title}
      </h2>
      {children}
    </dialog>
  );
}
