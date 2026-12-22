import { describe, it, expect } from "vitest";
import { getCalendarGrid, shiftDate, shiftMonth } from "./dates";

describe("dates helpers", () => {
  it("shifts across month and year boundaries", () => {
    expect(shiftDate("2026-12-31", 1)).toBe("2027-01-01");
    expect(shiftDate("2027-01-01", -1)).toBe("2026-12-31");
    expect(shiftDate("2026-03-01", -1)).toBe("2026-02-28");
  });

  it("shifts months cleanly", () => {
    expect(shiftMonth(2026, 12, 1)).toEqual({ year: 2027, month: 1 });
    expect(shiftMonth(2026, 1, -1)).toEqual({ year: 2025, month: 12 });
  });

  it("builds a 42-cell calendar grid with correct month flags", () => {
    const grid = getCalendarGrid(2026, 12);
    expect(grid).toHaveLength(42);
    const decDays = grid.filter((c) => c.inCurrentMonth);
    expect(decDays).toHaveLength(31);
    expect(decDays[0].date).toBe("2026-12-01");
    expect(decDays[30].date).toBe("2026-12-31");
  });
});
