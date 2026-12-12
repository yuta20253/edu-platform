import type { ImportMode, ImportStatus } from "@/types/common/import_history";

// 取り込みに成功した生徒。action は新規作成(created)か既存の更新(updated)
export type ImportHistoryDetailStudent = {
  id: number;
  name: string;
  name_kana: string;
  email: string;
  student_number: string | null;
  grade: string | null;
  school_class: string | null;
  action: "created" | "updated";
};

// 行ごとのエラー
export type ImportHistoryDetailError = {
  row_number: number;
  message: string;
};

export type ImportHistoryDetailData = {
  id: number;
  file_name: string;
  status: ImportStatus;
  mode: ImportMode;
  total_count: number;
  success_count: number;
  error_count: number;
  started_at: string | null;
  finished_at: string | null;
  created_at: string;
  students: ImportHistoryDetailStudent[];
  errors: ImportHistoryDetailError[];
};

export type DetailTabValue = "students" | "errors";
