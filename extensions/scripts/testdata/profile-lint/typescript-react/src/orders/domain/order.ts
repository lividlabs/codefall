// domain/ imports a shared domain module, which ADR-TS-03 allows.
import type { UserId } from "../../shared/domain/identity";

// One order and who placed it.
export type Order = { readonly id: string; readonly owner: UserId };

export function newOrder(id: string, owner: UserId): Order {
  return { id, owner };
}
