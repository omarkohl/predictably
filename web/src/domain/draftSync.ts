export type SyncStatus = "saved" | "saving" | "offline";

export interface DraftSyncOptions<K, V> {
  save: (key: K, value: V) => Promise<void>;
  isRefusal: (err: unknown) => boolean;
  onRefused: (err: unknown) => void;
  onStatus: (status: SyncStatus) => void;
  wait: () => Promise<void>;
  debounce?: () => Promise<void>;
}

// One save per key at a time, so an older value can never overwrite a newer
// one on the server. Failed saves retry until they land or are refused.
export class DraftSync<K, V> {
  private readonly options: DraftSyncOptions<K, V>;
  private readonly unsaved = new Map<K, V>();
  private readonly inFlight = new Set<K>();
  private readonly failing = new Set<K>();
  private readonly changes = new Map<K, number>();
  private reported: SyncStatus = "saved";
  private stopped = false;

  constructor(options: DraftSyncOptions<K, V>) {
    this.options = options;
  }

  get status(): SyncStatus {
    if (this.unsaved.size === 0) return "saved";
    return this.failing.size > 0 ? "offline" : "saving";
  }

  stop(): void {
    this.stopped = true;
  }

  set(key: K, value: V): void {
    if (this.stopped) return;
    this.unsaved.set(key, value);
    this.report();
    if (this.options.debounce === undefined) {
      this.start(key);
      return;
    }
    const change = (this.changes.get(key) ?? 0) + 1;
    this.changes.set(key, change);
    void this.options.debounce().then(() => {
      if (this.changes.get(key) === change) this.start(key);
    });
  }

  flush(): void {
    for (const key of [...this.unsaved.keys()]) this.start(key);
  }

  private start(key: K): void {
    if (this.active() && this.unsaved.has(key) && !this.inFlight.has(key)) void this.send(key);
  }

  private async send(key: K): Promise<void> {
    this.inFlight.add(key);
    while (this.active() && this.unsaved.has(key)) {
      const value = this.unsaved.get(key) as V;
      try {
        await this.options.save(key, value);
        this.failing.delete(key);
        if (this.unsaved.get(key) === value) this.unsaved.delete(key);
      } catch (err) {
        if (this.options.isRefusal(err)) {
          this.failing.delete(key);
          this.unsaved.delete(key);
          this.report();
          if (this.active()) this.options.onRefused(err);
          break;
        }
        this.failing.add(key);
        this.report();
        await this.options.wait();
      }
      this.report();
    }
    this.inFlight.delete(key);
  }

  private active(): boolean {
    return !this.stopped;
  }

  private report(): void {
    const status = this.status;
    if (status !== this.reported) {
      this.reported = status;
      this.options.onStatus(status);
    }
  }
}
