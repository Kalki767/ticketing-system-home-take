import { useState, type FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Alert, Button, Input } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { createPayoutAccount } from "./api";

const empty = { bank_name: "", account_name: "", account_number: "" };

export function PayoutAccountForm() {
  const queryClient = useQueryClient();
  const [form, setForm] = useState(empty);
  const create = useMutation({
    mutationFn: createPayoutAccount,
    onSuccess: () => {
      setForm(empty);
      void queryClient.invalidateQueries({ queryKey: ["payout-accounts"] });
    },
  });
  const set = (key: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [key]: e.target.value }));

  const submit = (e: FormEvent) => {
    e.preventDefault();
    create.mutate(form);
  };

  return (
    <form onSubmit={submit} className="space-y-3">
      {create.isError && <Alert tone="error">{errorMessage(create.error)}</Alert>}
      <Input label="Bank name" required value={form.bank_name} onChange={set("bank_name")} />
      <Input label="Account name" required value={form.account_name} onChange={set("account_name")} />
      <Input label="Account number" required minLength={4} value={form.account_number} onChange={set("account_number")} />
      <Button type="submit" variant="secondary" loading={create.isPending}>
        Add account
      </Button>
    </form>
  );
}
