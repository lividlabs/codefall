import 'package:fixture/shared/domain/identity/identity.dart';

/// One order and who placed it. `domain/` imports a shared domain module, which ADR-DART-03 allows.
class Order {
  const Order(this.id, this.owner);

  final String id;
  final UserId owner;
}
