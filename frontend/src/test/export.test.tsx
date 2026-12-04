import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { balance, page } from "./fixtures";
import { apiError, mockApi } from "./mockApi";
import { renderApp, userFor } from "./render";

const routes = {
  "GET /api/auth/me/": { body: userFor("organizer") },
  "GET /api/organizer/balance/": { body: balance },
  "GET /api/organizer/transactions/": { body: page([]) },
};

beforeEach(() => {
  URL.createObjectURL = vi.fn(() => "blob:csv");
  URL.revokeObjectURL = vi.fn();
});

describe("CSV export", () => {
  it("downloads the transactions report", async () => {
    const click = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => {});
    const api = mockApi({
      ...routes,
      "GET /api/organizer/transactions/export/": { body: new Blob(["date,type\n"], { type: "text/csv" }) },
    });
    renderApp("/organizer/finance", "organizer");

    await userEvent.click(await screen.findByRole("button", { name: "Export CSV" }));

    await vi.waitFor(() => expect(click).toHaveBeenCalledOnce());
    expect(api.called("GET", "/api/organizer/transactions/export/")).toHaveLength(1);
    click.mockRestore();
  });

  it("shows an error when the export is rate limited", async () => {
    mockApi({
      ...routes,
      "GET /api/organizer/transactions/export/": apiError(429, "rate_limited", "too many requests, try again later"),
    });
    renderApp("/organizer/finance", "organizer");

    await userEvent.click(await screen.findByRole("button", { name: "Export CSV" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("too many requests, try again later");
  });
});
