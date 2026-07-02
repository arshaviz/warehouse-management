import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import * as reqApi from "@/services/requests";
import { errMessage } from "@/services/api";

export function useRequests(status: string) {
  return useQuery({
    queryKey: ["requests", status],
    queryFn: () => reqApi.listRequests({ status, limit: 50 }),
  });
}

function useReqAction(fn: (id: string) => Promise<void>, msg: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: fn,
    onSuccess: () => {
      // approving moves stock / creates items, so refresh broadly
      qc.invalidateQueries();
      toast.success(msg);
    },
    onError: (e) => toast.error(errMessage(e)),
  });
}

export function useCreateRequest() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: reqApi.createRequest,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["requests"] });
      toast.success("Request submitted");
    },
    onError: (e) => toast.error(errMessage(e)),
  });
}

export function useApproveRequest() {
  return useReqAction(reqApi.approveRequest, "Request approved");
}

export function useRejectRequest() {
  return useReqAction(reqApi.rejectRequest, "Request rejected");
}
