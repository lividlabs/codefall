// Who a request is from.
export type UserId = string & { readonly brand: "UserId" };

export function userId(value: string): UserId {
  return value as UserId;
}
