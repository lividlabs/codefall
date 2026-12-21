// presentation/ imports React, which ADR-TS-03 allows here and denies in the inner rings.
import { useCallback } from "react";

import { userId } from "../../shared/domain/identity";
import type { PlaceOrder } from "../application/place-order";

// Places an order when clicked.
export function OrderPage({ placeOrder }: { placeOrder: PlaceOrder }) {
  const place = useCallback(() => placeOrder.run("1", userId("ada")), [placeOrder]);
  return <button onClick={place}>Place order</button>;
}
