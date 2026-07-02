import api from "./api";
import type { ApiEnvelope, Meta, Request, RequestInput } from "@/types";

export async function listRequests(params: {
  status?: string;
  page?: number;
  limit?: number;
}): Promise<{ requests: Request[]; meta: Meta }> {
  const { data } = await api.get<ApiEnvelope<Request[]>>("/requests", { params });
  return { requests: data.data, meta: data.meta! };
}

export async function createRequest(input: RequestInput): Promise<Request> {
  const { data } = await api.post<ApiEnvelope<Request>>("/requests", input);
  return data.data;
}

export async function approveRequest(id: string): Promise<void> {
  await api.post(`/requests/${id}/approve`);
}

export async function rejectRequest(id: string): Promise<void> {
  await api.post(`/requests/${id}/reject`);
}
