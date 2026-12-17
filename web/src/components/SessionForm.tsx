import { useEffect, useId, useRef, useState, type KeyboardEvent, type SyntheticEvent } from "react";

import type { Session, SessionInput } from "../api/types.gen";
import { ConfirmDialog } from "./ConfirmDialog";
import { Icon } from "./icons";

const minOptions = 2;
const maxOptions = 8;

interface OptionDraft {
  key: string;
  id?: number;
  label: string;
}

interface QuestionDraft {
  key: string;
  id?: number;
  title: string;
  description: string;
  showDescription: boolean;
  options: OptionDraft[];
}

interface PersonDraft {
  key: string;
  id?: number;
  name: string;
}

export interface SessionDraft {
  title: string;
  questions: QuestionDraft[];
  persons: PersonDraft[];
}

let lastKey = 0;
function newKey(): string {
  lastKey += 1;
  return `k${String(lastKey)}`;
}

function emptyOption(): OptionDraft {
  return { key: newKey(), label: "" };
}

function emptyQuestion(): QuestionDraft {
  return {
    key: newKey(),
    title: "",
    description: "",
    showDescription: false,
    options: [emptyOption(), emptyOption()],
  };
}

export function emptyDraft(): SessionDraft {
  return { title: "", questions: [emptyQuestion()], persons: [] };
}

export function draftFromSession(s: Session): SessionDraft {
  return {
    title: s.title,
    questions: s.questions.map((q) => ({
      key: newKey(),
      id: q.id,
      title: q.title,
      description: q.description,
      showDescription: q.description !== "",
      options: q.options.map((o) => ({ key: newKey(), id: o.id, label: o.label })),
    })),
    persons: s.persons.map((p) => ({ key: newKey(), id: p.id, name: p.name })),
  };
}

function withID<T extends object>(id: number | undefined, rest: T): T & { id?: number } {
  return id === undefined ? rest : { id, ...rest };
}

function toInput(d: SessionDraft): SessionInput {
  return {
    title: d.title,
    questions: d.questions.map((q) =>
      withID(q.id, {
        title: q.title,
        description: q.showDescription ? q.description : "",
        options: q.options.map((o) => withID(o.id, { label: o.label })),
      }),
    ),
    persons: d.persons.map((p) => withID(p.id, { name: p.name })),
  };
}

function move<T>(items: T[], from: number, to: number): T[] {
  const copy = [...items];
  const [item] = copy.splice(from, 1);
  if (item !== undefined) {
    copy.splice(to, 0, item);
  }
  return copy;
}

// After a move, keep focus on the arrow that was used, unless it is now disabled.
function arrowAfterMove(to: number, length: number, delta: -1 | 1): "up" | "down" {
  if (to === 0) return "down";
  if (to === length - 1) return "up";
  return delta < 0 ? "up" : "down";
}

function hasText(q: QuestionDraft): boolean {
  return (
    q.title.trim() !== "" ||
    q.description.trim() !== "" ||
    q.options.some((o) => o.label.trim() !== "")
  );
}

function blockSubmitOnEnter(event: KeyboardEvent) {
  if (event.key === "Enter") {
    event.preventDefault();
  }
}

const inputStyle =
  "h-11 min-w-0 rounded-lg border border-slate-300 px-3 text-base focus:border-indigo-600 focus:outline-none disabled:border-slate-200 disabled:bg-slate-100 disabled:text-slate-700";
const secondaryButton =
  "h-11 rounded-lg border border-slate-300 px-4 font-medium text-slate-700 disabled:opacity-50";

function IconButton({
  id,
  label,
  icon,
  disabled = false,
  onClick,
}: {
  id: string;
  label: string;
  icon: "up" | "down" | "remove";
  disabled?: boolean;
  onClick: () => void;
}) {
  return (
    <button
      id={id}
      type="button"
      aria-label={label}
      disabled={disabled}
      onClick={onClick}
      className="flex size-11 shrink-0 items-center justify-center rounded-lg text-slate-600 hover:bg-slate-100 disabled:text-slate-300 disabled:hover:bg-transparent"
    >
      <Icon name={icon} />
    </button>
  );
}

/** "structure": an open session, only text and persons change. "all": nothing changes. */
export type FormLock = "none" | "structure" | "all";

interface Props {
  initial: SessionDraft;
  lock?: FormLock;
  onDirtyChange?: (dirty: boolean) => void;
  claimed?: ReadonlySet<number>;
  /** Resolves to the message to show, or null when the name is free again. */
  onRelease?: (personId: number) => Promise<string | null>;
  submitLabel: string;
  busyLabel: string;
  /** Resolves to the message to show, or null when there is nothing to show. */
  onSubmit: (input: SessionInput) => Promise<string | null>;
}

export function SessionForm({
  initial,
  lock = "none",
  onDirtyChange,
  claimed = new Set(),
  onRelease,
  submitLabel,
  busyLabel,
  onSubmit,
}: Props) {
  const prefix = useId();
  const [draft, setDraft] = useState(initial);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [newName, setNewName] = useState("");
  const [nameError, setNameError] = useState<string | null>(null);
  const [removing, setRemoving] = useState<PersonDraft | null>(null);
  const [releasing, setReleasing] = useState<{ id: number; name: string } | null>(null);
  const [releaseBusy, setReleaseBusy] = useState(false);
  const [releaseError, setReleaseError] = useState<string | null>(null);
  const focusAfterRender = useRef<string | null>(null);
  const structureLocked = lock !== "none";
  const readOnly = lock === "all";
  const dirty =
    newName.trim() !== "" || JSON.stringify(toInput(draft)) !== JSON.stringify(toInput(initial));

  useEffect(() => {
    onDirtyChange?.(dirty);
  }, [dirty, onDirtyChange]);

  useEffect(() => {
    if (focusAfterRender.current !== null) {
      document.getElementById(focusAfterRender.current)?.focus();
      focusAfterRender.current = null;
    }
  });

  const id = (key: string, part: string) => `${prefix}-${key}-${part}`;

  function setQuestion(key: string, change: (q: QuestionDraft) => QuestionDraft) {
    setDraft((d) => ({ ...d, questions: d.questions.map((q) => (q.key === key ? change(q) : q)) }));
  }

  function addQuestion() {
    const q = emptyQuestion();
    setDraft((d) => ({ ...d, questions: [...d.questions, q] }));
    focusAfterRender.current = id(q.key, "title");
  }

  function moveQuestion(index: number, delta: -1 | 1) {
    const q = draft.questions[index];
    if (q === undefined) return;
    setDraft((d) => ({ ...d, questions: move(d.questions, index, index + delta) }));
    focusAfterRender.current = id(
      q.key,
      arrowAfterMove(index + delta, draft.questions.length, delta),
    );
  }

  function removeQuestion(key: string) {
    setDraft((d) => ({ ...d, questions: d.questions.filter((q) => q.key !== key) }));
    focusAfterRender.current = `${prefix}-add-question`;
  }

  function addPerson() {
    const name = newName.trim();
    if (name === "") return;
    if (draft.persons.some((p) => p.name.trim().toLowerCase() === name.toLowerCase())) {
      setNameError(`${name} is already in the list.`);
      return;
    }
    setDraft((d) => ({ ...d, persons: [...d.persons, { key: newKey(), name }] }));
    setNewName("");
    setNameError(null);
  }

  function removePerson(key: string) {
    setDraft((d) => ({ ...d, persons: d.persons.filter((x) => x.key !== key) }));
    focusAfterRender.current = `${prefix}-new-person`;
  }

  async function release(person: { id: number }) {
    if (onRelease === undefined) return;
    setReleaseBusy(true);
    setReleaseError(null);
    const message = await onRelease(person.id);
    setReleaseBusy(false);
    if (message === null) {
      setReleasing(null);
    } else {
      setReleaseError(message);
    }
  }

  async function submit(event: SyntheticEvent) {
    event.preventDefault();
    setBusy(true);
    setError(null);
    const message = await onSubmit(toInput(draft));
    if (message !== null) {
      setError(message);
    }
    setBusy(false);
  }

  return (
    <form
      onSubmit={(event) => {
        void submit(event);
      }}
      className="flex flex-col gap-6"
    >
      <fieldset disabled={readOnly} className="flex min-w-0 flex-col gap-6">
        <div className="flex flex-col gap-1.5">
          <label htmlFor={`${prefix}-title`} className="font-medium">
            Session title
          </label>
          <input
            id={`${prefix}-title`}
            required
            maxLength={120}
            value={draft.title}
            onChange={(e) => {
              setDraft((d) => ({ ...d, title: e.target.value }));
            }}
            onKeyDown={blockSubmitOnEnter}
            className={`${inputStyle} text-lg`}
          />
        </div>

        <section className="flex flex-col gap-3" aria-labelledby={`${prefix}-questions`}>
          <h2 id={`${prefix}-questions`} className="text-xl font-bold">
            Questions
          </h2>
          {lock === "structure" && (
            <p className="text-sm text-slate-600">
              The session is open, so you can fix the wording but not add, remove or reorder
              questions and options. To change them, duplicate the session.
            </p>
          )}
          {draft.questions.map((q, index) => (
            <QuestionEditor
              key={q.key}
              question={q}
              number={index + 1}
              count={draft.questions.length}
              structureLocked={structureLocked}
              readOnly={readOnly}
              id={(part) => id(q.key, part)}
              optionID={(o, part) => id(o.key, part)}
              onChange={(change) => {
                setQuestion(q.key, change);
              }}
              onMove={(delta) => {
                moveQuestion(index, delta);
              }}
              onRemove={() => {
                removeQuestion(q.key);
              }}
              focusAfterRender={(target) => {
                focusAfterRender.current = target;
              }}
            />
          ))}
          {!structureLocked && (
            <button
              id={`${prefix}-add-question`}
              type="button"
              onClick={addQuestion}
              className={`${secondaryButton} border-dashed`}
            >
              Add question
            </button>
          )}
        </section>

        <section className="flex flex-col gap-3" aria-labelledby={`${prefix}-persons`}>
          <div>
            <h2 id={`${prefix}-persons`} className="text-xl font-bold">
              Persons <span className="font-normal text-slate-500">({draft.persons.length})</span>
            </h2>
            <p className="text-sm text-slate-600">
              Everyone who takes part, you too if you play along.
              {claimed.size > 0 &&
                !readOnly &&
                " “Release” frees a chosen name and its code, for example when someone forgot the code."}
            </p>
          </div>
          {draft.persons.length > 0 && (
            <ul className="flex flex-col gap-2">
              {draft.persons.map((p, index) => (
                <li key={p.key} className="flex items-center gap-1.5">
                  <input
                    aria-label={`Person ${String(index + 1)}`}
                    required
                    maxLength={50}
                    value={p.name}
                    onChange={(e) => {
                      const name = e.target.value;
                      setDraft((d) => ({
                        ...d,
                        persons: d.persons.map((x) => (x.key === p.key ? { ...x, name } : x)),
                      }));
                    }}
                    onKeyDown={blockSubmitOnEnter}
                    className={`${inputStyle} flex-1`}
                  />
                  {!readOnly &&
                    onRelease !== undefined &&
                    p.id !== undefined &&
                    claimed.has(p.id) && (
                      <button
                        type="button"
                        aria-label={`Release ${p.name}’s name`}
                        onClick={() => {
                          if (p.id === undefined) return;
                          setReleaseError(null);
                          setReleasing({ id: p.id, name: p.name });
                        }}
                        className="h-11 shrink-0 rounded-lg border border-slate-300 px-3 text-sm font-medium text-slate-700"
                      >
                        Release
                      </button>
                    )}
                  {!readOnly && (
                    <IconButton
                      id={id(p.key, "remove")}
                      label={`Remove ${p.name.trim() === "" ? `person ${String(index + 1)}` : p.name.trim()}`}
                      icon="remove"
                      onClick={() => {
                        if (lock === "structure" && p.id !== undefined) {
                          setRemoving(p);
                        } else {
                          removePerson(p.key);
                        }
                      }}
                    />
                  )}
                </li>
              ))}
            </ul>
          )}
          {!readOnly && (
            <div className="flex flex-col gap-1.5">
              <label htmlFor={`${prefix}-new-person`} className="font-medium">
                Add a person
              </label>
              <div className="flex gap-2">
                <input
                  id={`${prefix}-new-person`}
                  maxLength={50}
                  autoComplete="off"
                  enterKeyHint="enter"
                  placeholder="Name"
                  value={newName}
                  onChange={(e) => {
                    setNewName(e.target.value);
                    setNameError(null);
                  }}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") {
                      e.preventDefault();
                      addPerson();
                    }
                  }}
                  aria-describedby={nameError === null ? undefined : `${prefix}-name-error`}
                  className={`${inputStyle} flex-1`}
                />
                <button type="button" onClick={addPerson} className={secondaryButton}>
                  Add
                </button>
              </div>
              <p
                id={`${prefix}-name-error`}
                aria-live="polite"
                className="text-sm font-medium text-red-700 empty:hidden"
              >
                {nameError}
              </p>
            </div>
          )}
        </section>
      </fieldset>

      {!readOnly && (
        <div className="sticky bottom-0 -mx-4 flex flex-col gap-2 border-t border-slate-200 bg-white/95 px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] backdrop-blur">
          {error !== null && (
            <p role="alert" className="font-medium text-red-700">
              {error}
            </p>
          )}
          <button
            type="submit"
            disabled={busy}
            className="h-12 rounded-lg bg-indigo-600 text-lg font-semibold text-white disabled:opacity-60"
          >
            {busy ? busyLabel : submitLabel}
          </button>
        </div>
      )}
      {releasing !== null && (
        <ConfirmDialog
          title={`Release ${releasing.name}’s name?`}
          confirmLabel="Release name"
          tone="primary"
          busy={releaseBusy}
          error={releaseError}
          onConfirm={() => {
            void release(releasing);
          }}
          onCancel={() => {
            setReleasing(null);
          }}
        >
          The phone that chose {releasing.name} can no longer act as {releasing.name}. The name can
          then be chosen again, for example on a new phone. Nothing {releasing.name} entered is
          deleted.
        </ConfirmDialog>
      )}
      {removing !== null && (
        <ConfirmDialog
          title={`Remove ${removing.name}?`}
          confirmLabel={`Remove ${removing.name}`}
          busy={false}
          error={null}
          onConfirm={() => {
            removePerson(removing.key);
            setRemoving(null);
          }}
          onCancel={() => {
            setRemoving(null);
          }}
        >
          When you save, {removing.name}’s answers and predictions, and everyone’s predictions about{" "}
          {removing.name}, are deleted. This cannot be undone.
        </ConfirmDialog>
      )}
    </form>
  );
}

function QuestionEditor({
  question: q,
  number,
  count,
  structureLocked,
  readOnly,
  id,
  optionID,
  onChange,
  onMove,
  onRemove,
  focusAfterRender,
}: {
  question: QuestionDraft;
  number: number;
  count: number;
  structureLocked: boolean;
  readOnly: boolean;
  id: (part: string) => string;
  optionID: (o: OptionDraft, part: string) => string;
  onChange: (change: (q: QuestionDraft) => QuestionDraft) => void;
  onMove: (delta: -1 | 1) => void;
  onRemove: () => void;
  focusAfterRender: (id: string) => void;
}) {
  const [confirmingRemoval, setConfirmingRemoval] = useState(false);
  const n = String(number);

  function setOptions(change: (options: OptionDraft[]) => OptionDraft[]) {
    onChange((x) => ({ ...x, options: change(x.options) }));
  }

  function addOption() {
    const o = emptyOption();
    setOptions((options) => [...options, o]);
    focusAfterRender(optionID(o, "label"));
  }

  function moveOption(index: number, delta: -1 | 1) {
    const o = q.options[index];
    if (o === undefined) return;
    setOptions((options) => move(options, index, index + delta));
    focusAfterRender(optionID(o, arrowAfterMove(index + delta, q.options.length, delta)));
  }

  function nextOption(index: number) {
    const next = q.options[index + 1];
    if (next !== undefined) {
      document.getElementById(optionID(next, "label"))?.focus();
    } else if (q.options.length < maxOptions) {
      addOption();
    }
  }

  return (
    <div
      role="group"
      aria-labelledby={id("heading")}
      className="flex flex-col gap-3 rounded-xl border border-slate-200 bg-slate-50 p-3"
    >
      <div className="flex min-h-11 items-center justify-between gap-2">
        <h3 id={id("heading")} className="font-semibold text-slate-700">
          Question {n}
        </h3>
        {structureLocked ? null : confirmingRemoval ? (
          <div className="flex items-center gap-2">
            <span className="text-sm text-slate-700">Remove it?</span>
            <button
              type="button"
              onClick={() => {
                setConfirmingRemoval(false);
                focusAfterRender(id("remove"));
              }}
              className="h-11 rounded-lg px-3 font-medium text-slate-700"
            >
              Keep
            </button>
            <button
              type="button"
              onClick={onRemove}
              className="h-11 rounded-lg bg-red-600 px-3 font-medium text-white"
            >
              Remove
            </button>
          </div>
        ) : (
          <div className="flex">
            <IconButton
              id={id("up")}
              label="Move question up"
              icon="up"
              disabled={number === 1}
              onClick={() => {
                onMove(-1);
              }}
            />
            <IconButton
              id={id("down")}
              label="Move question down"
              icon="down"
              disabled={number === count}
              onClick={() => {
                onMove(1);
              }}
            />
            <IconButton
              id={id("remove")}
              label="Remove question"
              icon="remove"
              disabled={count === 1}
              onClick={() => {
                if (hasText(q)) {
                  setConfirmingRemoval(true);
                } else {
                  onRemove();
                }
              }}
            />
          </div>
        )}
      </div>

      <div className="flex flex-col gap-1.5">
        <label htmlFor={id("title")} className="font-medium">
          Title
        </label>
        <input
          id={id("title")}
          required
          maxLength={200}
          value={q.title}
          onChange={(e) => {
            const title = e.target.value;
            onChange((x) => ({ ...x, title }));
          }}
          onKeyDown={blockSubmitOnEnter}
          className={`${inputStyle} bg-white`}
        />
      </div>

      {q.showDescription ? (
        <div className="flex flex-col gap-1.5">
          <label htmlFor={id("description")} className="font-medium">
            Description
          </label>
          <textarea
            id={id("description")}
            rows={3}
            maxLength={5000}
            value={q.description}
            onChange={(e) => {
              const description = e.target.value;
              onChange((x) => ({ ...x, description }));
            }}
            aria-describedby={id("description-hint")}
            className="min-h-24 rounded-lg border border-slate-300 bg-white px-3 py-2 text-base focus:border-indigo-600 focus:outline-none"
          />
          <p id={id("description-hint")} className="text-sm text-slate-600">
            Optional. Markdown works. Participants can expand it on their phone.
          </p>
        </div>
      ) : (
        !readOnly && (
          <button
            type="button"
            onClick={() => {
              onChange((x) => ({ ...x, showDescription: true }));
              focusAfterRender(id("description"));
            }}
            className="self-start py-2 font-medium text-indigo-700"
          >
            Add description
          </button>
        )
      )}

      <div className="flex flex-col gap-2">
        <p className="font-medium" id={id("options")}>
          Options{" "}
          <span className="text-sm font-normal text-slate-500">
            {structureLocked
              ? "(shown in this order)"
              : `(${String(minOptions)}–${String(maxOptions)}, shown in this order)`}
          </span>
        </p>
        <ol className="flex flex-col gap-2" aria-labelledby={id("options")}>
          {q.options.map((o, index) => {
            const label = `Option ${String(index + 1)}`;
            return (
              <li key={o.key} className="flex items-center gap-0.5">
                <input
                  id={optionID(o, "label")}
                  aria-label={label}
                  placeholder={label}
                  required
                  maxLength={80}
                  enterKeyHint="next"
                  value={o.label}
                  onChange={(e) => {
                    const value = e.target.value;
                    setOptions((options) =>
                      options.map((x) => (x.key === o.key ? { ...x, label: value } : x)),
                    );
                  }}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") {
                      e.preventDefault();
                      nextOption(index);
                    }
                  }}
                  className={`${inputStyle} mr-1 flex-1 bg-white`}
                />
                {!structureLocked && (
                  <>
                    <IconButton
                      id={optionID(o, "up")}
                      label={`Move option ${String(index + 1)} up`}
                      icon="up"
                      disabled={index === 0}
                      onClick={() => {
                        moveOption(index, -1);
                      }}
                    />
                    <IconButton
                      id={optionID(o, "down")}
                      label={`Move option ${String(index + 1)} down`}
                      icon="down"
                      disabled={index === q.options.length - 1}
                      onClick={() => {
                        moveOption(index, 1);
                      }}
                    />
                    <IconButton
                      id={optionID(o, "remove")}
                      label={`Remove option ${String(index + 1)}`}
                      icon="remove"
                      disabled={q.options.length <= minOptions}
                      onClick={() => {
                        setOptions((options) => options.filter((x) => x.key !== o.key));
                        focusAfterRender(id("add-option"));
                      }}
                    />
                  </>
                )}
              </li>
            );
          })}
        </ol>
        {!structureLocked && (
          <button
            id={id("add-option")}
            type="button"
            disabled={q.options.length >= maxOptions}
            onClick={addOption}
            className={`${secondaryButton} self-start border-dashed bg-white`}
          >
            {q.options.length >= maxOptions
              ? `${String(maxOptions)} options at most`
              : "Add option"}
          </button>
        )}
      </div>
    </div>
  );
}
