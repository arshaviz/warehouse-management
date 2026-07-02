export interface Meta {
  page: number;
  limit: number;
  total: number;
}

export interface FieldError {
  field: string;
  reason: string;
}

export interface ApiEnvelope<T> {
  success: boolean;
  message: string;
  data: T;
  meta?: Meta;
  errors?: FieldError[];
}

export type Role = "admin" | "staff";

export interface User {
  id: string;
  username: string;
  role: Role;
}

export interface Item {
  id: string;
  sku: string;
  name: string;
  category: string;
  unit: string;
  min_stock: number;
  total_qty: number;
  created_at: string;
  updated_at: string;
}

export interface ItemInput {
  sku: string;
  name: string;
  category: string;
  unit: string;
  min_stock: number;
}

export interface Warehouse {
  id: string;
  code: string;
  name: string;
  city: string;
  created_at: string;
}

export interface Location {
  id: string;
  code: string;
  zone: string;
  type: string;
  warehouse_id?: string;
  warehouse_code?: string;
  warehouse_name?: string;
  created_at: string;
  updated_at: string;
}

export interface LocationInput {
  code: string;
  zone: string;
  type: string;
  warehouse_id?: string;
}

export interface StockLine {
  location_id: string;
  location_code: string;
  zone: string;
  warehouse_code: string;
  warehouse_name: string;
  qty: number;
  updated_at: string;
}

export type TxType = "RECEIVE" | "TRANSFER_IN" | "TRANSFER_OUT" | "ADJUST" | "ISSUE";

export interface Transaction {
  id: string;
  item_id: string;
  item_name?: string;
  sku?: string;
  location_id: string;
  location_code?: string;
  warehouse_code?: string;
  warehouse_name?: string;
  type: TxType;
  qty_change: number;
  note?: string;
  user?: string;
  created_at: string;
}

export interface Stats {
  total_items: number;
  categories: number;
  locations: number;
  low_stock: number;
}

export interface ItemFilters {
  category?: string;
  search?: string;
  sort?: string;
  low_stock?: boolean;
  page?: number;
  limit?: number;
}

export type RequestType = "INBOUND" | "OUTBOUND" | "NEW_ITEM";
export type RequestStatus = "PENDING" | "APPROVED" | "REJECTED";

export interface Request {
  id: string;
  type: RequestType;
  status: RequestStatus;
  item_id?: string;
  item_name?: string;
  location_id?: string;
  location_code?: string;
  warehouse_code?: string;
  warehouse_name?: string;
  qty: number;
  sku?: string;
  category?: string;
  unit?: string;
  note?: string;
  requested_by: string;
  reviewed_by?: string;
  created_at: string;
  reviewed_at?: string;
}

export interface RequestInput {
  type: RequestType;
  item_id?: string;
  location_id?: string;
  qty?: number;
  sku?: string;
  item_name?: string;
  category?: string;
  unit?: string;
  note?: string;
}
