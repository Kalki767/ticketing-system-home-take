import { useState, type FormEvent } from "react";
import { Alert, Button, Input, Select, Textarea } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { fromInputDateTime, toInputDateTime } from "../../lib/format";
import type { EventSummary } from "../../types/api";
import { categories } from "../events/categories";
import type { EventInput } from "./api";

interface Props {
  initial?: EventSummary;
  submitLabel: string;
  pending: boolean;
  error: unknown;
  onSubmit: (input: EventInput) => void;
}

export function EventForm({ initial, submitLabel, pending, error, onSubmit }: Props) {
  const [form, setForm] = useState({
    title: initial?.title ?? "",
    description: initial?.description ?? "",
    category: initial?.category ?? "concert",
    venue: initial?.venue ?? "",
    image_url: initial?.image_url ?? "",
    starts_at: initial ? toInputDateTime(initial.starts_at) : "",
    ends_at: initial ? toInputDateTime(initial.ends_at) : "",
  });
  const set = (key: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [key]: e.target.value }));

  const submit = (e: FormEvent) => {
    e.preventDefault();
    onSubmit({ ...form, starts_at: fromInputDateTime(form.starts_at), ends_at: fromInputDateTime(form.ends_at) });
  };

  return (
    <form onSubmit={submit} className="space-y-4">
      {error != null && <Alert tone="error">{errorMessage(error)}</Alert>}
      <Input label="Title" required value={form.title} onChange={set("title")} />
      <Textarea label="Description" value={form.description} onChange={set("description")} />
      <div className="grid gap-4 sm:grid-cols-2">
        <Select label="Category" value={form.category} onChange={set("category")}>
          {categories.map((c) => (
            <option key={c} value={c}>
              {c}
            </option>
          ))}
        </Select>
        <Input label="Venue" required value={form.venue} onChange={set("venue")} />
        <Input label="Starts at" type="datetime-local" required value={form.starts_at} onChange={set("starts_at")} />
        <Input label="Ends at" type="datetime-local" required value={form.ends_at} onChange={set("ends_at")} />
      </div>
      <Input label="Image URL" type="url" value={form.image_url} onChange={set("image_url")} />
      <Button type="submit" loading={pending}>
        {submitLabel}
      </Button>
    </form>
  );
}
