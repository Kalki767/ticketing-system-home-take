import { api } from "../../lib/api";
import type { EventCategory, EventSummary, Page, TicketType } from "../../types/api";

export interface EventFilters {
  q: string;
  category: EventCategory | "";
  from: string;
  to: string;
  page: number;
}

export const listEvents = (f: EventFilters) =>
  api.get<Page<EventSummary>>("/api/events/", { ...f, page_size: 9 });
export const getEvent = (id: string) => api.get<EventSummary>(`/api/events/${id}/`);
export const listTicketTypes = (eventId: string) => api.get<TicketType[]>(`/api/events/${eventId}/ticket-types/`);
