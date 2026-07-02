import api from "./api";
import type { ApiEnvelope, Location, LocationInput } from "@/types";

export async function listLocations(): Promise<Location[]> {
  const { data } = await api.get<ApiEnvelope<Location[]>>("/locations");
  return data.data;
}

export async function createLocation(input: LocationInput): Promise<Location> {
  const { data } = await api.post<ApiEnvelope<Location>>("/locations", input);
  return data.data;
}

export async function updateLocation(id: string, input: LocationInput): Promise<Location> {
  const { data } = await api.put<ApiEnvelope<Location>>(`/locations/${id}`, input);
  return data.data;
}

export async function deleteLocation(id: string): Promise<void> {
  await api.delete(`/locations/${id}`);
}
