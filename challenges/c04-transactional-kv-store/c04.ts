/**
 * C4 — Transactional key-value store.
 *
 * Implement a key-value store with nested transactions and a command-script runner.
 */

/** Thrown when rollback or commit is called with no open transaction. */
export class NoTransaction extends Error {
  name = "NoTransaction";
}

export class KVStore {
  set(key: string, value: string): void {
    throw new Error("implement KVStore.set");
  }

  get(key: string): string | undefined {
    throw new Error("implement KVStore.get");
  }

  delete(key: string): boolean {
    throw new Error("implement KVStore.delete");
  }

  count(value: string): number {
    throw new Error("implement KVStore.count");
  }

  begin(): void {
    throw new Error("implement KVStore.begin");
  }

  rollback(): void {
    throw new Error("implement KVStore.rollback");
  }

  commit(): void {
    throw new Error("implement KVStore.commit");
  }
}

/** Executes one command per line and returns the produced output lines. */
export function run(script: string): string[] {
  throw new Error("implement run");
}
