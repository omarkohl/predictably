import { useCallback, useId } from "react";
import { Link } from "react-router";

import { getPersonResults, getResults } from "../api/client";
import type { MyResults, ParticipantSession, Results, ScoredCall } from "../api/types.gen";
import { ParticipantFrame } from "../components/ParticipantFrame";
import { ResultsTabs } from "./ResultsTabs";
import { percent, rankText, scaleMax, score, verdict } from "../domain/results";

export function ResultsPage({ session }: { session: ParticipantSession }) {
  const loadResults = useCallback(() => getResults(session.code), [session.code]);
  const loadPerson = useCallback(
    (id: number) => getPersonResults(session.code, id),
    [session.code],
  );
  return (
    <ParticipantFrame title={`Results · ${session.title}`}>
      <p className="-mt-2 break-words text-slate-600">{session.title}</p>
      <ResultsTabs
        loadResults={loadResults}
        loadPerson={loadPerson}
        meId={session.meId}
        me={(results) => <MeTab results={results} session={session} />}
      />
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
