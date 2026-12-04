import { api } from "../../lib/api";
import type { Page, Ticket } from "../../types/api";

export const listTickets = (page: number, bookingId?: string) =>
  api.get<Page<Ticket>>("/api/tickets/", { page, page_size: 12, booking_id: bookingId });
export const fetchQr = (ticketId: string) => api.blob(`/api/tickets/${ticketId}/qr/`);
