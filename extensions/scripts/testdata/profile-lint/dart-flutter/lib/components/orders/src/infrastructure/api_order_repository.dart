import 'package:fixture/components/billing/billing.dart';
import 'package:fixture/components/orders/src/application/place_order.dart';
import 'package:fixture/components/orders/src/domain/order.dart';
import 'package:fixture/shared/infrastructure/http/http.dart';

/// Stores orders through the API. `infrastructure/` imports its own inner rings, a shared
/// infrastructure module, and another component's facade, which ADR-DART-03 allows.
class ApiOrderRepository implements OrderRepository {
  const ApiOrderRepository(this._client);

  final ApiClient _client;

  @override
  Future<void> save(Order order) async {
    Invoice('${_client.baseUrl}/${order.id}');
  }
}
