import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { tokenStore } from "../lib/api";
import { event, page } from "./fixtures";
import { apiError, mockApi } from "./mockApi";
import { renderApp, userFor } from "./render";

describe("API error handling", () => {
  it("shows the server message on failed login", async () => {
    mockApi({ "POST /api/auth/login/": apiError(401, "unauthorized", "invalid email or password") });
    renderApp("/login");

    await userEvent.type(screen.getByLabelText("Email"), "ann@example.com");
    await userEvent.type(screen.getByLabelText("Password"), "wrong-password");
    await userEvent.click(screen.getByRole("button", { name: "Sign in" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("invalid email or password");
  });

  it("offers a retry when loading fails and recovers", async () => {
    let fail = true;
    mockApi({
      "GET /api/auth/me/": { body: userFor("attendee") },
      "GET /api/events/": () => (fail ? apiError(500, "internal_error", "internal server error") : { body: page([event]) }),
    });
    renderApp("/events", "attendee");

    expect(await screen.findByRole("alert")).toHaveTextContent("internal server error");
    fail = false;
    await userEvent.click(screen.getByRole("button", { name: "Retry" }));

    expect(await screen.findByText("Addis Jazz Night")).toBeInTheDocument();
  });

  it("reports an unreachable server", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")));
    renderApp("/login");

    await userEvent.type(screen.getByLabelText("Email"), "ann@example.com");
    await userEvent.type(screen.getByLabelText("Password"), "password123");
    await userEvent.click(screen.getByRole("button", { name: "Sign in" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(/Cannot reach the server/);
  });

  it("signs the user out when the session expires", async () => {
    mockApi({
      "GET /api/auth/me/": { body: userFor("attendee") },
      "GET /api/events/": apiError(401, "unauthorized", "token expired"),
    });
    renderApp("/events", "attendee");

    expect(await screen.findByRole("button", { name: "Sign in" })).toBeInTheDocument();
    expect(tokenStore.get()).toBeNull();
  });

  it("redirects other roles away from pages they cannot use", async () => {
    mockApi({
      "GET /api/auth/me/": { body: userFor("attendee") },
      "GET /api/dashboard/": { body: { role: "attendee", attendee: { bookings: 0, tickets: 0 } } },
    });
    renderApp("/admin/payouts", "attendee");

    expect(await screen.findByText(/Welcome, Test attendee/)).toBeInTheDocument();
  });
});
