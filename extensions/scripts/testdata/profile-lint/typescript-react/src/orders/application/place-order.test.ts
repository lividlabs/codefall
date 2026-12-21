// A test file imports its test runner, which ADR-TS-03 allows in every layer.
import assert from "node:assert/strict";
import { test } from "node:test";

import { userId } from "../../shared/domain/identity";
import type { Order } from "../domain/order";

import { PlaceOrder } from "./place-order";

test("places the order for its owner", async () => {
  const saved: Order[] = [];
  const placeOrder = new PlaceOrder({ save: async (order) => void saved.push(order) });

  await placeOrder.run("1", userId("ada"));

  assert.equal(saved[0]?.owner, "ada");
});
