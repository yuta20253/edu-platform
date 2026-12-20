import { act, renderHook, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { apiClient } from "@/libs/http/apiClient";
import { saveBlob } from "@/libs/ui/downloadBlob";
import { useGetImportHistoryDetail } from "./useGetImportHistoryDetail";
import type { ImportHistoryDetailData } from "../types";

const pushMock = vi.fn();
const routerMock = { push: pushMock };
vi.mock("next/navigation", () => ({
  useRouter: () => routerMock,
}));

const showMock = vi.fn();
vi.mock("@/components/ui/ToastProvider", () => ({
  useToast: () => ({ show: showMock }),
}));

vi.mock("@/libs/http/apiClient", () => ({
  apiClient: { get: vi.fn() },
}));

vi.mock("@/libs/ui/downloadBlob", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@/libs/ui/downloadBlob")>()),
  saveBlob: vi.fn(),
}));

const DETAIL_URL = "/api/teacher/import_histories/7";
const EXPORT_URL = "/api/teacher/import_histories/7/export";

const detail = (
  overrides: Partial<ImportHistoryDetailData> = {},
): ImportHistoryDetailData => ({
  id: 7,
  file_name: "students.csv",
  status: "completed",
  mode: "append",
  total_count: 1,
  success_count: 1,
  error_count: 0,
  started_at: "2026-12-01T10:00:00Z",
  finished_at: "2026-12-01T10:00:05Z",
  created_at: "2026-12-01T10:00:00Z",
  students: [],
  errors: [],
  ...overrides,
});

describe("useGetImportHistoryDetail", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(apiClient.get).mockReset();
    vi.mocked(apiClient.get).mockImplementation(async (url) => {
      if (url === DETAIL_URL) return { data: detail() };
      throw new Error(`unexpected ${url}`);
    });
  });

  it("指定した履歴を取得して data にセットする", async () => {
    const { result } = renderHook(() => useGetImportHistoryDetail(7));

    await waitFor(() => expect(result.current.data).toEqual(detail()));
    expect(result.current.error).toBe(false);
    expect(apiClient.get).toHaveBeenCalledWith(DETAIL_URL, expect.anything());
  });

  it("取得に失敗すると error と errorStatus を返し、refetch で再取得する", async () => {
    vi.mocked(apiClient.get).mockRejectedValueOnce({
      response: { status: 404 },
    });
    const { result } = renderHook(() => useGetImportHistoryDetail(7));

    await waitFor(() => expect(result.current.error).toBe(true));
    expect(result.current.errorStatus).toBe(404);
    expect(result.current.data).toBeNull();

    act(() => result.current.refetch());

    await waitFor(() => expect(result.current.data).toEqual(detail()));
    expect(result.current.error).toBe(false);
  });

  it("401 のときは /login に遷移する", async () => {
    vi.mocked(apiClient.get).mockRejectedValue({ response: { status: 401 } });
    renderHook(() => useGetImportHistoryDetail(7));

    await waitFor(() => expect(pushMock).toHaveBeenCalledWith("/login"));
  });

  describe("開くタブ", () => {
    it.each([
      ["完了でエラーが無い", detail(), "students"],
      ["失敗", detail({ status: "failed", error_count: 2 }), "errors"],
      [
        "完了でも行エラーがある",
        detail({ status: "completed", error_count: 1 }),
        "errors",
      ],
    ] as const)("%s ときは %s タブを既定にする", async (_, data, tab) => {
      vi.mocked(apiClient.get).mockResolvedValue({ data });
      const { result } = renderHook(() => useGetImportHistoryDetail(7));

      await waitFor(() => expect(result.current.data).not.toBeNull());

      expect(result.current.activeTab).toBe(tab);
    });

    it("タブを切り替えると選んだタブを保つ(再取得しても戻らない)", async () => {
      const { result } = renderHook(() => useGetImportHistoryDetail(7));
      await waitFor(() => expect(result.current.data).not.toBeNull());

      act(() => result.current.onTabChange("errors"));
      expect(result.current.activeTab).toBe("errors");

      act(() => result.current.refetch());
      await waitFor(() => expect(apiClient.get).toHaveBeenCalledTimes(2));
      expect(result.current.activeTab).toBe("errors");
    });
  });

  describe("エクスポート", () => {
    const blob = new Blob(["csv"], { type: "text/csv" });

    beforeEach(() => {
      vi.mocked(apiClient.get).mockImplementation(async (url) => {
        if (url === DETAIL_URL) return { data: detail() };
        if (url === EXPORT_URL) {
          return {
            data: blob,
            headers: {
              "content-disposition": 'attachment; filename="history_7.csv"',
            },
          };
        }
        throw new Error(`unexpected ${url}`);
      });
    });

    it("サーバーが示すファイル名で CSV を保存する", async () => {
      const { result } = renderHook(() => useGetImportHistoryDetail(7));
      await waitFor(() => expect(result.current.data).not.toBeNull());

      await act(() => result.current.onExport());

      expect(apiClient.get).toHaveBeenCalledWith(EXPORT_URL, {
        responseType: "blob",
      });
      expect(saveBlob).toHaveBeenCalledWith(blob, "history_7.csv");
      expect(result.current.exporting).toBe(false);
    });

    it("ファイル名が分からないときは import_history_<id>.csv で保存する", async () => {
      vi.mocked(apiClient.get).mockImplementation(async (url) => {
        if (url === DETAIL_URL) return { data: detail() };
        return { data: blob, headers: {} };
      });
      const { result } = renderHook(() => useGetImportHistoryDetail(7));
      await waitFor(() => expect(result.current.data).not.toBeNull());

      await act(() => result.current.onExport());

      expect(saveBlob).toHaveBeenCalledWith(blob, "import_history_7.csv");
    });

    it("実行中は exporting が true で、二重に押しても1回しか取得しない", async () => {
      let release: (value: unknown) => void = () => {};
      vi.mocked(apiClient.get).mockImplementation((url) => {
        if (url === DETAIL_URL) return Promise.resolve({ data: detail() });
        return new Promise((resolve) => {
          release = resolve;
        });
      });
      const { result } = renderHook(() => useGetImportHistoryDetail(7));
      await waitFor(() => expect(result.current.data).not.toBeNull());

      let first: Promise<void> = Promise.resolve();
      act(() => {
        first = result.current.onExport();
      });
      await waitFor(() => expect(result.current.exporting).toBe(true));
      act(() => {
        void result.current.onExport();
      });

      const exportCalls = () =>
        vi
          .mocked(apiClient.get)
          .mock.calls.filter(([url]) => url === EXPORT_URL).length;
      expect(exportCalls()).toBe(1);

      await act(async () => {
        release({ data: blob, headers: {} });
        await first;
      });
      expect(result.current.exporting).toBe(false);
    });

    it("再描画の前に続けて呼ばれても、取得は1回だけにする", async () => {
      const { result } = renderHook(() => useGetImportHistoryDetail(7));
      await waitFor(() => expect(result.current.data).not.toBeNull());

      await act(async () => {
        await Promise.all([
          result.current.onExport(),
          result.current.onExport(),
        ]);
      });

      const exportCalls = vi
        .mocked(apiClient.get)
        .mock.calls.filter(([url]) => url === EXPORT_URL).length;
      expect(exportCalls).toBe(1);
      expect(saveBlob).toHaveBeenCalledTimes(1);
    });

    it("失敗したときはトーストで知らせ、保存しない", async () => {
      vi.mocked(apiClient.get).mockImplementation(async (url) => {
        if (url === DETAIL_URL) return { data: detail() };
        throw { response: { status: 500 } };
      });
      const { result } = renderHook(() => useGetImportHistoryDetail(7));
      await waitFor(() => expect(result.current.data).not.toBeNull());

      await act(() => result.current.onExport());

      expect(showMock).toHaveBeenCalledWith({
        message: "CSVのダウンロードに失敗しました",
        severity: "error",
      });
      expect(saveBlob).not.toHaveBeenCalled();
      expect(result.current.exporting).toBe(false);
    });

    it("401 のときは /login に遷移し、トーストは出さない", async () => {
      vi.mocked(apiClient.get).mockImplementation(async (url) => {
        if (url === DETAIL_URL) return { data: detail() };
        throw { response: { status: 401 } };
      });
      const { result } = renderHook(() => useGetImportHistoryDetail(7));
      await waitFor(() => expect(result.current.data).not.toBeNull());

      await act(() => result.current.onExport());

      expect(pushMock).toHaveBeenCalledWith("/login");
      expect(showMock).not.toHaveBeenCalled();
    });
  });
});
