import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Badge, Button, Card, Input, PageHeader, QueryView, Select } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import type { EventSummary, Staff } from "../../types/api";
import { createStaff, listOwnEvents, listStaff, setStaffEvents } from "./api";

function Assignments({ staff, events }: { staff: Staff; events: EventSummary[] }) {
  const queryClient = useQueryClient();
  const [selected, setSelected] = useState<string[]>(staff.event_ids);
  const save = useMutation({
    mutationFn: () => setStaffEvents(staff.id, selected),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["staff"] }),
  });

  const toggle = (id: string) =>
    setSelected((current) => (current.includes(id) ? current.filter((x) => x !== id) : [...current, id]));

  return (
    <div className="mt-3 border-t border-slate-100 pt-3">
      <p className="mb-2 text-sm font-medium text-slate-700">Assigned events</p>
      {events.length === 0 && <p className="text-sm text-slate-500">Create an event first.</p>}
      <div className="space-y-1">
        {events.map((e) => (
          <label key={e.id} className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={selected.includes(e.id)} onChange={() => toggle(e.id)} />
            {e.title}
          </label>
        ))}
      </div>
      {save.isError && <Alert tone="error">{errorMessage(save.error)}</Alert>}
      {save.isSuccess && <p className="mt-2 text-sm text-green-700">Assignments saved.</p>}
      <Button className="mt-3" variant="secondary" loading={save.isPending} onClick={() => save.mutate()}>
        Save assignments
      </Button>
    </div>
  );
}

export function StaffPage() {
  const queryClient = useQueryClient();
  const [form, setForm] = useState({ full_name: "", email: "", password: "", role: "pos" });
  const staff = useQuery({ queryKey: ["staff"], queryFn: listStaff });
  const events = useQuery({ queryKey: ["own-events", "all"], queryFn: () => listOwnEvents(1) });

  const create = useMutation({
    mutationFn: createStaff,
    onSuccess: () => {
      setForm({ full_name: "", email: "", password: "", role: "pos" });
      void queryClient.invalidateQueries({ queryKey: ["staff"] });
    },
  });
  const set = (key: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [key]: e.target.value }));

  const submit = (e: FormEvent) => {
    e.preventDefault();
    create.mutate(form);
  };

  return (
    <>
      <PageHeader title="Staff" />
      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <h2 className="mb-3 font-semibold">Add POS or scanner account</h2>
          <form onSubmit={submit} className="space-y-3">
            {create.isError && <Alert tone="error">{errorMessage(create.error)}</Alert>}
            <Input label="Full name" required value={form.full_name} onChange={set("full_name")} />
            <Input label="Email" type="email" required value={form.email} onChange={set("email")} />
            <Input label="Password" type="password" minLength={8} required value={form.password} onChange={set("password")} />
            <Select label="Role" value={form.role} onChange={set("role")}>
              <option value="pos">Point of sale</option>
              <option value="scanner">Scanner</option>
            </Select>
            <Button type="submit" loading={create.isPending}>
              Create account
            </Button>
          </form>
        </Card>
        <div className="space-y-3">
          <QueryView query={staff} empty={(d) => d.items.length === 0} emptyText="No staff accounts yet.">
            {(page) =>
              page.items.map((s) => (
                <Card key={s.id}>
                  <div className="flex items-center justify-between">
                    <div>
                      <p className="font-medium">{s.full_name}</p>
                      <p className="text-sm text-slate-500">{s.email}</p>
                    </div>
                    <Badge status={s.role === "pos" ? "active" : "valid"} />
                  </div>
                  <QueryView query={events}>{(list) => <Assignments staff={s} events={list.items} />}</QueryView>
                </Card>
              ))
            }
          </QueryView>
        </div>
      </div>
    </>
  );
}
