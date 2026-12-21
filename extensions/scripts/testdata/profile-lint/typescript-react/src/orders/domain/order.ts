// domain/ imports a shared domain module and a package on the lint config's innerPackages list,
// both of which ADR-TS-03 allows.
import { z } from "zod";

import type { UserId } from "../../shared/domain/identity";

// One order and who placed it.
export type Order = { readonly id: string; readonly owner: UserId };

const orderId = z.string().min(1);

export function newOrder(id: string, owner: UserId): Order {
  return { id: orderId.parse(id), owner };
}
