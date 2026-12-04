import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import type { Payout, PayoutAccount } from "../types/api";
import { balance, page } from "./fixtures";
import { apiError, mockApi } from "./mockApi";
import { renderApp, userFor } from "./render";

const account: PayoutAccount = {
  id: "acc-1",
  bank_name: "Awash Bank",
  account_name: "Olive Events",
  account_number_masked: "****1234",
  created_at: "2030-01-01T00:00:00Z",
};

const payout: Payout = {
  id: "po-1",
  organizer_id: "org-1",
  organization_name: "Olive Events",
  payout_account_id: account.id,
  bank_name: account.bank_name,
  account_last4: "1234",
  amount_cents: 300_000,
  status: "pending",
  admin_notes: "",
  reviewed_at: null,
  created_at: "2030-01-02T00:00:00Z",
};

const routes = {
  "GET /api/auth/me/": { body: userFor("organizer") },
  "GET /api/organizer/payout-accounts/": { body: [account] },
  "GET /api/organizer/balance/": { body: balance },
  "GET /api/organizer/payouts/": { body: page([]) },
};

async function fillRequest(amount: string) {
  await userEvent.selectOptions(await screen.findByLabelText("Payout account"), "acc-1");
  await userEvent.type(screen.getByLabelText("Amount"), amount);
  await userEvent.click(screen.getByRole("button", { name: "Request payout" }));
}

describe("payout request", () => {
  it("submits the amount in cents", async () => {
    const api = mockApi({ ...routes, "POST /api/organizer/payouts/": { status: 201, body: payout } });
    renderApp("/organizer/payouts", "organizer");

    await fillRequest("3000");

    expect(await screen.findByText("Payout request submitted for review.")).toBeInTheDocument();
    expect(api.called("POST", "/api/organizer/payouts/")[0]?.body).toEqual({
      payout_account_id: "acc-1",
      amount_cents: 300_000,
    });
  });

  it("blocks amounts above the available balance without calling the API", async () => {
    const api = mockApi(routes);
    renderApp("/organizer/payouts", "organizer");
    await screen.findByText(/Available:/);

    await fillRequest("99999");

    expect(await screen.findByRole("alert")).toHaveTextContent(/exceeds your available balance/);
    expect(api.called("POST", "/api/organizer/payouts/")).toHaveLength(0);
  });

  it("shows the server error when the request is rejected", async () => {
    mockApi({ ...routes, "POST /api/organizer/payouts/": apiError(409, "conflict", "insufficient available balance") });
    renderApp("/organizer/payouts", "organizer");
    await screen.findByText(/Available:/);

    await fillRequest("100");

    expect(await screen.findByRole("alert")).toHaveTextContent("insufficient available balance");
  });
});
