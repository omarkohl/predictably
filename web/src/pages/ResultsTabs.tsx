import { useEffect, useId, useState, type KeyboardEvent, type ReactNode } from "react";
import { useLocation, useNavigate, useSearchParams } from "react-router";

import type { PersonResults, Results } from "../api/types.gen";
import { GroupTab } from "./GroupTab";
import { PeopleTab } from "./PeopleTab";
import { PersonPage } from "./PersonPage";

type Load = { kind: "loading" } | { kind: "failed" } | { kind: "ready"; results: Results };

const allTabs = [
  { id: "me", label: "Me" },
  { id: "group", label: "Group" },
  { id: "people", label: "People" },
] as const;

type Tab = (typeof allTabs)[number];

const withoutMe = [allTabs[1], allTabs[2]] as const;

// Tab and person live in the URL, so the browser's back button leaves a
// person page for the tab it was opened from.
function useResultsLocation(tabs: readonly [Tab, ...Tab[]]) {
  const [params, setParams] = useSearchParams();
  const location = useLocation();
  const navigate = useNavigate();
  const first = tabs[0];
  const tab = tabs.find((t) => t.id === params.get("tab"))?.id ?? first.id;
  const person = Number(params.get("person") ?? "") || undefined;
  const from: unknown = (location.state as { from?: unknown } | null)?.from;
  const opener = tabs.find((t) => t.id === from);
  return {
    tab,
    person,
    opener: opener ?? allTabs[2],
    setTab: (t: Tab["id"]) => {
      setParams(t === first.id ? {} : { tab: t }, { replace: true });
    },
    back: () => {
      if (opener) void navigate(-1);
      else void navigate({ search: "?tab=people" }, { replace: true });
    },
  };
}

export function ResultsTabs({
  loadResults,
  loadPerson,
  meId,
  me,
}: {
  loadResults: () => Promise<Results>;
  loadPerson: (personId: number) => Promise<PersonResults>;
  meId?: number | undefined;
  me?: (results: Results) => ReactNode;
}) {
  const tabs = me === undefined ? withoutMe : allTabs;
  const [load, setLoad] = useState<Load>({ kind: "loading" });
  const [attempt, setAttempt] = useState(0);
  const { tab, person, opener, setTab, back } = useResultsLocation(tabs);
  const ids = useId();

  useEffect(() => {
    let current = true;
    loadResults().then(
      (results) => {
        if (current) setLoad({ kind: "ready", results });
      },
      () => {
        if (current) setLoad({ kind: "failed" });
      },
    );
    return () => {
      current = false;
    };
  }, [loadResults, attempt]);

  const moveFocus = (e: KeyboardEvent) => {
    const i = tabs.findIndex((t) => t.id === tab);
    const next = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: tabs.length - 1 }[e.key];
    if (next === undefined) return;
    e.preventDefault();
    const t = tabs[(next + tabs.length) % tabs.length] ?? tabs[0];
    setTab(t.id);
    document.getElementById(`${ids}-${t.id}-tab`)?.focus();
  };

  return (
    <>
      {person === undefined && (
        <div
          role="tablist"
          aria-label="Results"
          style={{ gridTemplateColumns: `repeat(${String(tabs.length)}, minmax(0, 1fr))` }}
          className="sticky top-0 z-10 -mx-4 grid gap-1 border-b border-slate-200 bg-white px-4 pt-2"
        >
          {tabs.map((t) => (
            <button
              key={t.id}
              id={`${ids}-${t.id}-tab`}
              type="button"
              role="tab"
              aria-selected={tab === t.id}
              aria-controls={`${ids}-${t.id}`}
              tabIndex={tab === t.id ? 0 : -1}
              onKeyDown={moveFocus}
              onClick={() => {
                setTab(t.id);
              }}
              className={`h-12 border-b-4 text-base font-semibold ${
                tab === t.id
                  ? "border-indigo-600 text-indigo-700"
                  : "border-transparent text-slate-500"
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>
      )}
      {load.kind === "loading" && <p className="text-slate-600">Loading the results…</p>}
      {load.kind === "failed" && (
        <>
          <p role="alert" className="font-medium text-red-700">
            Could not load the results. Check your connection.
          </p>
          <button
            type="button"
            onClick={() => {
              setAttempt((n) => n + 1);
            }}
            className="h-12 rounded-lg border border-slate-300 font-semibold text-slate-700"
          >
            Try again
          </button>
        </>
      )}
      {person !== undefined && load.kind === "ready" && (
        <PersonPage
          key={person}
          load={loadPerson}
          personId={person}
          results={load.results}
          meId={meId}
          backLabel={`Back to ${opener.label}`}
          onBack={back}
        />
      )}
      {person === undefined &&
        tabs.map((t) => (
          <div
            key={t.id}
            role="tabpanel"
            id={`${ids}-${t.id}`}
            aria-labelledby={`${ids}-${t.id}-tab`}
            hidden={tab !== t.id}
            className="flex flex-col gap-5"
          >
            {load.kind === "ready" && t.id === "me" && me?.(load.results)}
            {load.kind === "ready" && t.id === "group" && (
              <GroupTab results={load.results} meId={meId} />
            )}
            {load.kind === "ready" && t.id === "people" && (
              <PeopleTab results={load.results} meId={meId} />
            )}
          </div>
        ))}
    </>
  );
}
