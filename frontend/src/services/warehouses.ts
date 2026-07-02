import api from "./api";
import type { ApiEnvelope, Warehouse } from "@/types";

export interface WarehouseInput {
  code: string;
  name: string;
  city: string;
}

export async function listWarehouses(): Promise<Warehouse[]> {
  const { data } = await api.get<ApiEnvelope<Warehouse[]>>("/warehouses");
  return data.data;
}

export async function createWarehouse(input: WarehouseInput): Promise<Warehouse> {
  const { data } = await api.post<ApiEnvelope<Warehouse>>("/warehouses", input);
  return data.data;
}

export async function updateWarehouse(id: string, input: WarehouseInput): Promise<Warehouse> {
  const { data } = await api.put<ApiEnvelope<Warehouse>>(`/warehouses/${id}`, input);
  return data.data;
}

export async function deleteWarehouse(id: string): Promise<void> {
  await api.delete(`/warehouses/${id}`);
}
