import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Booking } from "../types/api";
import { event, page, pendingBooking, regular, ticket } from "./fixtures";
import { apiError, mockApi } from "./mockApi";
import { renderApp, userFor } from "./render";

const sale: Booking = { ...pendingBooking, id: "sale-1", reference: "BK-POS00001", channel: "pos", status: "confirmed", customer_name: "Walk-in" };

const routes = {
  "GET /api/auth/me/": { body: userFor("pos") },
  "GET /api/staff/events/": { body: [event] },
  "GET /api/events/ev-1/ticket-types/": { body: [regular] },
  "GET /api/pos/sales/": { body: page([]) },
  "GET /api/tickets/": { body: page([ticket]) },
  "GET /api/tickets/tk-1/qr/": { body: new Blob(["png"], { type: "image/png" }) },
};

beforeEach(() => {
  URL.createObjectURL = vi.fn(() => "blob:qr");
  URL.revokeObjectURL = vi.fn();
});

async function selectTwoTickets() {
  await userEvent.selectOptions(await screen.findByLabelText("Event"), "ev-1");
  await userEvent.click(await screen.findByRole("button", { name: "Increase Regular" }));
  await userEvent.click(screen.getByRole("button", { name: "Increase Regular" }));
}

describe("point of sale", () => {
  it("records a cash sale and shows the issued tickets", async () => {
    const api = mockApi({ ...routes, "POST /api/pos/sales/": { status: 201, body: sale } });
    renderApp("/pos", "pos");

    await selectTwoTickets();
    await userEvent.type(screen.getByLabelText("Customer name (optional)"), "Walk-in");
    await userEvent.click(screen.getByRole("button", { name: "Record cash sale" }));

    expect(await screen.findByText(/Sale BK-POS00001 recorded/)).toBeInTheDocument();
    expect(await screen.findByText("TKT-12345678")).toBeInTheDocument();
    expect(api.called("POST", "/api/pos/sales/")[0]?.body).toEqual({
      event_id: "ev-1",
      items: [{ ticket_type_id: "tt-regular", quantity: 2 }],
      customer_name: "Walk-in",
    });
  });

  it("shows the server error when the sale is rejected", async () => {
    mockApi({ ...routes, "POST /api/pos/sales/": apiError(409, "conflict", "not enough tickets available for Regular") });
    renderApp("/pos", "pos");

    await selectTwoTickets();
    await userEvent.click(screen.getByRole("button", { name: "Record cash sale" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("not enough tickets available for Regular");
  });

  it("explains when no events are assigned", async () => {
    mockApi({ ...routes, "GET /api/staff/events/": { body: [] } });
    renderApp("/pos", "pos");

    expect(await screen.findByText("No events are assigned to you.")).toBeInTheDocument();
  });
});
