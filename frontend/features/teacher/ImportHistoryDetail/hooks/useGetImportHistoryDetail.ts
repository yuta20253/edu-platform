"use client";

import { useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { useToast } from "@/components/ui/ToastProvider";
import { useApiQuery } from "@/hooks/useApiQuery";
import { apiClient } from "@/libs/http/apiClient";
import { extractApiError } from "@/libs/http/extractApiError";
import { extractFileName, saveBlob } from "@/libs/ui/downloadBlob";
import type { DetailTabValue, ImportHistoryDetailData } from "../types";

export const useGetImportHistoryDetail = (historyId: number) => {
  const { data, error, errorStatus, refetch } =
    useApiQuery<ImportHistoryDetailData>(
      `/api/teacher/import_histories/${historyId}`,
    );
  // 利用者が選んだタブ。選ぶまでは結果に応じた既定のタブを開く
  const [selectedTab, setSelectedTab] = useState<DetailTabValue | null>(null);
  const [exporting, setExporting] = useState(false);
  // 再描画の前に続けて呼ばれても止められるよう、同期的に更新できる ref でも持つ
  const exportingRef = useRef(false);
  const router = useRouter();
  const toast = useToast();

  // 失敗や行エラーがあるときは、まず原因を見たいのでエラーを開く
  const defaultTab: DetailTabValue =
    data && (data.status === "failed" || data.error_count > 0)
      ? "errors"
      : "students";
  const activeTab = selectedTab ?? defaultTab;

  const onExport = async () => {
    if (exportingRef.current) return;
    exportingRef.current = true;
    setExporting(true);

    try {
      const res = await apiClient.get(
        `/api/teacher/import_histories/${historyId}/export`,
        { responseType: "blob" },
      );
      const fileName =
        extractFileName(res.headers?.["content-disposition"]) ??
        `import_history_${historyId}.csv`;
      saveBlob(res.data, fileName);
    } catch (err) {
      const { status } = extractApiError(err);
      if (status === 401) {
        router.push("/login");
        return;
      }
      toast.show({
        message: "CSVのダウンロードに失敗しました",
        severity: "error",
      });
    } finally {
      exportingRef.current = false;
      setExporting(false);
    }
  };

  return {
    data,
    error,
    errorStatus,
    refetch,
    activeTab,
    exporting,
    onTabChange: setSelectedTab,
    onExport,
  };
};
