// application/ imports its own domain/, a shared domain module, another component's facade, and
// Inversify, which ADR-TS-03 allows.
import { inject, injectable } from "inversify";

import { invoiceFor } from "@/billing";
import type { UserId } from "@/shared/domain/identity";

import { newOrder, type Order } from "../domain/order";

import { TYPES } from "./types";

// Stores orders.
export interface OrderRepository {
  save(order: Order): Promise<void>;
}

// Places one order.
@injectable()
export class PlaceOrder {
  constructor(@inject(TYPES.OrderRepository) private readonly orders: OrderRepository) {}

  async run(id: string, owner: UserId): Promise<void> {
    await this.orders.save(newOrder(id, owner));
    invoiceFor(id);
  }
}
