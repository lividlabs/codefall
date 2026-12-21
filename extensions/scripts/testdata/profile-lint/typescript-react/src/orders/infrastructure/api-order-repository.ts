// infrastructure/ imports its own inner rings, a shared infrastructure module, and a Node core
// module, which ADR-TS-03 allows here and denies in the inner rings.
import { randomUUID } from "node:crypto";

import { injectable } from "inversify";

import { ApiClient } from "../../shared/infrastructure/http";
import type { OrderRepository } from "../application/place-order";
import type { Order } from "../domain/order";

// Stores orders through the API.
@injectable()
export class ApiOrderRepository implements OrderRepository {
  constructor(private readonly client: ApiClient) {}

  async save(order: Order): Promise<void> {
    await this.client.post("/orders", { ...order, requestId: randomUUID() });
  }
}
