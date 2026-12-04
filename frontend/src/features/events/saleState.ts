import type { TicketType } from "../../types/api";

export type SaleState = "on_sale" | "sold_out" | "not_started" | "ended";

export function saleState(type: TicketType, now = new Date()): SaleState {
  if (now < new Date(type.sale_starts_at)) return "not_started";
  if (now > new Date(type.sale_ends_at)) return "ended";
  return type.available_quantity <= 0 ? "sold_out" : "on_sale";
}

export const saleLabel: Record<Exclude<SaleState, "on_sale">, string> = {
  sold_out: "Sold out",
  not_started: "Sale not started",
  ended: "Sale ended",
};

export const maxSelectable = (type: TicketType): number => Math.min(type.max_per_purchase, type.available_quantity);
