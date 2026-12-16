export type SyncStatus = "saved" | "saving" | "offline";

export interface DraftSyncOptions<V> {
  save: (key: number, value: V) => Promise<void>;
  isRefusal: (err: unknown) => boolean;
  onRefused: (err: unknown) => void;
  onStatus: (status: SyncStatus) => void;
  wait: () => Promise<void>;
}

// One save per key at a time, so an older value can never overwrite a newer
// one on the server. Failed saves retry until they land or are refused.
export class DraftSync<V> {
  private readonly options: DraftSyncOptions<V>;
  private readonly unsaved = new Map<number, V>();
  private readonly inFlight = new Set<number>();
  private readonly failing = new Set<number>();
  private reported: SyncStatus = "saved";
  private stopped = false;

  constructor(options: DraftSyncOptions<V>) {
    this.options = options;
  }

  get status(): SyncStatus {
    if (this.unsaved.size === 0) return "saved";
    return this.failing.size > 0 ? "offline" : "saving";
  }

  stop(): void {
    this.stopped = true;
  }

  set(key: number, value: V): void {
    if (this.stopped) return;
    this.unsaved.set(key, value);
    this.report();
    if (!this.inFlight.has(key)) void this.send(key);
  }

  private async send(key: number): Promise<void> {
    this.inFlight.add(key);
    while (!this.stopped && this.unsaved.has(key)) {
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
          this.options.onRefused(err);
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

  private report(): void {
    const status = this.status;
    if (status !== this.reported) {
      this.reported = status;
      this.options.onStatus(status);
    }
  }
}
