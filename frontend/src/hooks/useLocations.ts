import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import * as locApi from "@/services/locations";
import { errMessage } from "@/services/api";
import type { LocationInput } from "@/types";

export function useLocations() {
  return useQuery({ queryKey: ["locations"], queryFn: locApi.listLocations });
}

function useLocMutation<T extends unknown[]>(fn: (...args: T) => Promise<unknown>, msg: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (args: T) => fn(...args),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["locations"] });
      qc.invalidateQueries({ queryKey: ["stats"] });
      toast.success(msg);
    },
    onError: (e) => toast.error(errMessage(e)),
  });
}

export function useCreateLocation() {
  return useLocMutation<[LocationInput]>(locApi.createLocation, "Location created");
}

export function useUpdateLocation() {
  return useLocMutation<[string, LocationInput]>(locApi.updateLocation, "Location updated");
}

export function useDeleteLocation() {
  return useLocMutation<[string]>(locApi.deleteLocation, "Location deleted");
}
