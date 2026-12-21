import 'package:fixture/shared/domain/identity/identity.dart';

import '../domain/order.dart';

/// Stores orders.
abstract interface class OrderRepository {
  Future<void> save(Order order);
}

/// Places one order. `application/` imports its own `domain/` by a relative path and a shared
/// domain module, which ADR-DART-03 allows.
class PlaceOrder {
  const PlaceOrder(this._orders);

  final OrderRepository _orders;

  Future<void> call(String id, UserId owner) => _orders.save(Order(id, owner));
}
