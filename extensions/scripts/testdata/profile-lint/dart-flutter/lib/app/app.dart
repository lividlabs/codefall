import 'package:fixture/components/orders/orders.dart';
import 'package:fixture/shared/infrastructure/http/http.dart';
import 'package:flutter/widgets.dart';

/// The composition root. It imports component facades and shared modules only.
Widget buildApp() {
  const client = ApiClient('https://example.com');
  return const OrderPage(placeOrder: PlaceOrder(ApiOrderRepository(client)));
}
