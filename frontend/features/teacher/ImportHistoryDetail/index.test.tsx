import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { apiClient } from "@/libs/http/apiClient";
import { ImportHistoryDetail } from "./index";

const pushMock = vi.fn();
const routerMock = { push: pushMock };
vi.mock("next/navigation", () => ({
  useRouter: () => routerMock,
}));

vi.mock("@/components/ui/ToastProvider", () => ({
  useToast: () => ({ show: vi.fn() }),
}));

vi.mock("@/libs/http/apiClient", () => ({
  apiClient: { get: vi.fn() },
}));

vi.mock("./Presenter", () => ({
  Presenter: ({
    data,
    activeTab,
    refreshError,
    onReload,
    onRetry,
  }: {
    data: { id: number; status: string };
    activeTab: string;
    refreshError: boolean;
    onReload: () => void;
    onRetry: () => void;
  }) => (
    <div>
      <span>{`詳細本体 ${data.id} ${data.status} ${activeTab}`}</span>
      {refreshError && <span>再読み込み失敗</span>}
      <button onClick={onReload}>再読み込み</button>
      <button onClick={onRetry}>再試行</button>
    </div>
  ),
}));

const detail = (overrides = {}) => ({
  id: 7,
  file_name: "students.csv",
  status: "completed",
  mode: "append",
  total_count: 1,
  success_count: 1,
  error_count: 0,
  started_at: null,
  finished_at: null,
  created_at: "2026-12-01T10:00:00Z",
  students: [],
  errors: [],
  ...overrides,
});

const pending = () => new Promise(() => {});

describe("teacher/ImportHistoryDetail", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(apiClient.get).mockReset();
  });

  it("取得中は詳細の本体もエラーも表示しない", () => {
    vi.mocked(apiClient.get).mockReturnValue(pending());
    render(<ImportHistoryDetail historyId={7} />);

    expect(screen.queryByText(/詳細本体/)).not.toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("取得に成功すると詳細を表示する", async () => {
    vi.mocked(apiClient.get).mockResolvedValue({ data: detail() });
    render(<ImportHistoryDetail historyId={7} />);

    expect(
      await screen.findByText("詳細本体 7 completed students"),
    ).toBeInTheDocument();
    expect(vi.mocked(apiClient.get).mock.calls[0][0]).toBe(
      "/api/teacher/import_histories/7",
    );
  });

  it("履歴が無い(他の教員の履歴を含む)ときは見つからない旨を表示する", async () => {
    vi.mocked(apiClient.get).mockRejectedValue({ response: { status: 404 } });
    render(<ImportHistoryDetail historyId={7} />);

    expect(
      await screen.findByText("インポート履歴が見つかりませんでした"),
    ).toBeInTheDocument();
  });

  it("それ以外の失敗では取得失敗を表示し、再試行で再取得できる", async () => {
    vi.mocked(apiClient.get)
      .mockRejectedValueOnce({ response: { status: 500 } })
      .mockResolvedValueOnce({ data: detail() });
    render(<ImportHistoryDetail historyId={7} />);

    expect(
      await screen.findByText("インポート履歴の取得に失敗しました"),
    ).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "再試行" }));

    expect(
      await screen.findByText("詳細本体 7 completed students"),
    ).toBeInTheDocument();
  });

  it("401のときは/loginに遷移し、エラーは表示しない", async () => {
    vi.mocked(apiClient.get).mockRejectedValue({ response: { status: 401 } });
    render(<ImportHistoryDetail historyId={7} />);

    await waitFor(() => expect(pushMock).toHaveBeenCalledWith("/login"));
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("再読み込みで取得し直し、取得中も前の詳細を残す", async () => {
    vi.mocked(apiClient.get).mockResolvedValue({
      data: detail({ status: "processing" }),
    });
    render(<ImportHistoryDetail historyId={7} />);
    await screen.findByText("詳細本体 7 processing students");

    vi.mocked(apiClient.get).mockReturnValue(pending());
    fireEvent.click(screen.getByRole("button", { name: "再読み込み" }));

    await waitFor(() => expect(apiClient.get).toHaveBeenCalledTimes(2));
    expect(
      screen.getByText("詳細本体 7 processing students"),
    ).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("表示後の再読み込みが失敗しても、詳細を残したまま再試行できる", async () => {
    vi.mocked(apiClient.get).mockResolvedValueOnce({
      data: detail({ status: "processing" }),
    });
    render(<ImportHistoryDetail historyId={7} />);
    await screen.findByText("詳細本体 7 processing students");

    vi.mocked(apiClient.get).mockRejectedValueOnce({
      response: { status: 500 },
    });
    fireEvent.click(screen.getByRole("button", { name: "再読み込み" }));

    expect(await screen.findByText("再読み込み失敗")).toBeInTheDocument();
    expect(
      screen.getByText("詳細本体 7 processing students"),
    ).toBeInTheDocument();
    // 画面全体のエラー表示には置き換えない
    expect(
      screen.queryByText("インポート履歴の取得に失敗しました"),
    ).not.toBeInTheDocument();

    vi.mocked(apiClient.get).mockResolvedValue({ data: detail() });
    fireEvent.click(screen.getByRole("button", { name: "再試行" }));

    expect(
      await screen.findByText("詳細本体 7 completed students"),
    ).toBeInTheDocument();
    expect(screen.queryByText("再読み込み失敗")).not.toBeInTheDocument();
  });
});
