import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import type { Booking, Payment } from "../types/api";
import { apiError, mockApi } from "./mockApi";
import { event, page, pendingBooking, regular } from "./fixtures";
import { renderApp, userFor } from "./render";

const payment: Payment = {
  id: "pay-1",
  booking_id: pendingBooking.id,
  method: "online_simulated",
  status: "pending",
  amount_cents: pendingBooking.total_cents,
  created_at: "2030-01-01T10:01:00Z",
};

function bookingRoutes() {
  let booking: Booking = pendingBooking;
  return {
    "GET /api/auth/me/": { body: userFor("attendee") },
    "GET /api/events/ev-1/": { body: event },
    "GET /api/events/ev-1/ticket-types/": { body: [regular] },
    "POST /api/bookings/": () => ({ status: 201, body: pendingBooking }),
    "GET /api/bookings/bk-1/": () => ({ body: booking }),
    "POST /api/bookings/bk-1/payments/": () => {
      booking = { ...booking, payment };
      return { status: 201, body: payment };
    },
    "POST /api/payments/pay-1/simulate/": (call: { body: unknown }) => {
      const success = (call.body as { result: string }).result === "success";
      booking = {
        ...booking,
        status: success ? "confirmed" : "cancelled",
        payment: { ...payment, status: success ? "succeeded" : "failed" },
      };
      return { body: booking };
    },
    "GET /api/bookings/": { body: page([pendingBooking]) },
  };
}

describe("online booking and payment", () => {
  it("books tickets, pays and shows the confirmation", async () => {
    const api = mockApi(bookingRoutes());
    renderApp("/events/ev-1", "attendee");

    await userEvent.click(await screen.findByRole("button", { name: "Increase Regular" }));
    await userEvent.click(screen.getByRole("button", { name: "Increase Regular" }));
    await userEvent.click(screen.getByRole("button", { name: "Book tickets" }));

    expect(api.called("POST", "/api/bookings/")[0]?.body).toEqual({
      event_id: "ev-1",
      items: [{ ticket_type_id: "tt-regular", quantity: 2 }],
    });

    await userEvent.click(await screen.findByRole("button", { name: /Pay .*1,000\.00/ }));
    await userEvent.click(await screen.findByRole("button", { name: "Simulate successful payment" }));

    expect(await screen.findByText(/Payment received/)).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "view my tickets" })).toBeInTheDocument();
  });

  it("explains that a failed payment cancels the booking", async () => {
    mockApi(bookingRoutes());
    renderApp("/bookings/bk-1", "attendee");

    await userEvent.click(await screen.findByRole("button", { name: /Pay / }));
    await userEvent.click(await screen.findByRole("button", { name: "Simulate failed payment" }));

    expect(await screen.findByText(/payment failed, so the booking was cancelled/)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Pay / })).not.toBeInTheDocument();
  });

  it("shows the server message when tickets are no longer available", async () => {
    mockApi({
      ...bookingRoutes(),
      "POST /api/bookings/": apiError(409, "conflict", "not enough tickets available for Regular"),
    });
    renderApp("/events/ev-1", "attendee");

    await userEvent.click(await screen.findByRole("button", { name: "Increase Regular" }));
    await userEvent.click(screen.getByRole("button", { name: "Book tickets" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("not enough tickets available for Regular");
  });
});
