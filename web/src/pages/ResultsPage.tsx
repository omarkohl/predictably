import { useEffect, useId, useState, type KeyboardEvent } from "react";
import { Link, useLocation, useNavigate, useSearchParams } from "react-router";

import { getResults } from "../api/client";
import type { MyResults, ParticipantSession, Results, ScoredCall } from "../api/types.gen";
import { ParticipantFrame } from "../components/ParticipantFrame";
import { GroupTab } from "./GroupTab";
import { PeopleTab } from "./PeopleTab";
import { PersonPage } from "./PersonPage";
import { percent, rankText, scaleMax, score, verdict } from "../domain/results";

type Load = { kind: "loading" } | { kind: "failed" } | { kind: "ready"; results: Results };

const tabs = [
  { id: "me", label: "Me" },
  { id: "group", label: "Group" },
  { id: "people", label: "People" },
] as const;

type Tab = (typeof tabs)[number]["id"];

// Tab and person live in the URL, so the browser's back button leaves a
// person page for the tab it was opened from.
function useResultsLocation() {
  const [params, setParams] = useSearchParams();
  const location = useLocation();
  const navigate = useNavigate();
  const tab = tabs.find((t) => t.id === params.get("tab"))?.id ?? "me";
  const person = Number(params.get("person") ?? "") || undefined;
  const from: unknown = (location.state as { from?: unknown } | null)?.from;
  const opener = tabs.find((t) => t.id === from);
  return {
    tab,
    person,
    opener: opener ?? tabs[2],
    setTab: (t: Tab) => {
      setParams(t === "me" ? {} : { tab: t }, { replace: true });
    },
    back: () => {
      if (opener) void navigate(-1);
      else void navigate({ search: "?tab=people" }, { replace: true });
    },
  };
}

export function ResultsPage({ session }: { session: ParticipantSession }) {
  const [load, setLoad] = useState<Load>({ kind: "loading" });
  const [attempt, setAttempt] = useState(0);
  const { tab, person, opener, setTab, back } = useResultsLocation();
  const ids = useId();

  useEffect(() => {
    let current = true;
    getResults(session.code).then(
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
  }, [session.code, attempt]);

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
    <ParticipantFrame title={`Results · ${session.title}`}>
      <p className="-mt-2 break-words text-slate-600">{session.title}</p>
      {person === undefined && (
        <div
          role="tablist"
          aria-label="Results"
          className="sticky top-0 z-10 -mx-4 grid grid-cols-3 gap-1 border-b border-slate-200 bg-white px-4 pt-2"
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
          code={session.code}
          personId={person}
          results={load.results}
          meId={session.meId}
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
            {load.kind === "ready" && t.id === "me" && (
              <MeTab results={load.results} session={session} />
            )}
            {load.kind === "ready" && t.id === "group" && (
              <GroupTab results={load.results} meId={session.meId} />
            )}
            {load.kind === "ready" && t.id === "people" && (
              <PeopleTab results={load.results} meId={session.meId} />
            )}
          </div>
        ))}
    </ParticipantFrame>
  );
}

function MeTab({ results, session }: { results: Results; session: ParticipantSession }) {
  const me = results.me;
  if (me.personId === 0) {
    return (
      <p className="text-slate-700">
        You did not take part from this phone, so there is no score for you here.
      </p>
    );
  }
  if (!me.scored) {
    return (
      <>
        <div className="flex flex-col gap-3 rounded-2xl bg-slate-100 p-5">
          <p className="text-2xl font-bold">No score for you</p>
          <p className="text-slate-700">
            {session.predictionsLocked
              ? "There was nobody for you to predict, so you have no score and are not ranked."
              : "You did not lock your predictions, so you have no score and are not ranked."}
          </p>
          {session.answersLocked && (
            <p className="text-slate-700">
              The others were still scored on how they predicted you.
            </p>
          )}
        </div>
        <AllMyPredictions personId={me.personId} />
      </>
    );
  }
  return (
    <>
      <ScoreCard me={me} results={results} />
      <AllMyPredictions personId={me.personId} />
      <Explanation reference={results.reference} />
      <Calls title="Best calls" tone="good" calls={me.bestCalls} />
      <Calls title="Biggest misses" tone="bad" calls={me.biggestMisses} />
    </>
  );
}

function AllMyPredictions({ personId }: { personId: number }) {
  return (
    <Link
      to={{ search: `?person=${String(personId)}` }}
      state={{ from: "me" }}
      className="flex h-12 items-center justify-center rounded-lg border border-indigo-600 font-semibold text-indigo-700"
    >
      All my predictions
    </Link>
  );
}

function ScoreCard({ me, results }: { me: MyResults; results: Results }) {
  const v = verdict(me.score, results.reference);
  const max = scaleMax(me.score, results.reference);
  const at = (n: number) => `${String(Math.min(100, (n / max) * 100))}%`;
  return (
    <section
      aria-label="Your score"
      className="flex flex-col gap-4 rounded-2xl bg-indigo-600 p-5 text-white"
    >
      <div className="flex items-end justify-between gap-3">
        <div>
          <p className="text-sm font-medium text-indigo-100">Your score, {me.name}</p>
          <p className="text-6xl font-bold tracking-tight tabular-nums">{score(me.score)}</p>
        </div>
        <p className="rounded-full bg-white px-3 py-1 text-base font-bold text-indigo-700">
          {rankText(
            me.rank,
            results.ranking.map((r) => r.rank),
          )}
        </p>
      </div>
      <div aria-hidden="true" className="relative mt-5 mb-6 h-2 rounded-full bg-indigo-400">
        <span
          className="absolute -top-6 -translate-x-1/2 text-xs font-bold whitespace-nowrap"
          style={{ left: at(me.score) }}
        >
          You
        </span>
        <span
          className="absolute -top-1 size-4 -translate-x-1/2 rounded-full border-2 border-indigo-600 bg-white"
          style={{ left: at(me.score) }}
        />
        <span
          className="absolute -top-1.5 h-5 w-1 -translate-x-1/2 rounded bg-indigo-100"
          style={{ left: at(results.reference) }}
        />
        <span
          className="absolute top-4 -translate-x-1/2 text-xs whitespace-nowrap text-indigo-100"
          style={{ left: at(results.reference) }}
        >
          No idea
        </span>
        <span className="absolute top-4 left-0 text-xs text-indigo-200">0</span>
        <span className="absolute top-4 right-0 text-xs text-indigo-200">{score(max)}</span>
      </div>
      <p className="text-lg font-semibold">
        {v.kind === "better" &&
          `${v.by} better than a “no idea” guess (${score(results.reference)}). Well done!`}
        {v.kind === "worse" &&
          `${v.by} worse than a “no idea” guess (${score(results.reference)}). Bold guesses that miss cost the most.`}
        {v.kind === "same" &&
          `That is the same as a “no idea” guess (${score(results.reference)}).`}
      </p>
    </section>
  );
}

function Explanation({ reference }: { reference: number }) {
  return (
    <section aria-label="What the score means" className="flex flex-col gap-2 text-slate-700">
      <h2 className="text-lg font-bold text-slate-900">What the score means</h2>
      <p>
        Each of your predictions gets a score from 0 to 2: 0 if you gave the real answer 100%, 2 if
        you gave a wrong answer 100%. Your score is the mean of them all.{" "}
        <strong>Lower is better.</strong>
      </p>
      <p>
        A “no idea” guess gives every option the same chance. Here it scores {score(reference)}, so
        anything below that means you know the group better than chance.
      </p>
    </section>
  );
}

function Calls({
  title,
  tone,
  calls,
}: {
  title: string;
  tone: "good" | "bad";
  calls: readonly ScoredCall[];
}) {
  const id = useId();
  if (calls.length === 0) return null;
  return (
    <section className="flex flex-col gap-2">
      <h2 id={id} className="text-lg font-bold">
        {title}
      </h2>
      <ul aria-labelledby={id} className="flex flex-col gap-2">
        {calls.map((c, i) => (
          <li
            key={i}
            className={`flex items-center justify-between gap-3 rounded-xl border-l-4 bg-slate-50 p-3 ${
              tone === "good" ? "border-emerald-500" : "border-rose-500"
            }`}
          >
            <div className="min-w-0">
              <p className="font-semibold break-words">
                {c.targetName} · {c.questionTitle}
              </p>
              <p className="text-sm break-words text-slate-600">
                Answered {c.answer}: you gave it {percent(c.probability)}
              </p>
            </div>
            <span className="shrink-0 text-lg font-bold tabular-nums">{score(c.score)}</span>
          </li>
        ))}
      </ul>
    </section>
  );
}
