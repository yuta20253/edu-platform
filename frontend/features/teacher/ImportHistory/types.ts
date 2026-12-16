import type { ImportMode, ImportStatus } from "@/types/common/import_history";
import type { PaginationMeta } from "@/types/common/pagination";

export type ImportHistoryRow = {
  id: number;
  file_name: string;
  status: ImportStatus;
  mode: ImportMode;
  total_count: number;
  success_count: number;
  error_count: number;
  created_at: string;
};

export type ImportHistoriesData = {
  import_histories: ImportHistoryRow[];
  meta: PaginationMeta;
};

export type ImportHistorySort =
  | "created_at"
  | "total_count"
  | "success_count"
  | "error_count"
  | "status";

export type ImportHistoryOrder = "asc" | "desc";

export type ImportHistoryFilters = {
  status: ImportStatus | "";
  from: string;
  to: string;
};
