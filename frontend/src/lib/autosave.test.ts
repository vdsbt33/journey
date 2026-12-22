import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  createAutosaveController,
  DEFAULT_AUTOSAVE_DEBOUNCE_MS,
  DEFAULT_AUTOSAVE_MAX_WAIT_MS,
  type SaveStatus,
} from "./autosave";

function createDeferred<T = void>() {
  let resolve!: (value: T | PromiseLike<T>) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

describe("createAutosaveController", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("does not save before maxWait during continuous ~100 WPM typing, then saves at maxWait", async () => {
    const statuses: SaveStatus[] = [];
    const onSave = vi.fn(async () => {});
    const ctrl = createAutosaveController({
      onSave,
      onStatusChange: (s) => statuses.push(s),
    });

    // Simulate ~100 WPM (~120ms per keystroke)
    const stepsBeforeMaxWait = Math.floor(
      (DEFAULT_AUTOSAVE_MAX_WAIT_MS - 120) / 120
    );
    for (let i = 0; i < stepsBeforeMaxWait; i++) {
      ctrl.markDirty();
      await vi.advanceTimersByTimeAsync(120);
    }

    expect(onSave).not.toHaveBeenCalled();
    expect(statuses).toEqual(["dirty"]);

    // Advance past maxWaitMs
    await vi.advanceTimersByTimeAsync(200);
    expect(onSave).toHaveBeenCalledTimes(1);
    expect(statuses).toEqual(["dirty", "saving", "saved"]);
  });

  it("saves once after debounce pause and transitions dirty -> saving -> saved", async () => {
    const statuses: SaveStatus[] = [];
    const onSave = vi.fn(async () => {});
    const ctrl = createAutosaveController({
      onSave,
      onStatusChange: (s) => statuses.push(s),
    });

    ctrl.markDirty();
    await vi.advanceTimersByTimeAsync(DEFAULT_AUTOSAVE_DEBOUNCE_MS - 1);
    expect(onSave).not.toHaveBeenCalled();
    expect(statuses).toEqual(["dirty"]);

    await vi.advanceTimersByTimeAsync(1);
    expect(onSave).toHaveBeenCalledTimes(1);
    expect(statuses).toEqual(["dirty", "saving", "saved"]);
  });

  it("does not mark saved if user types while a save is in flight, and saves the new edit", async () => {
    const statuses: SaveStatus[] = [];
    const first = createDeferred();
    const second = createDeferred();
    let callCount = 0;
    const onSave = vi.fn(() => {
      callCount += 1;
      return callCount === 1 ? first.promise : second.promise;
    });

    const ctrl = createAutosaveController({
      debounceMs: 500,
      maxWaitMs: 2000,
      onSave,
      onStatusChange: (s) => statuses.push(s),
    });

    ctrl.markDirty();
    await vi.advanceTimersByTimeAsync(500);
    expect(onSave).toHaveBeenCalledTimes(1);
    expect(statuses.at(-1)).toBe("saving");

    // User types while first save is still in flight
    ctrl.markDirty();
    expect(ctrl.isDirty()).toBe(true);

    // First save resolves -> must transition to "dirty", not "saved"
    first.resolve();
    await Promise.resolve();
    await Promise.resolve();
    expect(statuses.at(-1)).toBe("dirty");

    // Debounce fires for second edit
    await vi.advanceTimersByTimeAsync(500);
    expect(onSave).toHaveBeenCalledTimes(2);
    expect(statuses.at(-1)).toBe("saving");

    second.resolve();
    await Promise.resolve();
    await Promise.resolve();
    expect(statuses.at(-1)).toBe("saved");
    expect(ctrl.isDirty()).toBe(false);
  });

  it("flush waits for in-flight save and any newer edits before resolving", async () => {
    const first = createDeferred();
    const second = createDeferred();
    let callCount = 0;
    const onSave = vi.fn(() => {
      callCount += 1;
      return callCount === 1 ? first.promise : second.promise;
    });

    const ctrl = createAutosaveController({
      debounceMs: 1200,
      maxWaitMs: 8000,
      onSave,
      onStatusChange: () => {},
    });

    ctrl.markDirty();
    await vi.advanceTimersByTimeAsync(1200);
    expect(onSave).toHaveBeenCalledTimes(1);

    // Edit while first save is in flight, then flush
    ctrl.markDirty();
    let flushed = false;
    const flushPromise = ctrl.flush().then(() => {
      flushed = true;
    });

    first.resolve();
    await Promise.resolve();
    await Promise.resolve();
    expect(flushed).toBe(false);
    expect(onSave).toHaveBeenCalledTimes(2);

    second.resolve();
    await flushPromise;
    expect(flushed).toBe(true);
    expect(ctrl.isDirty()).toBe(false);
  });

  it("restores dirty state on save error and allows retry without looping in flush", async () => {
    const statuses: SaveStatus[] = [];
    let shouldFail = true;
    const onSave = vi.fn(async () => {
      if (shouldFail) {
        throw new Error("disk error");
      }
    });

    const ctrl = createAutosaveController({
      debounceMs: 400,
      maxWaitMs: 2000,
      onSave,
      onStatusChange: (s) => statuses.push(s),
    });

    ctrl.markDirty();
    await ctrl.flush();
    expect(onSave).toHaveBeenCalledTimes(1);
    expect(ctrl.isDirty()).toBe(true);
    expect(statuses.at(-1)).toBe("dirty");

    // Next retry succeeds
    shouldFail = false;
    await vi.advanceTimersByTimeAsync(400);
    expect(onSave).toHaveBeenCalledTimes(2);
    expect(ctrl.isDirty()).toBe(false);
    expect(statuses.at(-1)).toBe("saved");
  });

  it("reset cancels pending timers and prevents stale in-flight status clobbering", async () => {
    const statuses: SaveStatus[] = [];
    const deferred = createDeferred();
    const onSave = vi.fn(() => deferred.promise);

    const ctrl = createAutosaveController({
      debounceMs: 500,
      maxWaitMs: 2000,
      onSave,
      onStatusChange: (s) => statuses.push(s),
    });

    ctrl.markDirty();
    await vi.advanceTimersByTimeAsync(500);
    expect(onSave).toHaveBeenCalledTimes(1);

    // Switch date -> reset to "idle" while previous save is still in flight
    ctrl.reset("idle");
    expect(statuses.at(-1)).toBe("idle");

    deferred.resolve();
    await Promise.resolve();
    await Promise.resolve();
    expect(statuses.at(-1)).toBe("idle");

    // Scheduling a new timer and resetting before it fires cancels the save
    ctrl.markDirty();
    ctrl.reset("saved");
    await vi.advanceTimersByTimeAsync(5000);
    expect(onSave).toHaveBeenCalledTimes(1);
    expect(statuses.at(-1)).toBe("saved");
  });
});
