/** C5 — Sudoku solver: reference solution. */

/** Nine rows of nine digits, 0 for a blank. */
export type Grid = number[][];

const FULL = (1 << 10) - 2; // bits 1..9

/** Parses 81 cells (1-9, 0 or . for blanks) into a 9 × 9 grid, throwing an Error on bad input. */
export function parse(puzzle: string): Grid {
  // Spreading the string splits it into characters, so a character outside the BMP counts once.
  const cells = [...puzzle.replace(/\s+/g, "")];
  if (cells.length !== 81) {
    throw new Error(`expected 81 cells, got ${cells.length}`);
  }

  const values = cells.map((char) => {
    if (char === "0" || char === ".") {
      return 0;
    }
    if (char >= "1" && char <= "9") {
      return Number(char);
    }
    throw new Error(`invalid cell ${JSON.stringify(char)}`);
  });

  return Array.from({ length: 9 }, (_, row) => values.slice(row * 9, (row + 1) * 9));
}

/** Returns false if any row, column or 3 × 3 box repeats a digit. */
export function isValid(grid: Grid): boolean {
  const seen = new Set<string>();
  for (let row = 0; row < 9; row++) {
    for (let col = 0; col < 9; col++) {
      const value = grid[row][col];
      if (!value) {
        continue;
      }
      const box = boxOf(row, col);
      for (const unit of [`row ${row}`, `col ${col}`, `box ${box}`]) {
        const key = `${unit}: ${value}`;
        if (seen.has(key)) {
          return false;
        }
        seen.add(key);
      }
    }
  }
  return true;
}

/** Returns a new solved grid, or null if the puzzle is invalid or unsolvable. */
export function solve(grid: Grid): Grid | null {
  const board = grid.map((row) => [...row]);
  if (!isValid(board)) {
    return null;
  }

  // Bit d of rows[r] is set when digit d is used in row r; the same for columns and boxes.
  const rows = new Array<number>(9).fill(0);
  const cols = new Array<number>(9).fill(0);
  const boxes = new Array<number>(9).fill(0);
  const empties: [number, number][] = [];

  for (let row = 0; row < 9; row++) {
    for (let col = 0; col < 9; col++) {
      const value = board[row][col];
      if (value) {
        const bit = 1 << value;
        rows[row] |= bit;
        cols[col] |= bit;
        boxes[boxOf(row, col)] |= bit;
      } else {
        empties.push([row, col]);
      }
    }
  }

  const backtrack = (): boolean => {
    // Fill the most constrained empty cell first.
    let best: [number, number] | null = null;
    let bestMask = 0;
    let bestCount = 10;

    for (const [row, col] of empties) {
      if (board[row][col]) {
        continue;
      }
      const mask = FULL & ~(rows[row] | cols[col] | boxes[boxOf(row, col)]);
      const count = bitCount(mask);
      if (count === 0) {
        return false;
      }
      if (count < bestCount) {
        best = [row, col];
        bestMask = mask;
        bestCount = count;
        if (count === 1) {
          break;
        }
      }
    }

    if (best === null) {
      return true;
    }

    const [row, col] = best;
    const box = boxOf(row, col);
    for (let mask = bestMask; mask; ) {
      const bit = mask & -mask;
      mask ^= bit;

      board[row][col] = 31 - Math.clz32(bit);
      rows[row] |= bit;
      cols[col] |= bit;
      boxes[box] |= bit;

      if (backtrack()) {
        return true;
      }

      board[row][col] = 0;
      rows[row] &= ~bit;
      cols[col] &= ~bit;
      boxes[box] &= ~bit;
    }
    return false;
  };

  return backtrack() ? board : null;
}

/** Renders a grid with dots for blanks, box bars and band separators. */
export function formatGrid(grid: Grid): string {
  const lines: string[] = [];
  for (const [row, values] of grid.entries()) {
    if (row && row % 3 === 0) {
      lines.push("------+-------+------");
    }
    const cells = values.map((value) => (value === 0 ? "." : String(value)));
    lines.push([0, 3, 6].map((start) => cells.slice(start, start + 3).join(" ")).join(" | "));
  }
  return lines.join("\n");
}

function boxOf(row: number, col: number): number {
  return Math.floor(row / 3) * 3 + Math.floor(col / 3);
}

function bitCount(mask: number): number {
  let count = 0;
  for (; mask; mask &= mask - 1) {
    count++;
  }
  return count;
}
