import { useEffect, useId, useRef, type ReactNode } from "react";

interface Props {
  title: string;
  children: ReactNode;
  confirmLabel: string;
  tone?: "danger" | "primary";
  busy: boolean;
  error: string | null;
  onConfirm: () => void;
  onCancel: () => void;
}

export function ConfirmDialog({
  title,
  children,
  confirmLabel,
  tone = "danger",
  busy,
  error,
  onConfirm,
  onCancel,
}: Props) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();

  useEffect(() => {
    ref.current?.showModal();
  }, []);

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      onClose={onCancel}
      className="m-auto w-[calc(100%-2rem)] max-w-sm rounded-2xl p-5 text-slate-900 shadow-xl backdrop:bg-slate-900/50"
    >
      <h2 id={titleId} className="text-xl font-bold break-words">
        {title}
      </h2>
      <div className="mt-2 text-slate-700">{children}</div>
      {error !== null && (
        <p role="alert" className="mt-3 font-medium text-red-700">
          {error}
        </p>
      )}
      <div className="mt-5 flex flex-col-reverse gap-2">
        <button
          type="button"
          onClick={() => ref.current?.close()}
          className="h-12 rounded-lg border border-slate-300 font-semibold text-slate-700"
        >
          Cancel
        </button>
        <button
          type="button"
          disabled={busy}
          onClick={onConfirm}
          className={`h-12 rounded-lg font-semibold text-white disabled:opacity-60 ${tone === "danger" ? "bg-red-600" : "bg-indigo-600"}`}
        >
          {confirmLabel}
        </button>
      </div>
    </dialog>
  );
}
