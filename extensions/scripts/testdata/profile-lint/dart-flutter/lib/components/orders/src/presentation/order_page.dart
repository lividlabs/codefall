import 'package:fixture/components/orders/src/application/place_order.dart';
import 'package:fixture/shared/domain/identity/identity.dart';
import 'package:flutter/widgets.dart';

/// Places an order when tapped. `presentation/` imports Flutter, which ADR-DART-03 allows here
/// and denies in the inner rings.
class OrderPage extends StatelessWidget {
  const OrderPage({super.key, required this.placeOrder});

  final PlaceOrder placeOrder;

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: () => placeOrder('1', const UserId('ada')),
      child: const SizedBox.expand(),
    );
  }
}
