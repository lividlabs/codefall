// The component's DI tokens (ADR-TS-01). They sit in application/, beside the interfaces they
// name: the layers cannot import a file in the component's own folder.
export const TYPES = { OrderRepository: Symbol.for("OrderRepository") };
