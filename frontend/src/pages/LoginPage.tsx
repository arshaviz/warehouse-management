import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { Warehouse } from "lucide-react";
import { useAuth } from "@/context/AuthContext";
import { errMessage } from "@/services/api";
import { Button, Field, Input } from "@/components/ui";

export default function LoginPage() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      await login(username, password);
      navigate("/");
    } catch (err) {
      setError(errMessage(err, "Invalid username or password"));
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="grid min-h-[100dvh] place-items-center bg-zinc-50 p-4">
      <div className="w-full max-w-sm rounded-xl border border-zinc-200 bg-white p-8 shadow-sm">
        <div className="mb-6 flex items-center gap-2">
          <span className="grid h-8 w-8 place-items-center rounded-lg bg-brand text-white">
            <Warehouse size={18} />
          </span>
          <span className="font-semibold tracking-tight text-zinc-900">WAREHOUSE</span>
        </div>
        <h1 className="text-xl font-semibold text-zinc-900">Sign in</h1>
        <p className="mb-6 text-sm text-zinc-500">Warehouse Item Management</p>

        <form onSubmit={onSubmit} className="space-y-4">
          <Field label="Username">
            <Input
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="admin"
              autoFocus
            />
          </Field>
          <Field label="Password" error={error}>
            <Input type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
          </Field>
          <Button type="submit" className="w-full" loading={loading}>
            Sign in
          </Button>
        </form>

        <div className="mt-6 rounded-lg border border-zinc-200 bg-zinc-50 p-3 text-xs text-zinc-500">
          <span className="font-mono">Demo — admin / admin123 · staff / staff123</span>
        </div>
      </div>
    </div>
  );
}
