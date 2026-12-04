import { useState, type FormEvent } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import { useAuth } from "../../auth/AuthProvider";
import { Alert, Button, Input, Select } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { AuthLayout } from "./AuthLayout";
import { register, registerOrganizer } from "./api";

type AccountType = "attendee" | "organizer";

export function RegisterPage() {
  const { user, signIn } = useAuth();
  const navigate = useNavigate();
  const [type, setType] = useState<AccountType>("attendee");
  const [form, setForm] = useState({ full_name: "", email: "", password: "", organization_name: "", phone: "" });
  const [submitted, setSubmitted] = useState(false);

  const set = (key: keyof typeof form) => (e: { target: { value: string } }) =>
    setForm((f) => ({ ...f, [key]: e.target.value }));

  const attendee = useMutation({
    mutationFn: register,
    onSuccess: (session) => {
      signIn(session);
      navigate("/dashboard", { replace: true });
    },
  });
  const organizer = useMutation({ mutationFn: registerOrganizer, onSuccess: () => setSubmitted(true) });
  const mutation = type === "attendee" ? attendee : organizer;

  if (user) return <Navigate to="/dashboard" replace />;

  if (submitted) {
    return (
      <AuthLayout title="Registration received">
        <Alert tone="success">Your organizer account is pending administrator approval. You can sign in once approved.</Alert>
        <Link to="/login" className="mt-4 block text-center text-sm font-medium text-indigo-600">
          Back to sign in
        </Link>
      </AuthLayout>
    );
  }

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const { full_name, email, password, organization_name, phone } = form;
    if (type === "attendee") attendee.mutate({ full_name, email, password });
    else organizer.mutate({ full_name, email, password, organization_name, phone });
  };

  return (
    <AuthLayout title="Create an account">
      <form onSubmit={submit} className="space-y-4">
        {mutation.isError && <Alert tone="error">{errorMessage(mutation.error)}</Alert>}
        <Select label="I am a" value={type} onChange={(e) => setType(e.target.value as AccountType)}>
          <option value="attendee">Attendee</option>
          <option value="organizer">Event organizer</option>
        </Select>
        <Input label="Full name" required value={form.full_name} onChange={set("full_name")} />
        <Input label="Email" type="email" required value={form.email} onChange={set("email")} />
        <Input label="Password" type="password" minLength={8} required value={form.password} onChange={set("password")} />
        {type === "organizer" && (
          <>
            <Input label="Organization name" required value={form.organization_name} onChange={set("organization_name")} />
            <Input label="Phone" value={form.phone} onChange={set("phone")} />
          </>
        )}
        <Button type="submit" loading={mutation.isPending} className="w-full">
          Register
        </Button>
      </form>
      <p className="mt-4 text-center text-sm text-slate-600">
        Already registered?{" "}
        <Link to="/login" className="font-medium text-indigo-600">
          Sign in
        </Link>
      </p>
    </AuthLayout>
  );
}
