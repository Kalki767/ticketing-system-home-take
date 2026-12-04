import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { event, page, regular, soldOut } from "./fixtures";
import { mockApi } from "./mockApi";
import { renderApp, userFor } from "./render";

const session = { "GET /api/auth/me/": { body: userFor("attendee") } };

describe("event browsing", () => {
  it("lists published events and searches by title", async () => {
    const api = mockApi({
      ...session,
      "GET /api/events/": (call) => ({
        body: page(call.query.get("q") === "nothing" ? [] : [event]),
      }),
    });
    renderApp("/events", "attendee");

    expect(await screen.findByText("Addis Jazz Night")).toBeInTheDocument();
    await userEvent.type(screen.getByLabelText("Search"), "nothing");

    expect(await screen.findByText("No events match your filters.")).toBeInTheDocument();
    expect(api.called("GET", "/api/events/").some((c) => c.query.get("q") === "nothing")).toBe(true);
  });

  it("shows a loading state before events arrive", async () => {
    let release: () => void = () => {};
    const gate = new Promise<void>((resolve) => (release = resolve));
    mockApi({
      ...session,
      "GET /api/events/": async () => {
        await gate;
        return { body: page([event]) };
      },
    });
    renderApp("/events", "attendee");

    await screen.findByText("Upcoming events");
    expect(screen.getByRole("status", { name: "Loading" })).toBeInTheDocument();
    release();
    expect(await screen.findByText("Addis Jazz Night")).toBeInTheDocument();
  });
});

describe("ticket selection", () => {
  const routes = {
    ...session,
    "GET /api/events/ev-1/": { body: event },
    "GET /api/events/ev-1/ticket-types/": { body: [regular, soldOut] },
  };

  it("updates the total and respects the per-purchase limit", async () => {
    mockApi(routes);
    renderApp("/events/ev-1", "attendee");
    await screen.findByText("Regular");

    const increase = screen.getByRole("button", { name: "Increase Regular" });
    await userEvent.click(increase);
    await userEvent.click(increase);
    expect(screen.getByLabelText("Regular quantity")).toHaveTextContent("2");
    expect(screen.getByText(/1,000\.00/)).toBeInTheDocument();

    await userEvent.click(increase);
    expect(increase).toBeDisabled();
  });

  it("marks sold out ticket types as unavailable", async () => {
    mockApi(routes);
    renderApp("/events/ev-1", "attendee");

    expect(await screen.findByText("Sold out")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Increase VIP" })).not.toBeInTheDocument();
  });

  it("keeps booking disabled until tickets are selected", async () => {
    mockApi(routes);
    renderApp("/events/ev-1", "attendee");
    const book = await screen.findByRole("button", { name: "Book tickets" });
    expect(book).toBeDisabled();

    await userEvent.click(screen.getByRole("button", { name: "Increase Regular" }));
    await waitFor(() => expect(book).toBeEnabled());
  });
});
