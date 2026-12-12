"use client";

import { useState } from "react";
import { DEFAULT_PER_PAGE } from "@/constants/pagination";
import { useApiQuery } from "@/hooks/useApiQuery";
import { useSortToggle } from "@/hooks/useSortToggle";
import type { ImportStatus } from "@/types/common/import_history";
import type {
  ImportHistoriesData,
  ImportHistoryFilters,
  ImportHistorySort,
} from "../types";

const INITIAL_FILTERS: ImportHistoryFilters = {
  status: "",
  from: "",
  to: "",
};

export const useGetImportHistories = () => {
  const [filters, setFilters] = useState<ImportHistoryFilters>(INITIAL_FILTERS);
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState<number>(DEFAULT_PER_PAGE);
  const { sort, order, toggleSort } =
    useSortToggle<ImportHistorySort>("created_at");

  const params: Record<string, string> = {
    page: String(page),
    per_page: String(perPage),
    sort,
    order,
  };
  if (filters.status) params.status = filters.status;
  if (filters.from) params.from = filters.from;
  if (filters.to) params.to = filters.to;

  const { data, error, refetch } = useApiQuery<ImportHistoriesData>(
    "/api/teacher/import_histories",
    { params },
  );

  // 絞り込みを変えたら 1 ページ目に戻す
  const updateFilters = (patch: Partial<ImportHistoryFilters>) => {
    setFilters((prev) => ({ ...prev, ...patch }));
    setPage(1);
  };

  return {
    data,
    error,
    refetch,
    filters,
    sort,
    order,
    page,
    perPage,
    setPage,
    onStatusChange: (status: ImportStatus | "") => updateFilters({ status }),
    onFromChange: (from: string) => updateFilters({ from }),
    onToChange: (to: string) => updateFilters({ to }),
    onClearFilters: () => {
      setFilters(INITIAL_FILTERS);
      setPage(1);
    },
    onSortChange: (nextSort: ImportHistorySort) => {
      toggleSort(nextSort);
      setPage(1);
    },
    onPerPageChange: (nextPerPage: number) => {
      setPerPage(nextPerPage);
      setPage(1);
    },
  };
};
