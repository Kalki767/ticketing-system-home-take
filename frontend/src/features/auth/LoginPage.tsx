import { useState, type FormEvent } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import { useAuth } from "../../auth/AuthProvider";
import { Alert, Button, Input } from "../../components/ui";
import { errorMessage } from "../../lib/api";
import { AuthLayout } from "./AuthLayout";
import { login } from "./api";

export function LoginPage() {
  const { user, signIn } = useAuth();
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");

  const mutation = useMutation({
    mutationFn: login,
    onSuccess: (session) => {
      signIn(session);
      navigate("/dashboard", { replace: true });
    },
  });

  if (user) return <Navigate to="/dashboard" replace />;

  const submit = (e: FormEvent) => {
    e.preventDefault();
    mutation.mutate({ email, password });
  };

  return (
    <AuthLayout title="Sign in">
      <form onSubmit={submit} className="space-y-4">
        {mutation.isError && <Alert tone="error">{errorMessage(mutation.error)}</Alert>}
        <Input label="Email" type="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
        <Input label="Password" type="password" required value={password} onChange={(e) => setPassword(e.target.value)} />
        <Button type="submit" loading={mutation.isPending} className="w-full">
          Sign in
        </Button>
      </form>
      <p className="mt-4 text-center text-sm text-slate-600">
        No account?{" "}
        <Link to="/register" className="font-medium text-indigo-600">
          Register
        </Link>
      </p>
    </AuthLayout>
  );
}
