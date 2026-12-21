// One invoice.
export type Invoice = { readonly orderId: string };

export function invoiceFor(orderId: string): Invoice {
  return { orderId };
}
