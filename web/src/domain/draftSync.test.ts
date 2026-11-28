import { describe, expect, it } from "vitest";

import { DraftSync, type SyncStatus } from "./draftSync";

interface Call {
  key: number;
  value: string;
  resolve: () => void;
  reject: (err: unknown) => void;
}

class Refused extends Error {}

function setup() {
  const calls: Call[] = [];
  const statuses: SyncStatus[] = [];
  const refused: unknown[] = [];
  const waits: (() => void)[] = [];
  const sync = new DraftSync<string>({
    save: (key, value) =>
      new Promise<void>((resolve, reject) => {
        calls.push({ key, value, resolve, reject });
      }),
    isRefusal: (err) => err instanceof Refused,
    onRefused: (err) => {
      refused.push(err);
    },
    onStatus: (status) => {
      statuses.push(status);
    },
    wait: () =>
      new Promise<void>((resolve) => {
        waits.push(resolve);
      }),
  });
  return { sync, calls, statuses, refused, waits };
}

const settle = () => new Promise((resolve) => setTimeout(resolve, 0));

describe("DraftSync", () => {
  it("saves a value and reports saving, then saved", async () => {
    const { sync, calls, statuses } = setup();

    sync.set(1, "a");
    expect(sync.status).toBe("saving");
    calls[0]?.resolve();
    await settle();

    expect(calls.map((c) => [c.key, c.value])).toEqual([[1, "a"]]);
    expect(statuses).toEqual(["saving", "saved"]);
    expect(sync.status).toBe("saved");
  });

  it("sends only the newest value after the save in flight", async () => {
    const { sync, calls } = setup();

    sync.set(1, "a");
    sync.set(1, "b");
    sync.set(1, "c");
    calls[0]?.resolve();
    await settle();
    calls[1]?.resolve();
    await settle();

    expect(calls.map((c) => c.value)).toEqual(["a", "c"]);
    expect(sync.status).toBe("saved");
  });

  it("saves different keys at the same time", () => {
    const { sync, calls } = setup();

    sync.set(1, "a");
    sync.set(2, "b");

    expect(calls.map((c) => [c.key, c.value])).toEqual([
      [1, "a"],
      [2, "b"],
    ]);
  });

  it("retries a failed save with the newest value and reports offline meanwhile", async () => {
    const { sync, calls, statuses, waits } = setup();

    sync.set(1, "a");
    calls[0]?.reject(new Error("network"));
    await settle();
    expect(sync.status).toBe("offline");
    sync.set(1, "b");
    expect(calls).toHaveLength(1);

    waits[0]?.();
    await settle();
    calls[1]?.resolve();
    await settle();

    expect(calls.map((c) => c.value)).toEqual(["a", "b"]);
    expect(statuses).toEqual(["saving", "offline", "saved"]);
  });

  it("stops on a refusal and hands it on", async () => {
    const { sync, calls, refused } = setup();
    const no = new Refused("locked");

    sync.set(1, "a");
    calls[0]?.reject(no);
    await settle();

    expect(refused).toEqual([no]);
    expect(sync.status).toBe("saved");
    expect(calls).toHaveLength(1);
  });

  it("stops retrying once stopped", async () => {
    const { sync, calls, waits } = setup();

    sync.set(1, "a");
    calls[0]?.reject(new Error("network"));
    await settle();
    sync.stop();
    waits[0]?.();
    await settle();
    sync.set(1, "b");

    expect(calls).toHaveLength(1);
  });
});
