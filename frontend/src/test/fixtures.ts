import type { Balance, Booking, EventSummary, Ticket, TicketType } from "../types/api";

export const event: EventSummary = {
  id: "ev-1",
  organizer_id: "org-1",
  title: "Addis Jazz Night",
  description: "An evening of live jazz.",
  category: "concert",
  venue: "Skylight Hall",
  image_url: "",
  starts_at: "2030-12-11T14:00:00Z",
  ends_at: "2030-12-11T20:00:00Z",
  status: "published",
};

const window = { sale_starts_at: "2020-01-01T00:00:00Z", sale_ends_at: "2031-01-01T00:00:00Z" };

export const regular: TicketType = {
  id: "tt-regular",
  event_id: event.id,
  name: "Regular",
  price_cents: 50_000,
  total_quantity: 100,
  sold_quantity: 10,
  available_quantity: 90,
  max_per_purchase: 3,
  ...window,
};

export const soldOut: TicketType = {
  ...regular,
  id: "tt-vip",
  name: "VIP",
  price_cents: 150_000,
  sold_quantity: 20,
  total_quantity: 20,
  available_quantity: 0,
};

export const pendingBooking: Booking = {
  id: "bk-1",
  reference: "BK-ABCD1234",
  event_id: event.id,
  event_title: event.title,
  channel: "online",
  status: "pending",
  total_cents: 100_000,
  customer_name: "",
  items: [{ ticket_type_id: regular.id, ticket_type_name: "Regular", quantity: 2, unit_price_cents: 50_000, subtotal_cents: 100_000 }],
  payment: null,
  created_at: "2030-01-01T10:00:00Z",
};

export const ticket: Ticket = {
  id: "tk-1",
  number: "TKT-12345678",
  code: "ABCDEFGHJKLMNPQRSTUV",
  status: "valid",
  booking_id: pendingBooking.id,
  booking_reference: pendingBooking.reference,
  event_id: event.id,
  event_title: event.title,
  venue: event.venue,
  starts_at: event.starts_at,
  ticket_type_name: "Regular",
};

export const balance: Balance = {
  gross_cents: 1_000_000,
  online_sales_cents: 800_000,
  pos_sales_cents: 200_000,
  platform_fee_cents: 50_000,
  net_cents: 950_000,
  paid_out_cents: 0,
  pending_payout_cents: 0,
  available_cents: 950_000,
};

export const page = <T,>(items: T[]) => ({ items, total: items.length, page: 1, page_size: 10 });
