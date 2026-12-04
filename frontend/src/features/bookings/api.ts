import { api } from "../../lib/api";
import type { Booking, BookingItemInput, Page, Payment } from "../../types/api";

export const createBooking = (input: { event_id: string; items: BookingItemInput[] }) =>
  api.post<Booking>("/api/bookings/", input);
export const listBookings = (page: number) => api.get<Page<Booking>>("/api/bookings/", { page, page_size: 10 });
export const getBooking = (id: string) => api.get<Booking>(`/api/bookings/${id}/`);
export const cancelBooking = (id: string) => api.post<Booking>(`/api/bookings/${id}/cancel/`);
export const initiatePayment = (bookingId: string) => api.post<Payment>(`/api/bookings/${bookingId}/payments/`);
export const simulatePayment = (paymentId: string, result: "success" | "failure") =>
  api.post<Booking>(`/api/payments/${paymentId}/simulate/`, { result });
