/** C4 — Transactional key-value store: reference solution. */

/** Thrown when rollback or commit is called with no open transaction. */
export class NoTransaction extends Error {
  name = "NoTransaction";
}

/** A change to undo: the key and its value before the change, undefined if it didn't exist. */
type Change = [key: string, old: string | undefined];

/** Key-value store with O(1) counts and nested undo-log transactions. */
export class KVStore {
  private readonly values = new Map<string, string>();
  private readonly counts = new Map<string, number>();
  private readonly transactions: Change[][] = [];

  set(key: string, value: string): void {
    const old = this.values.get(key);
    this.transactions.at(-1)?.push([key, old]);
    if (old !== undefined) {
      this.removeValue(old);
    }
    this.values.set(key, value);
    this.addValue(value);
  }

  get(key: string): string | undefined {
    return this.values.get(key);
  }

  delete(key: string): boolean {
    const old = this.values.get(key);
    if (old === undefined) {
      return false;
    }
    this.transactions.at(-1)?.push([key, old]);
    this.values.delete(key);
    this.removeValue(old);
    return true;
  }

  count(value: string): number {
    return this.counts.get(value) ?? 0;
  }

  begin(): void {
    this.transactions.push([]);
  }

  rollback(): void {
    const changes = this.transactions.pop();
    if (changes === undefined) {
      throw new NoTransaction("no transaction to roll back");
    }
    for (const [key, old] of changes.reverse()) {
      const current = this.values.get(key);
      if (current !== undefined) {
        this.values.delete(key);
        this.removeValue(current);
      }
      if (old !== undefined) {
        this.values.set(key, old);
        this.addValue(old);
      }
    }
  }

  commit(): void {
    if (this.transactions.length === 0) {
      throw new NoTransaction("no transaction to commit");
    }
    this.transactions.length = 0;
  }

  private addValue(value: string): void {
    this.counts.set(value, (this.counts.get(value) ?? 0) + 1);
  }

  private removeValue(value: string): void {
    const remaining = this.counts.get(value)! - 1;
    if (remaining) {
      this.counts.set(value, remaining);
    } else {
      this.counts.delete(value);
    }
  }
}

const ARITY = new Map([
  ["SET", 2],
  ["GET", 1],
  ["DELETE", 1],
  ["COUNT", 1],
  ["BEGIN", 0],
  ["ROLLBACK", 0],
  ["COMMIT", 0],
]);

/** Executes one command per line and returns the produced output lines. */
export function run(script: string): string[] {
  const store = new KVStore();
  const output: string[] = [];

  for (const line of script.split(/\r\n|[\n\v\f\r\x1c-\x1e\x85\u2028\u2029]/)) {
    const parts = line.split(/\s+/).filter((part) => part !== "");
    if (parts.length === 0) {
      continue;
    }

    const [name, ...args] = parts;
    const command = name.toUpperCase();
    const arity = ARITY.get(command);
    if (arity === undefined) {
      output.push(`ERROR unknown command ${name}`);
      continue;
    }
    if (args.length !== arity) {
      output.push(`ERROR wrong number of arguments for ${command}`);
      continue;
    }

    switch (command) {
      case "SET":
        store.set(args[0], args[1]);
        break;
      case "GET":
        output.push(store.get(args[0]) ?? "NULL");
        break;
      case "DELETE":
        store.delete(args[0]);
        break;
      case "COUNT":
        output.push(String(store.count(args[0])));
        break;
      case "BEGIN":
        store.begin();
        break;
      default: // ROLLBACK or COMMIT
        try {
          if (command === "ROLLBACK") {
            store.rollback();
          } else {
            store.commit();
          }
        } catch (error) {
          if (!(error instanceof NoTransaction)) {
            throw error;
          }
          output.push("NO TRANSACTION");
        }
    }
  }

  return output;
}
