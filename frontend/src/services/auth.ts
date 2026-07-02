import api from "./api";
import type { ApiEnvelope, User } from "@/types";

export async function login(username: string, password: string): Promise<{ token: string; user: User }> {
  const { data } = await api.post<ApiEnvelope<{ token: string; user: User }>>("/auth/login", {
    username,
    password,
  });
  return data.data;
}
