import api from "./api";
import type { ApiEnvelope, Item, ItemFilters, ItemInput, Meta, Stats } from "@/types";

export async function listItems(filters: ItemFilters): Promise<{ items: Item[]; meta: Meta }> {
  const { data } = await api.get<ApiEnvelope<Item[]>>("/items", { params: filters });
  return { items: data.data, meta: data.meta! };
}

export async function getItem(id: string): Promise<Item> {
  const { data } = await api.get<ApiEnvelope<Item>>(`/items/${id}`);
  return data.data;
}

export async function getStats(): Promise<Stats> {
  const { data } = await api.get<ApiEnvelope<Stats>>("/items/stats");
  return data.data;
}

export async function createItem(input: ItemInput): Promise<Item> {
  const { data } = await api.post<ApiEnvelope<Item>>("/items", input);
  return data.data;
}

export async function updateItem(id: string, input: ItemInput): Promise<Item> {
  const { data } = await api.put<ApiEnvelope<Item>>(`/items/${id}`, input);
  return data.data;
}

export async function deleteItem(id: string): Promise<void> {
  await api.delete(`/items/${id}`);
}
