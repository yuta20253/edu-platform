"use client";

import { AsyncBoundary } from "@/components/ui/AsyncBoundary";
import { useGetImportHistories } from "./hooks/useGetImportHistories";
import { Presenter } from "./Presenter";

export const ImportHistory = () => {
  const { data, error, refetch, setPage, ...state } = useGetImportHistories();

  // 絞り込み・ページの切替中は前回のデータを残し、フィルタ欄が消えないようにする
  return (
    <AsyncBoundary
      data={data}
      error={error}
      onRetry={refetch}
      errorMessage="インポート履歴の取得に失敗しました"
      fallback="table-skeleton"
    >
      {(histories) => (
        <Presenter
          data={histories}
          filters={state.filters}
          sort={state.sort}
          order={state.order}
          page={state.page}
          perPage={state.perPage}
          onStatusChange={state.onStatusChange}
          onFromChange={state.onFromChange}
          onToChange={state.onToChange}
          onSortChange={state.onSortChange}
          onPageChange={setPage}
          onPerPageChange={state.onPerPageChange}
          onClearFilters={state.onClearFilters}
          onReload={refetch}
        />
      )}
    </AsyncBoundary>
  );
};
