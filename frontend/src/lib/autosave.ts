export type SaveStatus = "idle" | "dirty" | "saving" | "saved";

export const DEFAULT_AUTOSAVE_DEBOUNCE_MS = 1200;
export const DEFAULT_AUTOSAVE_MAX_WAIT_MS = 8000;

export interface AutosaveControllerOptions {
  debounceMs?: number;
  maxWaitMs?: number;
  onSave: () => Promise<void>;
  onStatusChange: (status: SaveStatus) => void;
}

export interface AutosaveController {
  markDirty: () => void;
  flush: () => Promise<void>;
  reset: (nextStatus: "idle" | "saved") => void;
  isDirty: () => boolean;
  dispose: () => void;
}

export function createAutosaveController(
  options: AutosaveControllerOptions
): AutosaveController {
  const debounceMs = options.debounceMs ?? DEFAULT_AUTOSAVE_DEBOUNCE_MS;
  const maxWaitMs = options.maxWaitMs ?? DEFAULT_AUTOSAVE_MAX_WAIT_MS;

  let revision = 0;
  let generation = 0;
  let dirty = false;
  let status: SaveStatus = "idle";
  let debounceTimer: ReturnType<typeof setTimeout> | undefined;
  let maxWaitTimer: ReturnType<typeof setTimeout> | undefined;
  let inFlight: Promise<boolean> | null = null;
  let rerunAfterInFlight = false;
  let disposed = false;

  function setStatus(next: SaveStatus) {
    if (status === next) return;
    status = next;
    options.onStatusChange(next);
  }

  function clearTimers() {
    if (debounceTimer !== undefined) {
      clearTimeout(debounceTimer);
      debounceTimer = undefined;
    }
    if (maxWaitTimer !== undefined) {
      clearTimeout(maxWaitTimer);
      maxWaitTimer = undefined;
    }
  }

  function armDebounce(delayMs: number) {
    if (debounceTimer !== undefined) {
      clearTimeout(debounceTimer);
    }
    debounceTimer = setTimeout(() => {
      triggerSave();
    }, delayMs);
  }

  function triggerSave() {
    clearTimers();
    if (disposed || !dirty) return;
    if (inFlight) {
      rerunAfterInFlight = true;
      return;
    }
    void runSave();
  }

  function runSave(): Promise<boolean> {
    const targetRev = revision;
    const targetGen = generation;
    dirty = false;
    rerunAfterInFlight = false;
    clearTimers();
    setStatus("saving");

    let promise: Promise<boolean> | null = null;
    promise = (async (): Promise<boolean> => {
      let ok = false;
      try {
        await options.onSave();
        ok = true;
        if (!disposed && generation === targetGen) {
          setStatus(revision === targetRev ? "saved" : "dirty");
        }
      } catch {
        if (!disposed && generation === targetGen) {
          dirty = true;
          setStatus("dirty");
          armDebounce(debounceMs);
        }
      } finally {
        if (inFlight === promise) {
          inFlight = null;
        }
      }

      if (!disposed && generation === targetGen && dirty && rerunAfterInFlight) {
        rerunAfterInFlight = false;
        void runSave();
      }
      return ok;
    })();

    inFlight = promise;
    return promise;
  }

  return {
    markDirty() {
      if (disposed) return;
      revision += 1;
      dirty = true;
      if (!inFlight) {
        setStatus("dirty");
      }
      armDebounce(debounceMs);
      if (maxWaitTimer === undefined) {
        maxWaitTimer = setTimeout(() => {
          triggerSave();
        }, maxWaitMs);
      }
    },

    async flush(): Promise<void> {
      clearTimers();
      while (!disposed) {
        if (inFlight) {
          const ok = await inFlight;
          if (!ok && dirty) {
            return;
          }
          continue;
        }
        if (!dirty) {
          return;
        }
        const ok = await runSave();
        if (!ok) {
          return;
        }
      }
    },

    reset(nextStatus: "idle" | "saved") {
      clearTimers();
      generation += 1;
      dirty = false;
      rerunAfterInFlight = false;
      setStatus(nextStatus);
    },

    isDirty() {
      return dirty;
    },

    dispose() {
      disposed = true;
      generation += 1;
      clearTimers();
    },
  };
}
