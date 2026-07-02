import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import * as whApi from "@/services/warehouses";
import { errMessage } from "@/services/api";
import type { WarehouseInput } from "@/services/warehouses";

export function useWarehouses() {
  return useQuery({ queryKey: ["warehouses"], queryFn: whApi.listWarehouses });
}

function useWhMutation<T extends unknown[]>(fn: (...args: T) => Promise<unknown>, msg: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (args: T) => fn(...args),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["warehouses"] });
      qc.invalidateQueries({ queryKey: ["locations"] }); // branch name shows on locations
      toast.success(msg);
    },
    onError: (e) => toast.error(errMessage(e)),
  });
}

export function useCreateWarehouse() {
  return useWhMutation<[WarehouseInput]>(whApi.createWarehouse, "Branch created");
}

export function useUpdateWarehouse() {
  return useWhMutation<[string, WarehouseInput]>(whApi.updateWarehouse, "Branch updated");
}

export function useDeleteWarehouse() {
  return useWhMutation<[string]>(whApi.deleteWarehouse, "Branch deleted");
}
