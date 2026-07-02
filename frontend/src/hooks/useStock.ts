import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import * as stockApi from "@/services/stock";
import { errMessage } from "@/services/api";

export function useStock(itemId: string) {
  return useQuery({ queryKey: ["stock", itemId], queryFn: () => stockApi.getStock(itemId), enabled: !!itemId });
}

export function useItemTransactions(itemId: string) {
  return useQuery({
    queryKey: ["item-tx", itemId],
    queryFn: () => stockApi.getItemTransactions(itemId),
    enabled: !!itemId,
  });
}

// Shared mutation: run the call, refetch affected queries, toast.
function useStockMutation<T>(fn: (input: T) => Promise<void>, successMsg: string, itemIdOf: (i: T) => string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: fn,
    onSuccess: (_d, input) => {
      const id = itemIdOf(input);
      qc.invalidateQueries({ queryKey: ["stock", id] });
      qc.invalidateQueries({ queryKey: ["item-tx", id] });
      qc.invalidateQueries({ queryKey: ["item", id] });
      qc.invalidateQueries({ queryKey: ["items"] });
      qc.invalidateQueries({ queryKey: ["stats"] });
      qc.invalidateQueries({ queryKey: ["transactions"] });
      toast.success(successMsg);
    },
    onError: (e) => toast.error(errMessage(e)),
  });
}

export function useReceiveStock() {
  return useStockMutation(stockApi.receiveStock, "Stock received", (i) => i.item_id);
}

export function useTransferStock() {
  return useStockMutation(stockApi.transferStock, "Stock transferred", (i) => i.item_id);
}

export function useAdjustStock() {
  return useStockMutation(stockApi.adjustStock, "Stock adjusted", (i) => i.item_id);
}

export function useIssueStock() {
  return useStockMutation(stockApi.issueStock, "Stock issued", (i) => i.item_id);
}
