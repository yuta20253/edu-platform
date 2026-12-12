import { act, renderHook, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { apiClient } from "@/libs/http/apiClient";
import { useGetImportHistories } from "./useGetImportHistories";

const pushMock = vi.fn();
const routerMock = { push: pushMock };
vi.mock("next/navigation", () => ({
  useRouter: () => routerMock,
}));

vi.mock("@/libs/http/apiClient", () => ({
  apiClient: { get: vi.fn() },
}));

const URL = "/api/teacher/import_histories";
const emptyResponse = {
  data: {
    import_histories: [],
    meta: { current_page: 1, total_pages: 0, total_count: 0, per_page: 20 },
  },
};

const lastParams = () => {
  const calls = vi.mocked(apiClient.get).mock.calls;
  return calls[calls.length - 1][1]?.params;
};

describe("useGetImportHistories", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(apiClient.get).mockReset();
    vi.mocked(apiClient.get).mockResolvedValue(emptyResponse);
  });

  it("1ページ目・作成日時の降順で取得し data にセットする", async () => {
    const { result } = renderHook(() => useGetImportHistories());

    await waitFor(() =>
      expect(result.current.data).toEqual(emptyResponse.data),
    );
    expect(result.current.error).toBe(false);
    expect(apiClient.get).toHaveBeenCalledWith(URL, {
      params: { page: "1", per_page: "20", sort: "created_at", order: "desc" },
      signal: expect.any(AbortSignal),
    });
  });

  it("ステータスを変えると status 付き・1ページ目で再取得する", async () => {
    const { result } = renderHook(() => useGetImportHistories());
    await waitFor(() => expect(result.current.data).not.toBeNull());

    act(() => result.current.setPage(3));
    await waitFor(() => expect(lastParams()).toMatchObject({ page: "3" }));
    act(() => result.current.onStatusChange("failed"));

    await waitFor(() =>
      expect(lastParams()).toEqual({
        page: "1",
        per_page: "20",
        sort: "created_at",
        order: "desc",
        status: "failed",
      }),
    );
  });

  it("期間を変えると from・to 付き・1ページ目で再取得する", async () => {
    const { result } = renderHook(() => useGetImportHistories());
    await waitFor(() => expect(result.current.data).not.toBeNull());

    act(() => result.current.onFromChange("2026-12-01"));
    await waitFor(() =>
      expect(lastParams()).toMatchObject({ from: "2026-12-01", page: "1" }),
    );
    act(() => result.current.onToChange("2026-12-31"));

    await waitFor(() =>
      expect(lastParams()).toMatchObject({
        from: "2026-12-01",
        to: "2026-12-31",
      }),
    );
  });

  it("同じ列を続けて選ぶと昇降順を切り替え、別の列は昇順から始める", async () => {
    const { result } = renderHook(() => useGetImportHistories());
    await waitFor(() => expect(result.current.data).not.toBeNull());

    act(() => result.current.onSortChange("created_at"));
    await waitFor(() =>
      expect(lastParams()).toMatchObject({ sort: "created_at", order: "asc" }),
    );
    act(() => result.current.onSortChange("total_count"));

    await waitFor(() =>
      expect(lastParams()).toMatchObject({
        sort: "total_count",
        order: "asc",
        page: "1",
      }),
    );
  });

  it("表示件数を変えると 1ページ目に戻って再取得する", async () => {
    const { result } = renderHook(() => useGetImportHistories());
    await waitFor(() => expect(result.current.data).not.toBeNull());

    act(() => result.current.setPage(2));
    await waitFor(() => expect(lastParams()).toMatchObject({ page: "2" }));
    act(() => result.current.onPerPageChange(50));

    await waitFor(() =>
      expect(lastParams()).toMatchObject({ per_page: "50", page: "1" }),
    );
  });

  it("フィルタを全てクリアすると絞り込みを外して1ページ目に戻る", async () => {
    const { result } = renderHook(() => useGetImportHistories());
    await waitFor(() => expect(result.current.data).not.toBeNull());

    act(() => result.current.onStatusChange("failed"));
    act(() => result.current.onFromChange("2026-12-01"));
    await waitFor(() =>
      expect(lastParams()).toMatchObject({
        status: "failed",
        from: "2026-12-01",
      }),
    );
    act(() => result.current.onClearFilters());

    await waitFor(() =>
      expect(lastParams()).toEqual({
        page: "1",
        per_page: "20",
        sort: "created_at",
        order: "desc",
      }),
    );
  });

  it("再取得中は前回の data を残す", async () => {
    const { result } = renderHook(() => useGetImportHistories());
    await waitFor(() => expect(result.current.data).not.toBeNull());
    const previous = result.current.data;

    // 2回目の取得を保留にして、その間に前回の data が残ることを確かめる
    vi.mocked(apiClient.get).mockReturnValue(new Promise(() => {}));
    act(() => result.current.onStatusChange("completed"));

    await waitFor(() =>
      expect(lastParams()).toMatchObject({ status: "completed" }),
    );
    expect(result.current.data).toBe(previous);
    expect(result.current.error).toBe(false);
  });

  it("取得に失敗すると error が true になり、refetch で再取得する", async () => {
    vi.mocked(apiClient.get).mockRejectedValueOnce(new Error("failed"));
    const { result } = renderHook(() => useGetImportHistories());

    await waitFor(() => expect(result.current.error).toBe(true));
    expect(result.current.data).toBeNull();

    act(() => result.current.refetch());

    await waitFor(() =>
      expect(result.current.data).toEqual(emptyResponse.data),
    );
    expect(result.current.error).toBe(false);
  });
});
