import type { ParticipantSession } from "../api/types.gen";
import { ParticipantFrame } from "../components/ParticipantFrame";

function Check({ done }: { done: boolean }) {
  return (
    <td className="py-3 text-center">
      <span aria-hidden="true" className={done ? "text-xl text-emerald-600" : "text-slate-300"}>
        {done ? "✓" : "–"}
      </span>
      <span className="sr-only">{done ? "Yes" : "No"}</span>
    </td>
  );
}

export function WaitingScreen({
  session,
  onPredictNew,
}: {
  session: ParticipantSession;
  onPredictNew?: () => void;
}) {
  const added = session.newTargets.length;
  return (
    <ParticipantFrame title={session.title} session={session}>
      <p className="break-words text-slate-600">{session.title}</p>
      <h1 className="text-3xl font-bold tracking-tight">Waiting for the reveal</h1>
      <p className="text-slate-700">
        {session.state === "ended"
          ? `The session has ended. ${
              session.predictionsLocked && added === 0
                ? ""
                : "What you did not lock does not count. "
            }The results appear here once the host reveals them.`
          : session.predictionsLocked
            ? "Your predictions are locked. The results appear here once the host reveals them."
            : "The results appear here once the host reveals them."}
      </p>
      {onPredictNew !== undefined && session.state === "open" && added > 0 && (
        <div className="flex items-center justify-between gap-3 rounded-2xl bg-indigo-50 p-4 text-indigo-950">
          <p className="font-semibold">
            {String(added)} new {added === 1 ? "person" : "persons"} to predict
          </p>
          <button
            type="button"
            onClick={onPredictNew}
            className="h-12 shrink-0 rounded-xl bg-indigo-600 px-4 font-semibold text-white"
          >
            Predict now
          </button>
        </div>
      )}
      <table className="w-full table-fixed text-left">
        <caption className="sr-only">Who is done</caption>
        <thead className="text-sm text-slate-600">
          <tr>
            <th scope="col" className="w-1/2 pb-2 font-medium">
              Name
            </th>
            <th scope="col" className="pb-2 text-center font-medium">
              Answered
            </th>
            <th scope="col" className="pb-2 text-center font-medium">
              Predicted
            </th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-200">
          {session.persons.map((p) => (
            <tr key={p.id}>
              <th scope="row" className="py-3 font-medium break-words">
                {p.name}
                {p.id === session.meId && <span className="text-slate-500"> (you)</span>}
              </th>
              <Check done={p.answered} />
              <Check done={p.predicted} />
            </tr>
          ))}
        </tbody>
      </table>
    </ParticipantFrame>
  );
}
