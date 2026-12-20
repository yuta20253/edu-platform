import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Presenter } from "./Presenter";
import type { ImportHistoriesData } from "./types";

vi.mock("next/link", () => ({
  default: ({
    children,
    href,
  }: {
    children: React.ReactNode;
    href: string;
  }) => <a href={href}>{children}</a>,
}));

const mockData: ImportHistoriesData = {
  import_histories: [
    {
      id: 1,
      file_name: "students_april.csv",
      status: "completed",
      mode: "append",
      total_count: 10,
      success_count: 10,
      error_count: 0,
      created_at: "2026-12-01T10:00:00Z",
    },
    {
      id: 2,
      file_name: "students_may.csv",
      status: "failed",
      mode: "overwrite",
      total_count: 5,
      success_count: 0,
      error_count: 5,
      created_at: "2026-12-02T10:00:00Z",
    },
  ],
  meta: { current_page: 1, total_pages: 3, total_count: 50, per_page: 20 },
};

const defaultProps = {
  data: mockData,
  filters: { status: "" as const, from: "", to: "" },
  sort: "created_at" as const,
  order: "desc" as const,
  page: 1,
  perPage: 20,
  onStatusChange: vi.fn(),
  onFromChange: vi.fn(),
  onToChange: vi.fn(),
  onSortChange: vi.fn(),
  onPageChange: vi.fn(),
  onPerPageChange: vi.fn(),
  onClearFilters: vi.fn(),
  onReload: vi.fn(),
};

describe("teacher/ImportHistory Presenter", () => {
  it("見出しと総件数を表示する", () => {
    render(<Presenter {...defaultProps} />);

    expect(
      screen.getByRole("heading", { name: "インポート履歴" }),
    ).toBeInTheDocument();
    expect(screen.getByText("50 件")).toBeInTheDocument();
  });

  it("テーブルヘッダーに指定された列が表示される", () => {
    render(<Presenter {...defaultProps} />);

    const headers = screen
      .getAllByRole("columnheader")
      .map((h) => h.textContent);
    expect(headers).toEqual([
      "日時",
      "ファイル名",
      "モード",
      "件数",
      "成功数 / エラー数",
      "ステータス",
    ]);
  });

  it("履歴が行として表示される(ファイル名・モード・件数・成功/エラー数)", () => {
    render(<Presenter {...defaultProps} />);

    expect(screen.getByText("students_april.csv")).toBeInTheDocument();
    expect(screen.getByText("追加")).toBeInTheDocument();
    expect(screen.getByText("10 / 0")).toBeInTheDocument();
    expect(screen.getByText("students_may.csv")).toBeInTheDocument();
    expect(screen.getByText("上書き")).toBeInTheDocument();
    expect(screen.getByText("0 / 5")).toBeInTheDocument();
  });

  it("ファイル名は、その履歴の詳細へのリンクになっている", () => {
    render(<Presenter {...defaultProps} />);

    expect(
      screen.getByRole("link", { name: "students_april.csv" }),
    ).toHaveAttribute("href", "/teacher/csv-import/history/1");
    expect(
      screen.getByRole("link", { name: "students_may.csv" }),
    ).toHaveAttribute("href", "/teacher/csv-import/history/2");
  });

  it("ステータスを日本語で表示する", () => {
    render(<Presenter {...defaultProps} />);

    expect(screen.getByText("完了")).toBeInTheDocument();
    expect(screen.getByText("失敗")).toBeInTheDocument();
  });

  it("created_at が不正な値でもクラッシュせず「-」で表示される", () => {
    const data = {
      ...mockData,
      import_histories: [
        { ...mockData.import_histories[0], created_at: "invalid" },
      ],
    };
    render(<Presenter {...defaultProps} data={data} />);

    expect(screen.getByText("-")).toBeInTheDocument();
  });

  describe("処理中の案内", () => {
    it("処理中・待機中の履歴が無いときは案内を表示しない", () => {
      render(<Presenter {...defaultProps} />);

      expect(screen.queryByText(/処理中のインポートがあります/)).toBeNull();
    });

    it.each(["processing", "pending"] as const)(
      "%s の履歴があるときは案内と再読み込みボタンを表示する",
      (status) => {
        const onReload = vi.fn();
        const data = {
          ...mockData,
          import_histories: [{ ...mockData.import_histories[0], status }],
        };
        render(<Presenter {...defaultProps} data={data} onReload={onReload} />);

        expect(
          screen.getByText(
            "処理中のインポートがあります。しばらくしてから再読み込みしてください。",
          ),
        ).toBeInTheDocument();
        fireEvent.click(screen.getByRole("button", { name: "再読み込み" }));
        expect(onReload).toHaveBeenCalledTimes(1);
      },
    );
  });

  describe("空の一覧", () => {
    const empty = { ...mockData, import_histories: [] };

    it("絞り込みが無いときは履歴が無いことと取り込みへの導線を表示する", () => {
      render(<Presenter {...defaultProps} data={empty} />);

      expect(
        screen.getByText("インポート履歴がありません"),
      ).toBeInTheDocument();
      expect(
        screen.getByRole("link", { name: "CSVインポートへ" }),
      ).toHaveAttribute("href", "/teacher/csv-import");
    });

    it("絞り込み中は条件に一致する履歴が無いことを表示する", () => {
      render(
        <Presenter
          {...defaultProps}
          data={empty}
          filters={{ status: "failed", from: "", to: "" }}
        />,
      );

      expect(
        screen.getByText("条件に一致するインポート履歴が見つかりません"),
      ).toBeInTheDocument();
    });
  });

  describe("フィルタ", () => {
    it("ステータスの選択で onStatusChange が呼ばれる", () => {
      const onStatusChange = vi.fn();
      render(<Presenter {...defaultProps} onStatusChange={onStatusChange} />);

      fireEvent.mouseDown(screen.getByLabelText("ステータス"));
      fireEvent.click(screen.getByRole("option", { name: "失敗" }));

      expect(onStatusChange).toHaveBeenCalledWith("failed");
    });

    it("ステータス設定時は個別クリアで onStatusChange('') が呼ばれる", () => {
      const onStatusChange = vi.fn();
      render(
        <Presenter
          {...defaultProps}
          filters={{ status: "failed", from: "", to: "" }}
          onStatusChange={onStatusChange}
        />,
      );

      fireEvent.click(screen.getByLabelText("ステータスをクリア"));

      expect(onStatusChange).toHaveBeenCalledWith("");
    });

    it("絞り込みが無いときは一括クリアを表示しない", () => {
      render(<Presenter {...defaultProps} />);

      expect(screen.queryByText("フィルタを全てクリア")).toBeNull();
    });

    it("絞り込み中は一括クリアで onClearFilters が呼ばれる", () => {
      const onClearFilters = vi.fn();
      render(
        <Presenter
          {...defaultProps}
          filters={{ status: "", from: "2026-12-01", to: "" }}
          onClearFilters={onClearFilters}
        />,
      );

      fireEvent.click(screen.getByText("フィルタを全てクリア"));

      expect(onClearFilters).toHaveBeenCalledTimes(1);
    });

    it("終了日が開始日より前のとき終了日にエラーを表示する", () => {
      render(
        <Presenter
          {...defaultProps}
          filters={{ status: "", from: "2026-12-10", to: "2026-12-01" }}
        />,
      );

      expect(
        screen.getByText("終了日は開始日以降の日付を指定してください"),
      ).toBeInTheDocument();
    });
  });

  describe("ソート", () => {
    it.each([
      ["日時", "created_at"],
      ["件数", "total_count"],
      ["成功数", "success_count"],
      ["エラー数", "error_count"],
      ["ステータス", "status"],
    ] as const)(
      "%s ヘッダーのクリックで onSortChange(%s) が呼ばれる",
      (label, key) => {
        const onSortChange = vi.fn();
        render(<Presenter {...defaultProps} onSortChange={onSortChange} />);

        fireEvent.click(screen.getByRole("button", { name: label }));

        expect(onSortChange).toHaveBeenCalledWith(key);
      },
    );
  });

  describe("表示件数とページネーション", () => {
    it("表示件数の変更で onPerPageChange が呼ばれる", () => {
      const onPerPageChange = vi.fn();
      render(<Presenter {...defaultProps} onPerPageChange={onPerPageChange} />);

      fireEvent.mouseDown(screen.getByLabelText("表示件数"));
      fireEvent.click(screen.getByRole("option", { name: "50件" }));

      expect(onPerPageChange).toHaveBeenCalledWith(50);
    });

    it("ページ送りで onPageChange が呼ばれる", () => {
      const onPageChange = vi.fn();
      render(<Presenter {...defaultProps} onPageChange={onPageChange} />);

      fireEvent.click(screen.getByRole("button", { name: /Go to page 2/ }));

      expect(onPageChange).toHaveBeenCalledWith(2);
    });
  });
});
