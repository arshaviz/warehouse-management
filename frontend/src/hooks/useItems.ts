import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import * as itemsApi from "@/services/items";
import { errMessage } from "@/services/api";
import type { ItemFilters, ItemInput } from "@/types";

export function useItems(filters: ItemFilters) {
  return useQuery({
    queryKey: ["items", filters],
    queryFn: () => itemsApi.listItems(filters),
    placeholderData: (prev) => prev, // keep previous page while fetching next
  });
}

export function useItem(id: string) {
  return useQuery({ queryKey: ["item", id], queryFn: () => itemsApi.getItem(id), enabled: !!id });
}

export function useStats() {
  return useQuery({ queryKey: ["stats"], queryFn: itemsApi.getStats });
}

function invalidateItems(qc: ReturnType<typeof useQueryClient>) {
  qc.invalidateQueries({ queryKey: ["items"] });
  qc.invalidateQueries({ queryKey: ["stats"] });
}

export function useCreateItem() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: itemsApi.createItem,
    onSuccess: () => {
      invalidateItems(qc);
      toast.success("Item created");
    },
    onError: (e) => toast.error(errMessage(e)),
  });
}

export function useUpdateItem() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, input }: { id: string; input: ItemInput }) => itemsApi.updateItem(id, input),
    onSuccess: (_d, { id }) => {
      invalidateItems(qc);
      qc.invalidateQueries({ queryKey: ["item", id] });
      toast.success("Item updated");
    },
    onError: (e) => toast.error(errMessage(e)),
  });
}

export function useDeleteItem() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: itemsApi.deleteItem,
    onSuccess: () => {
      invalidateItems(qc);
      toast.success("Item deleted");
    },
    onError: (e) => toast.error(errMessage(e)),
  });
}
