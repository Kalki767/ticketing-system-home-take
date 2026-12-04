import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { page, ticket } from "./fixtures";
import { apiError, mockApi } from "./mockApi";
import { renderApp, userFor } from "./render";

const base = {
  "GET /api/auth/me/": { body: userFor("scanner") },
  "GET /api/check-ins/": { body: page([]) },
};

async function validate(code: string) {
  await userEvent.type(await screen.findByLabelText("Ticket code"), code);
  await userEvent.click(screen.getByRole("button", { name: "Validate" }));
}

describe("ticket validation", () => {
  it("confirms a valid ticket and sends the trimmed code", async () => {
    const api = mockApi({
      ...base,
      "POST /api/tickets/validate/": {
        body: { result: "checked_in", checked_in_at: "2030-12-11T14:05:00Z", ticket: { ...ticket, code: undefined } },
      },
    });
    renderApp("/scanner", "scanner");

    await validate("  ABCDEFGHJKLMNPQRSTUV ");

    expect(await screen.findByText(/Valid — Regular for Addis Jazz Night/)).toBeInTheDocument();
    expect(api.called("POST", "/api/tickets/validate/")[0]?.body).toEqual({ code: "ABCDEFGHJKLMNPQRSTUV" });
  });

  it.each([
    [409, "conflict", "ticket already used"],
    [404, "not_found", "ticket not found"],
    [403, "forbidden", "you are not assigned to this event"],
  ])("shows a clear result for a %i response", async (status, code, message) => {
    mockApi({ ...base, "POST /api/tickets/validate/": apiError(status, code, message) });
    renderApp("/scanner", "scanner");

    await validate("WRONGCODE");

    expect(await screen.findByRole("alert")).toHaveTextContent(message);
    expect(screen.queryByText(/Valid —/)).not.toBeInTheDocument();
  });
});
