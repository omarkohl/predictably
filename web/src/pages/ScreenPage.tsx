import { QRCodeSVG } from "qrcode.react";
import { useEffect, useId, useState } from "react";
import { useParams } from "react-router";

import { getResults, getScreen, RefusedError } from "../api/client";
import type { QuestionResult, Results, Screen, ScreenPerson } from "../api/types.gen";
import { extremes, names, rankingRows, score, screenPages } from "../domain/results";

const pollMs = 2500;

type Load =
  | { kind: "loading" }
  | { kind: "not-found" }
  | { kind: "failed" }
  | { kind: "ready"; screen: Screen };

export function ScreenPage() {
  const { code = "" } = useParams();
  const [load, setLoad] = useState<Load>({ kind: "loading" });

  useEffect(() => {
    let current = true;
    let busy = false;
    const refresh = () => {
      if (busy) return;
      busy = true;
      getScreen(code)
        .then(
          (screen) => {
            if (current) setLoad({ kind: "ready", screen });
          },
          (err: unknown) => {
            if (!current) return;
            if (err instanceof RefusedError && err.status === 404) setLoad({ kind: "not-found" });
            else setLoad((l) => (l.kind === "ready" ? l : { kind: "failed" }));
          },
        )
        .finally(() => {
          busy = false;
        });
    };
    refresh();
    const timer = setInterval(refresh, pollMs);
    return () => {
      current = false;
      clearInterval(timer);
    };
  }, [code]);

  return (
    <main className="flex min-h-dvh flex-col bg-white px-4 py-6 text-slate-950 sm:px-[4vw] sm:py-[4vh]">
      <title>{`${load.kind === "ready" ? load.screen.title : "Beamer view"} · Predictably`}</title>
      {load.kind === "loading" && <p className="text-2xl text-slate-600">Loading…</p>}
      {load.kind === "not-found" && (
        <p className="text-4xl font-bold">
          There is no session with the code <span className="font-mono">{code}</span>.
        </p>
      )}
      {load.kind === "failed" && (
        <p role="alert" className="text-3xl font-bold text-red-700">
          Could not reach the server. Trying again…
        </p>
      )}
      {load.kind === "ready" &&
        (load.screen.state === "revealed" ? (
          <Revealed code={code} title={load.screen.title} />
        ) : (
          <Waiting screen={load.screen} />
        ))}
    </main>
  );
}

function Waiting({ screen }: { screen: Screen }) {
  const link = `${window.location.origin}/${screen.code}`;
  return (
    <div className="grid flex-1 gap-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)] lg:gap-[4vw]">
      <div className="flex flex-col gap-6">
        <h1 className="text-4xl font-bold tracking-tight break-words lg:text-[clamp(2.5rem,min(4.5vw,7vh),6rem)] lg:leading-tight">
          {screen.title}
        </h1>
        <div
          role="img"
          aria-label={`QR code for ${link}`}
          className="aspect-square w-full max-w-[min(100%,38vh)] self-center lg:self-start"
        >
          <QRCodeSVG
            value={link}
            size={512}
            marginSize={2}
            level="M"
            aria-hidden="true"
            className="h-full w-full"
          />
        </div>
        <div className="flex flex-col gap-1">
          <p className="text-xl text-slate-700 lg:text-[clamp(1.25rem,1.6vw,2.25rem)]">
            Scan the code, or go to{" "}
            <span className="font-semibold text-slate-950">{window.location.host}</span> and enter
          </p>
          <p className="font-mono text-6xl font-bold tracking-wider text-indigo-700 lg:text-[clamp(3.5rem,min(7vw,11vh),9rem)]">
            {screen.code}
          </p>
        </div>
      </div>
      {screen.state === "draft" ? (
        <p className="text-3xl text-slate-700 lg:self-center lg:text-[clamp(2rem,3vw,4rem)]">
          The session opens soon.
        </p>
      ) : (
        <WhoIsDone persons={screen.persons} />
      )}
    </div>
  );
}

function WhoIsDone({ persons }: { persons: readonly ScreenPerson[] }) {
  const id = useId();
  const answered = persons.filter((p) => p.answered).length;
  const predicted = persons.filter((p) => p.predicted).length;
  return (
    <section className="flex flex-col gap-4">
      <h2 id={id} className="text-3xl font-bold lg:text-[clamp(2rem,2.6vw,3.5rem)]">
        Who is done
      </h2>
      <p className="flex flex-wrap gap-x-8 gap-y-2 text-xl text-slate-700 lg:text-[clamp(1.25rem,1.5vw,2rem)]">
        <span className="flex items-center gap-2">
          <Mark done tone="answered" />
          {answered} of {persons.length} answered
        </span>
        <span className="flex items-center gap-2">
          <Mark done tone="predicted" />
          {predicted} of {persons.length} predicted
        </span>
      </p>
      <ul
        aria-labelledby={id}
        className={`columns-1 gap-8 text-2xl sm:columns-2 lg:columns-3 ${
          persons.length > 20
            ? "lg:text-[clamp(1rem,min(1.4vw,2.8vh),2rem)] [&>li]:py-1"
            : "lg:text-[clamp(1.25rem,min(1.7vw,3.2vh),2.5rem)] [&>li]:py-2"
        }`}
      >
        {persons.map((p) => (
          <li
            key={p.name}
            className="flex break-inside-avoid items-center justify-between gap-3 border-b border-slate-200"
          >
            <span className="min-w-0 truncate font-semibold">{p.name}</span>
            <span className="flex shrink-0 gap-2">
              <Mark done={p.answered} tone="answered" />
              <span className="sr-only">{p.answered ? "answered" : "not answered yet"}</span>
              <Mark done={p.predicted} tone="predicted" />
              <span className="sr-only">{p.predicted ? "predicted" : "not predicted yet"}</span>
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

function Mark({ done, tone }: { done: boolean; tone: "answered" | "predicted" }) {
  const filled = tone === "answered" ? "bg-indigo-600" : "bg-emerald-600";
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 24 24"
      className={`size-[1.3em] rounded-full ${done ? `${filled} text-white` : "border-4 border-slate-300 text-transparent"}`}
    >
      {done && (
        <path
          d="M6 12.5l4 4 8-9"
          fill="none"
          stroke="currentColor"
          strokeWidth="3"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      )}
    </svg>
  );
}

function Revealed({ code, title }: { code: string; title: string }) {
  const [results, setResults] = useState<Results | null>(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const [index, setIndex] = useState(0);
  const pages = results === null ? [] : screenPages(results);
  const last = pages.length - 1;

  useEffect(() => {
    let current = true;
    getResults(code).then(
      (r) => {
        if (current) setResults(r);
      },
      () => {
        if (current) setFailed(true);
      },
    );
    return () => {
      current = false;
    };
  }, [code, attempt]);

  useEffect(() => {
    if (!failed) return;
    const timer = setTimeout(() => {
      setFailed(false);
      setAttempt((n) => n + 1);
    }, pollMs);
    return () => {
      clearTimeout(timer);
    };
  }, [failed]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.altKey || e.ctrlKey || e.metaKey) return;
      const step = {
        ArrowRight: 1,
        ArrowDown: 1,
        PageDown: 1,
        " ": 1,
        ArrowLeft: -1,
        ArrowUp: -1,
        PageUp: -1,
      }[e.key];
      if (step === undefined) return;
      e.preventDefault();
      setIndex((i) => Math.min(Math.max(i + step, 0), Math.max(last, 0)));
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
    };
  }, [last]);

  const page = pages[Math.min(index, last)];
  return (
    <div className="flex flex-1 flex-col gap-6">
      <header className="flex items-baseline justify-between gap-4 text-xl text-slate-600 lg:text-[clamp(1.25rem,1.5vw,2rem)]">
        <h1 className="min-w-0 font-semibold break-words">{title}</h1>
        {pages.length > 0 && (
          <p className="shrink-0 tabular-nums">
            {Math.min(index, last) + 1} / {pages.length}
          </p>
        )}
      </header>
      {results === null && (
        <p className="text-3xl text-slate-600">
          {failed ? "Could not load the results. Trying again…" : "Loading the results…"}
        </p>
      )}
      <div className="flex flex-1 flex-col">
        {results !== null && page?.kind === "answers" && <Answers question={page.question} />}
        {results !== null && page?.kind === "predictable" && <Predictable results={results} />}
        {results !== null && page?.kind === "ranking" && <Ranking results={results} />}
      </div>
      {pages.length > 1 && (
        <nav aria-label="Pages" className="flex justify-between gap-4">
          <button
            type="button"
            disabled={index <= 0}
            onClick={() => {
              setIndex((i) => Math.max(i - 1, 0));
            }}
            className="h-14 rounded-xl border-2 border-slate-300 px-6 text-xl font-semibold text-slate-700 disabled:opacity-30"
          >
            <span aria-hidden="true">← </span>Previous<span className="sr-only"> page</span>
          </button>
          <button
            type="button"
            disabled={index >= last}
            onClick={() => {
              setIndex((i) => Math.min(i + 1, last));
            }}
            className="h-14 rounded-xl bg-indigo-600 px-6 text-xl font-semibold text-white disabled:opacity-30"
          >
            Next<span className="sr-only"> page</span>
            <span aria-hidden="true"> →</span>
          </button>
        </nav>
      )}
    </div>
  );
}

const big = "text-4xl font-bold lg:text-[clamp(2.5rem,min(4vw,7vh),5.5rem)]";
const row = "text-2xl lg:text-[clamp(1.5rem,min(2.4vw,4.5vh),3.5rem)]";
// 5–30 persons must fit one projector page, so long rankings get more columns and smaller type.
const rankingLayout = (n: number) =>
  n > 20
    ? "text-xl lg:columns-3 lg:text-[clamp(1rem,min(1.8vw,2.6vh),2.5rem)] [&>li]:py-1"
    : n > 10
      ? `lg:columns-2 ${row} [&>li]:py-1`
      : `${row} [&>li]:py-2`;

function Answers({ question }: { question: QuestionResult }) {
  const id = useId();
  const total = question.options.reduce((n, o) => n + o.count, 0);
  return (
    <section className="flex flex-col gap-6">
      <h2 id={id} className={`${big} break-words`}>
        {question.title}
      </h2>
      <ul aria-labelledby={id} className={`flex flex-col gap-3 ${row}`}>
        {question.options.map((o) => (
          <li
            key={o.optionId}
            className="relative flex items-center justify-between gap-6 overflow-hidden rounded-2xl bg-slate-100 px-6 py-3"
          >
            <span
              aria-hidden="true"
              className="absolute inset-y-0 left-0 bg-indigo-300"
              style={{ width: `${String(total === 0 ? 0 : (o.count / total) * 100)}%` }}
            />
            <span className="relative min-w-0 font-semibold break-words">{o.label}</span>
            <span className="relative shrink-0 font-bold tabular-nums">{o.count}</span>
          </li>
        ))}
      </ul>
    </section>
  );
}

function Predictable({ results }: { results: Results }) {
  const { most } = extremes(results.predictability);
  const first = results.predictability[0];
  return (
    <section className="flex flex-1 flex-col items-center justify-center gap-6 text-center">
      <h2 className={`${big} text-slate-600`}>Most predictable</h2>
      <p className="text-6xl font-bold break-words text-indigo-700 lg:text-[clamp(4rem,8vw,10rem)]">
        {names(most)}
      </p>
      {first !== undefined && (
        <p className={`${row} text-slate-700`}>
          The others scored {score(first.score)} predicting{" "}
          {most.length > 1 ? "them" : "this person"}. Lower is better.
        </p>
      )}
    </section>
  );
}

function Ranking({ results }: { results: Results }) {
  const id = useId();
  return (
    <section className="flex flex-col gap-6">
      <h2 id={id} className={big}>
        Ranking
      </h2>
      {results.ranking.length === 0 ? (
        <p className={row}>Nobody has a score, so nobody is ranked.</p>
      ) : (
        <ol aria-labelledby={id} className={`gap-x-12 ${rankingLayout(results.ranking.length)}`}>
          {rankingRows(results.ranking, results.reference).map((r) =>
            r.kind === "reference" ? (
              <li
                key="reference"
                role="separator"
                aria-label={`“No idea” guess ${score(results.reference)}`}
                className="flex break-inside-avoid items-center justify-between gap-4 border-y-4 border-dashed border-slate-300 px-4 text-slate-500"
              >
                <span aria-hidden="true">“No idea” guess</span>
                <span aria-hidden="true" className="tabular-nums">
                  {score(results.reference)}
                </span>
              </li>
            ) : (
              <li
                key={r.person.personId}
                className="flex break-inside-avoid items-center gap-4 px-4"
              >
                <span className="w-[2ch] shrink-0 text-right font-bold text-slate-500 tabular-nums">
                  {r.person.rank}
                </span>
                <span className="min-w-0 flex-1 font-semibold break-words">{r.person.name}</span>
                <span className="shrink-0 font-bold tabular-nums">{score(r.person.score)}</span>
              </li>
            ),
          )}
        </ol>
      )}
      <p className="text-xl text-slate-600 lg:text-[clamp(1.25rem,1.5vw,2rem)]">
        Lower scores are better. Below the line: no better than a “no idea” guess.
      </p>
    </section>
  );
}
