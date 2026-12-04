export type Role = "admin" | "organizer" | "attendee" | "pos" | "scanner";
export type UserStatus = "pending" | "active" | "rejected";
export type EventStatus = "draft" | "published" | "cancelled";
export type EventCategory = "concert" | "conference" | "workshop" | "sports" | "other";
export type BookingStatus = "pending" | "confirmed" | "cancelled";
export type PaymentStatus = "pending" | "succeeded" | "failed";
export type TicketStatus = "valid" | "used" | "cancelled";
export type PayoutStatus = "pending" | "approved" | "rejected";

export interface Page<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}

export interface User {
  id: string;
  email: string;
  full_name: string;
  role: Role;
  status: UserStatus;
}

export interface Session {
  token: string;
  user: User;
}

export interface Organizer {
  id: string;
  email: string;
  full_name: string;
  status: UserStatus;
  organization_name: string;
  phone: string;
}

export interface EventSummary {
  id: string;
  organizer_id: string;
  title: string;
  description: string;
  category: EventCategory;
  venue: string;
  image_url: string;
  starts_at: string;
  ends_at: string;
  status: EventStatus;
}

export interface TicketType {
  id: string;
  event_id: string;
  name: string;
  price_cents: number;
  total_quantity: number;
  sold_quantity: number;
  available_quantity: number;
  sale_starts_at: string;
  sale_ends_at: string;
  max_per_purchase: number;
}

export interface BookingItem {
  ticket_type_id: string;
  ticket_type_name: string;
  quantity: number;
  unit_price_cents: number;
  subtotal_cents: number;
}

export interface Payment {
  id: string;
  booking_id: string;
  method: string;
  status: PaymentStatus;
  amount_cents: number;
  created_at: string;
}

export interface Booking {
  id: string;
  reference: string;
  event_id: string;
  event_title: string;
  channel: "online" | "pos";
  status: BookingStatus;
  total_cents: number;
  customer_name: string;
  items: BookingItem[];
  payment: Payment | null;
  created_at: string;
}

export interface Ticket {
  id: string;
  number: string;
  code?: string;
  status: TicketStatus;
  booking_id: string;
  booking_reference: string;
  event_id: string;
  event_title: string;
  venue: string;
  starts_at: string;
  ticket_type_name: string;
}

export interface Validation {
  result: "checked_in";
  checked_in_at: string;
  ticket: Ticket;
}

export interface CheckIn {
  id: string;
  ticket_id: string;
  ticket_number: string;
  ticket_type_name: string;
  event_id: string;
  scanner_name: string;
  checked_in_at: string;
}

export interface Staff {
  id: string;
  email: string;
  full_name: string;
  role: "pos" | "scanner";
  event_ids: string[];
  created_at: string;
}

export interface Balance {
  gross_cents: number;
  online_sales_cents: number;
  pos_sales_cents: number;
  platform_fee_cents: number;
  net_cents: number;
  paid_out_cents: number;
  pending_payout_cents: number;
  available_cents: number;
}

export interface OrganizerBalance extends Balance {
  organizer_id: string;
  organization_name: string;
}

export interface Transaction {
  id: string;
  type: "sale" | "platform_fee" | "payout";
  amount_cents: number;
  booking_reference?: string;
  payout_request_id?: string | null;
  created_at: string;
}

export interface PayoutAccount {
  id: string;
  bank_name: string;
  account_name: string;
  account_number_masked: string;
  created_at: string;
}

export interface Payout {
  id: string;
  organizer_id: string;
  organization_name: string;
  payout_account_id: string;
  bank_name: string;
  account_last4: string;
  amount_cents: number;
  status: PayoutStatus;
  admin_notes: string;
  reviewed_at: string | null;
  created_at: string;
}

export interface PayoutCounts {
  pending: number;
  approved: number;
  rejected: number;
}

export interface Dashboard {
  role: Role;
  organizer?: { total_events: number; tickets_sold: number; finance: Balance; payouts: PayoutCounts };
  admin?: {
    total_organizers: number;
    total_events: number;
    tickets_sold: number;
    finance: Balance;
    payouts: PayoutCounts;
  };
  attendee?: { bookings: number; tickets: number };
  pos?: { sales: number; tickets_sold: number; cash_cents: number };
  scanner?: { assigned_events: number; check_ins: number };
}

export interface Settings {
  fee_basis_points: number;
}

export interface BookingItemInput {
  ticket_type_id: string;
  quantity: number;
}
