// The composition root. It imports component facades and shared modules only.
import { Container } from "inversify";

import { ApiOrderRepository, PlaceOrder, TYPES } from "./orders";
import { ApiClient } from "./shared/infrastructure/http";

export function buildContainer(): Container {
  const container = new Container();
  container.bind(ApiClient).toConstantValue(new ApiClient("https://example.com"));
  container.bind(TYPES.OrderRepository).to(ApiOrderRepository);
  container.bind(PlaceOrder).toSelf();
  return container;
}
