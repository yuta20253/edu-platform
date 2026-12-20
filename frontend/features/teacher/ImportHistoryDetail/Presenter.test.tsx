import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Presenter } from "./Presenter";
import type { ImportHistoryDetailData } from "./types";

vi.mock("next/link", () => ({
  default: ({
    children,
    href,
    ...rest
  }: {
    children?: React.ReactNode;
    href: string;
  }) => (
    <a href={href} {...rest}>
      {children}
    </a>
  ),
}));

const student = (overrides = {}) => ({
  id: 1,
  name: "山田太郎",
  name_kana: "ヤマダタロウ",
  email: "taro@example.com",
  student_number: "TST-ABC123",
  grade: "高１生",
  school_class: "1組",
  action: "created" as const,
  ...overrides,
});

const completed: ImportHistoryDetailData = {
  id: 7,
  file_name: "students.csv",
  status: "completed",
  mode: "append",
  total_count: 2,
  success_count: 2,
  error_count: 0,
  started_at: "2026-12-01T10:00:00Z",
  finished_at: "2026-12-01T10:00:05Z",
  created_at: "2026-12-01T10:00:00Z",
  students: [
    student(),
    student({
      id: 2,
      name: "鈴木花子",
      name_kana: "スズキハナコ",
      email: "hanako@example.com",
      student_number: null,
      grade: null,
      school_class: null,
      action: "updated",
    }),
  ],
  errors: [],
};

const failedWithErrors: ImportHistoryDetailData = {
  ...completed,
  status: "failed",
  success_count: 0,
  error_count: 2,
  students: [],
  errors: [
    { row_number: 3, message: "氏名を入力してください" },
    { row_number: 4, message: "メールが不正です" },
  ],
};

const defaultProps = {
  data: completed,
  activeTab: "students" as const,
  exporting: false,
  refreshError: false,
  onTabChange: vi.fn(),
  onExport: vi.fn(),
  onReload: vi.fn(),
  onRetry: vi.fn(),
};

describe("teacher/ImportHistoryDetail Presenter", () => {
  it("見出しと一覧へ戻るリンクを表示する", () => {
    render(<Presenter {...defaultProps} />);

    expect(
      screen.getByRole("heading", { name: "インポート履歴詳細" }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "インポート履歴一覧へ戻る" }),
    ).toHaveAttribute("href", "/teacher/csv-import/history");
  });

  it("概要(ファイル名・モード・件数・成功数・エラー数・日時)を表示する", () => {
    render(<Presenter {...defaultProps} />);

    const summary = screen.getByTestId("import-summary");
    expect(within(summary).getByText("students.csv")).toBeInTheDocument();
    expect(within(summary).getByText("追加")).toBeInTheDocument();
    expect(within(summary).getByText("件数").nextSibling).toHaveTextContent(
      "2",
    );
    expect(within(summary).getByText("成功数").nextSibling).toHaveTextContent(
      "2",
    );
    expect(within(summary).getByText("エラー数").nextSibling).toHaveTextContent(
      "0",
    );
    expect(within(summary).getByText("開始日時")).toBeInTheDocument();
    expect(within(summary).getByText("終了日時")).toBeInTheDocument();
  });

  it("開始・終了日時が未設定のときは「-」で表示する", () => {
    render(
      <Presenter
        {...defaultProps}
        data={{ ...completed, started_at: null, finished_at: null }}
      />,
    );

    const summary = screen.getByTestId("import-summary");
    expect(within(summary).getByText("開始日時").nextSibling).toHaveTextContent(
      "-",
    );
    expect(within(summary).getByText("終了日時").nextSibling).toHaveTextContent(
      "-",
    );
  });

  it("ステータスを日本語で表示する", () => {
    render(<Presenter {...defaultProps} />);

    expect(screen.getByText("完了")).toBeInTheDocument();
  });

  describe("取り込んだ生徒タブ", () => {
    it("生徒を表で表示し、新規と更新を区別する", () => {
      render(<Presenter {...defaultProps} />);

      const headers = screen
        .getAllByRole("columnheader")
        .map((h) => h.textContent);
      expect(headers).toEqual([
        "氏名",
        "氏名カナ",
        "メール",
        "生徒コード",
        "学年",
        "学級",
        "区分",
      ]);
      const row = screen.getByText("山田太郎").closest("tr")!;
      expect(within(row).getByText("TST-ABC123")).toBeInTheDocument();
      expect(within(row).getByText("高１生")).toBeInTheDocument();
      expect(within(row).getByText("新規")).toBeInTheDocument();
      expect(
        within(screen.getByText("鈴木花子").closest("tr")!).getByText("更新"),
      ).toBeInTheDocument();
    });

    it("学級・学年・生徒コードが無い生徒は「-」で表示する", () => {
      render(<Presenter {...defaultProps} />);

      const row = screen.getByText("鈴木花子").closest("tr")!;
      expect(within(row).getAllByText("-")).toHaveLength(3);
    });

    it("生徒がいないときは空の表示にする", () => {
      render(
        <Presenter {...defaultProps} data={{ ...completed, students: [] }} />,
      );

      expect(
        screen.getByText("取り込まれた生徒はいません"),
      ).toBeInTheDocument();
    });
  });

  describe("エラータブ", () => {
    it("行番号とメッセージを表示する", () => {
      render(
        <Presenter
          {...defaultProps}
          data={failedWithErrors}
          activeTab="errors"
        />,
      );

      expect(screen.getByText("氏名を入力してください")).toBeInTheDocument();
      expect(screen.getByText("メールが不正です")).toBeInTheDocument();
      expect(screen.getByText("3")).toBeInTheDocument();
    });

    it("完了でエラーが無いときは、エラーが無いことを表示する", () => {
      render(<Presenter {...defaultProps} activeTab="errors" />);

      expect(screen.getByText("エラーはありません")).toBeInTheDocument();
    });

    it("失敗でエラー行が記録されていないときは、原因の確認先を案内する", () => {
      render(
        <Presenter
          {...defaultProps}
          data={{ ...failedWithErrors, error_count: 0, errors: [] }}
          activeTab="errors"
        />,
      );

      expect(
        screen.getByText(
          "行ごとのエラーは記録されていません。ファイルを確認し、解決しない場合は管理者に連絡してください。",
        ),
      ).toBeInTheDocument();
      expect(screen.queryByText("エラーはありません")).toBeNull();
    });
  });

  describe("タブ", () => {
    it("件数つきのタブを表示し、選択で onTabChange が呼ばれる", () => {
      const onTabChange = vi.fn();
      render(
        <Presenter
          {...defaultProps}
          data={failedWithErrors}
          onTabChange={onTabChange}
        />,
      );

      expect(
        screen.getByRole("tab", { name: "取り込んだ生徒 (0)" }),
      ).toBeInTheDocument();
      fireEvent.click(screen.getByRole("tab", { name: "エラー (2)" }));

      expect(onTabChange).toHaveBeenCalledWith("errors");
    });
  });

  describe("ステータスごとの案内", () => {
    it("完了のときは案内を表示しない", () => {
      render(<Presenter {...defaultProps} />);

      expect(screen.queryByRole("alert")).toBeNull();
    });

    it.each(["processing", "pending"] as const)(
      "%s のときは再読み込みの案内とボタンを表示する",
      (status) => {
        const onReload = vi.fn();
        render(
          <Presenter
            {...defaultProps}
            data={{ ...completed, status, finished_at: null }}
            onReload={onReload}
          />,
        );

        expect(
          screen.getByText(
            "処理中です。しばらくしてから再読み込みしてください。",
          ),
        ).toBeInTheDocument();
        fireEvent.click(screen.getByRole("button", { name: "再読み込み" }));
        expect(onReload).toHaveBeenCalledTimes(1);
      },
    );

    it("失敗のときは、生徒が1件も登録されていないことを案内する", () => {
      render(<Presenter {...defaultProps} data={failedWithErrors} />);

      expect(
        screen.getByText(
          "失敗したため、この取り込みでは生徒は1件も登録されていません。",
        ),
      ).toBeInTheDocument();
    });
  });

  describe("CSVエクスポート", () => {
    it("ボタンで onExport が呼ばれる", () => {
      const onExport = vi.fn();
      render(<Presenter {...defaultProps} onExport={onExport} />);

      fireEvent.click(screen.getByRole("button", { name: "CSVエクスポート" }));

      expect(onExport).toHaveBeenCalledTimes(1);
    });

    it("実行中はボタンを無効にする(二重押し防止)", () => {
      render(<Presenter {...defaultProps} exporting />);

      expect(
        screen.getByRole("button", { name: "CSVエクスポート" }),
      ).toBeDisabled();
    });

    it("取り込まれた生徒がいないときは無効にする", () => {
      render(<Presenter {...defaultProps} data={failedWithErrors} />);

      expect(
        screen.getByRole("button", { name: "CSVエクスポート" }),
      ).toBeDisabled();
    });
  });

  describe("再読み込みに失敗したとき", () => {
    it("ヘッダーと内容を残したまま、再試行できるエラーを表示する", () => {
      const onRetry = vi.fn();
      render(<Presenter {...defaultProps} refreshError onRetry={onRetry} />);

      expect(screen.getByText("山田太郎")).toBeInTheDocument();
      expect(
        screen.getByRole("heading", { name: "インポート履歴詳細" }),
      ).toBeInTheDocument();
      fireEvent.click(screen.getByRole("button", { name: "再試行" }));
      expect(onRetry).toHaveBeenCalledTimes(1);
    });

    it("失敗していないときはエラーを表示しない", () => {
      render(<Presenter {...defaultProps} />);

      expect(screen.queryByRole("button", { name: "再試行" })).toBeNull();
    });
  });
});
