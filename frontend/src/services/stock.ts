import api from "./api";
import type { ApiEnvelope, Meta, StockLine, Transaction } from "@/types";

export async function getStock(itemId: string): Promise<StockLine[]> {
  const { data } = await api.get<ApiEnvelope<StockLine[]>>(`/stock/${itemId}`);
  return data.data;
}

export async function getItemTransactions(itemId: string, page = 1, limit = 20): Promise<Transaction[]> {
  const { data } = await api.get<ApiEnvelope<Transaction[]>>(`/stock/${itemId}/transactions`, {
    params: { page, limit },
  });
  return data.data;
}

export async function receiveStock(input: { item_id: string; location_id: string; qty: number; note?: string }) {
  await api.post("/stock/receive", input);
}

export async function transferStock(input: {
  item_id: string;
  from_location_id: string;
  to_location_id: string;
  qty: number;
  note?: string;
}) {
  await api.post("/stock/transfer", input);
}

export async function adjustStock(input: { item_id: string; location_id: string; new_qty: number; note?: string }) {
  await api.post("/stock/adjust", input);
}

export async function issueStock(input: { item_id: string; location_id: string; qty: number; note?: string }) {
  await api.post("/stock/issue", input);
}

export async function getTransactions(params: {
  type?: string;
  item_id?: string;
  warehouse_id?: string;
  page?: number;
  limit?: number;
}): Promise<{ transactions: Transaction[]; meta: Meta }> {
  const { data } = await api.get<ApiEnvelope<Transaction[]>>("/transactions", { params });
  return { transactions: data.data, meta: data.meta! };
}
