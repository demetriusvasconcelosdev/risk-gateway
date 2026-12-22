import { test } from "node:test";
import assert from "node:assert/strict";
import { evaluate } from "./domain";
test("Limiar inclusivo e quatro combinações", () => {
  for (const device of ["novo", "conhecido"] as const) {
    const input = { device, id: "1", cents: 99999 };
    assert.equal(
      evaluate(input).state,
      device === "novo" ? "revisão" : "aprovado",
    );
    assert.equal(
      evaluate({ ...input, cents: 100000 }).state,
      device === "novo" ? "recusado" : "revisão",
    );
  }
});
