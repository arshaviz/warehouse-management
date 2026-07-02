import { useQuery } from "@tanstack/react-query";
import { getTransactions } from "@/services/stock";

export function useTransactions(params: {
  type?: string;
  item_id?: string;
  warehouse_id?: string;
  page?: number;
  limit?: number;
}) {
  return useQuery({
    queryKey: ["transactions", params],
    queryFn: () => getTransactions(params),
    placeholderData: (prev) => prev,
  });
}
