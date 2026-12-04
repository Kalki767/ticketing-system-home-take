import { api } from "../../lib/api";
import type { Booking, BookingItemInput, EventSummary, Page } from "../../types/api";

export const listAssignedEvents = () => api.get<EventSummary[]>("/api/staff/events/");
export const sellTickets = (input: { event_id: string; items: BookingItemInput[]; customer_name: string }) =>
  api.post<Booking>("/api/pos/sales/", input);
export const listSales = (page: number) => api.get<Page<Booking>>("/api/pos/sales/", { page, page_size: 5 });
