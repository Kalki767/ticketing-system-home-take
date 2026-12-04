import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Button, Input, QueryView, Select } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { formatMoney, toCents } from "../../lib/format";
import { getBalance, listPayoutAccounts, requestPayout } from "./api";

export function PayoutRequestForm() {
  const queryClient = useQueryClient();
  const [accountId, setAccountId] = useState("");
  const [amount, setAmount] = useState("");
  const [formError, setFormError] = useState<string | null>(null);
  const accounts = useQuery({ queryKey: ["payout-accounts"], queryFn: listPayoutAccounts });
  const balance = useQuery({ queryKey: ["balance"], queryFn: getBalance });

  const request = useMutation({
    mutationFn: requestPayout,
    onSuccess: () => {
      setAmount("");
      void queryClient.invalidateQueries({ queryKey: ["balance"] });
      void queryClient.invalidateQueries({ queryKey: ["payouts"] });
    },
  });

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const cents = toCents(amount);
    if (!accountId) return setFormError("Choose a payout account.");
    if (cents === null || cents <= 0) return setFormError("Enter an amount greater than zero.");
    if (balance.data && cents > balance.data.available_cents) {
      return setFormError(`Amount exceeds your available balance of ${formatMoney(balance.data.available_cents)}.`);
    }
    setFormError(null);
    request.mutate({ payout_account_id: accountId, amount_cents: cents });
  };

  return (
    <QueryView query={accounts} empty={(d) => d.length === 0} emptyText="Add a payout account to request a payout.">
      {(list) => (
        <form onSubmit={submit} className="space-y-3">
          {balance.data && (
            <p className="text-sm text-slate-600">
              Available: <strong>{formatMoney(balance.data.available_cents)}</strong>
            </p>
          )}
          {(formError ?? request.error) && <Alert tone="error">{formError ?? errorMessage(request.error)}</Alert>}
          {request.isSuccess && <Alert tone="success">Payout request submitted for review.</Alert>}
          <Select label="Payout account" value={accountId} onChange={(e) => setAccountId(e.target.value)}>
            <option value="">Select an account</option>
            {list.map((a) => (
              <option key={a.id} value={a.id}>
                {a.bank_name} {a.account_number_masked}
              </option>
            ))}
          </Select>
          <Input label="Amount" type="number" min="0" step="0.01" value={amount} onChange={(e) => setAmount(e.target.value)} />
          <Button type="submit" loading={request.isPending}>
            Request payout
          </Button>
        </form>
      )}
    </QueryView>
  );
}
