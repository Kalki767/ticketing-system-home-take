import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Button, Input, QueryView } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { getSettings, updateSettings } from "./api";

function Form({ initialBasisPoints }: { initialBasisPoints: number }) {
  const queryClient = useQueryClient();
  const [percent, setPercent] = useState(String(initialBasisPoints / 100));
  const save = useMutation({
    mutationFn: updateSettings,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["settings"] }),
  });

  const submit = (e: FormEvent) => {
    e.preventDefault();
    save.mutate(Math.round(Number(percent) * 100));
  };

  return (
    <form onSubmit={submit} className="space-y-3">
      {save.isError && <Alert tone="error">{errorMessage(save.error)}</Alert>}
      {save.isSuccess && <Alert tone="success">Fee updated. It applies to future sales.</Alert>}
      <Input
        label="Platform fee (%)"
        type="number"
        min="0"
        max="100"
        step="0.01"
        required
        value={percent}
        onChange={(e) => setPercent(e.target.value)}
      />
      <Button type="submit" loading={save.isPending}>
        Save fee
      </Button>
    </form>
  );
}

export function FeeSettingsForm() {
  const settings = useQuery({ queryKey: ["settings"], queryFn: getSettings });
  return <QueryView query={settings}>{(s) => <Form initialBasisPoints={s.fee_basis_points} />}</QueryView>;
}
