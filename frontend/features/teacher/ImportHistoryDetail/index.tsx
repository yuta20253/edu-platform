"use client";

import { AsyncBoundary } from "@/components/ui/AsyncBoundary";
import { useGetImportHistoryDetail } from "./hooks/useGetImportHistoryDetail";
import { Presenter } from "./Presenter";

type Props = {
  historyId: number;
};

export const ImportHistoryDetail = ({ historyId }: Props) => {
  const {
    data,
    error,
    errorStatus,
    refetch,
    activeTab,
    exporting,
    onTabChange,
    onExport,
  } = useGetImportHistoryDetail(historyId);

  // 最初の取得とその失敗だけ AsyncBoundary で画面全体に出す。
  // 表示後の再読み込みが失敗したときは、内容を残したまま Presenter の中で
  // 再試行できるエラーを出す(data があるときは error を渡さない)
  return (
    <AsyncBoundary
      data={data}
      error={!data && error}
      errorMessage={
        errorStatus === 404
          ? "インポート履歴が見つかりませんでした"
          : "インポート履歴の取得に失敗しました"
      }
      onRetry={refetch}
    >
      {(history) => (
        <Presenter
          data={history}
          activeTab={activeTab}
          exporting={exporting}
          refreshError={error}
          onTabChange={onTabChange}
          onExport={onExport}
          onReload={refetch}
          onRetry={refetch}
        />
      )}
    </AsyncBoundary>
  );
};
