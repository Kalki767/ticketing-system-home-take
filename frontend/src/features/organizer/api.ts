import { api } from "../../lib/api";
import type {
  Balance,
  EventSummary,
  Page,
  Payout,
  PayoutAccount,
  Staff,
  TicketType,
  Transaction,
} from "../../types/api";

export interface EventInput {
  title: string;
  description: string;
  category: string;
  venue: string;
  image_url: string;
  starts_at: string;
  ends_at: string;
}

export interface TicketTypeInput {
  name: string;
  price_cents: number;
  total_quantity: number;
  sale_starts_at: string;
  sale_ends_at: string;
  max_per_purchase: number;
}

export const listOwnEvents = (page: number) =>
  api.get<Page<EventSummary>>("/api/organizer/events/", { page, page_size: 10 });
export const createEvent = (input: EventInput) => api.post<EventSummary>("/api/events/", input);
export const updateEvent = (id: string, input: EventInput) => api.patch<EventSummary>(`/api/events/${id}/`, input);
export const publishEvent = (id: string) => api.post<EventSummary>(`/api/events/${id}/publish/`);
export const cancelEvent = (id: string) => api.post<EventSummary>(`/api/events/${id}/cancel/`);

export const createTicketType = (eventId: string, input: TicketTypeInput) =>
  api.post<TicketType>(`/api/events/${eventId}/ticket-types/`, input);
export const updateTicketType = (id: string, input: Partial<TicketTypeInput>) =>
  api.patch<TicketType>(`/api/ticket-types/${id}/`, input);

export const listStaff = () => api.get<Page<Staff>>("/api/organizer/staff/", { page_size: 100 });
export const createStaff = (input: { email: string; password: string; full_name: string; role: string }) =>
  api.post<Staff>("/api/organizer/staff/", input);
export const setStaffEvents = (id: string, eventIds: string[]) =>
  api.put<Staff>(`/api/organizer/staff/${id}/events/`, { event_ids: eventIds });

export const getBalance = () => api.get<Balance>("/api/organizer/balance/");
export const listTransactions = (page: number) =>
  api.get<Page<Transaction>>("/api/organizer/transactions/", { page, page_size: 10 });

export const listPayoutAccounts = () => api.get<PayoutAccount[]>("/api/organizer/payout-accounts/");
export const createPayoutAccount = (input: { bank_name: string; account_name: string; account_number: string }) =>
  api.post<PayoutAccount>("/api/organizer/payout-accounts/", input);
export const listOwnPayouts = (page: number) =>
  api.get<Page<Payout>>("/api/organizer/payouts/", { page, page_size: 10 });
export const requestPayout = (input: { payout_account_id: string; amount_cents: number }) =>
  api.post<Payout>("/api/organizer/payouts/", input);
