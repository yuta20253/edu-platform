import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { apiClient } from "@/libs/http/apiClient";
import { ImportHistory } from "./index";

const pushMock = vi.fn();
const routerMock = { push: pushMock };
vi.mock("next/navigation", () => ({
  useRouter: () => routerMock,
}));

vi.mock("@/libs/http/apiClient", () => ({
  apiClient: { get: vi.fn() },
}));

vi.mock("./Presenter", () => ({
  Presenter: ({
    page,
    filters,
    onStatusChange,
    onPageChange,
    onReload,
  }: {
    page: number;
    filters: { status: string };
    onStatusChange: (status: string) => void;
    onPageChange: (page: number) => void;
    onReload: () => void;
  }) => (
    <div>
      <span>{`履歴本体 ${page} ${filters.status || "all"}`}</span>
      <button onClick={() => onPageChange(2)}>次へ</button>
      <button onClick={() => onStatusChange("failed")}>失敗のみ</button>
      <button onClick={onReload}>再読み込み</button>
    </div>
  ),
}));

const pending = () => new Promise(() => {});

describe("teacher/ImportHistory", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(apiClient.get).mockReset();
  });

  it("取得中は一覧の本体もエラーも表示しない", () => {
    vi.mocked(apiClient.get).mockReturnValue(pending());
    render(<ImportHistory />);

    expect(screen.queryByText(/履歴本体/)).not.toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("取得に成功すると一覧を表示する", async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: {} });
    render(<ImportHistory />);

    expect(await screen.findByText("履歴本体 1 all")).toBeInTheDocument();
    expect(vi.mocked(apiClient.get).mock.calls[0][0]).toBe(
      "/api/teacher/import_histories",
    );
  });

  it("取得に失敗するとエラーを表示し、再試行で再取得できる", async () => {
    vi.mocked(apiClient.get)
      .mockRejectedValueOnce({ response: { status: 500 } })
      .mockResolvedValueOnce({ data: {} });
    render(<ImportHistory />);

    expect(await screen.findByRole("alert")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "再試行" }));

    expect(await screen.findByText("履歴本体 1 all")).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("401のときは/loginに遷移し、エラーは表示しない", async () => {
    vi.mocked(apiClient.get).mockRejectedValue({ response: { status: 401 } });
    render(<ImportHistory />);

    await waitFor(() => expect(pushMock).toHaveBeenCalledWith("/login"));
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("絞り込みを変えて再取得している間も、前の一覧を残す", async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: {} });
    render(<ImportHistory />);
    await screen.findByText("履歴本体 1 all");
    fireEvent.click(screen.getByRole("button", { name: "次へ" }));
    await screen.findByText("履歴本体 2 all");

    // 2回目の取得を保留にして、その間に前の画面が残ることを確かめる
    vi.mocked(apiClient.get).mockReturnValue(pending());
    fireEvent.click(screen.getByRole("button", { name: "失敗のみ" }));

    expect(await screen.findByText("履歴本体 1 failed")).toBeInTheDocument();
    expect(vi.mocked(apiClient.get).mock.lastCall?.[1]).toMatchObject({
      params: { page: "1", status: "failed" },
    });
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("再読み込みで一覧を取得し直す", async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: {} });
    render(<ImportHistory />);
    await screen.findByText("履歴本体 1 all");
    expect(apiClient.get).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByRole("button", { name: "再読み込み" }));

    await waitFor(() => expect(apiClient.get).toHaveBeenCalledTimes(2));
  });
});
