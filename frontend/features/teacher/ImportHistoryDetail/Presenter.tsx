"use client";

import Link from "next/link";
import type { ReactNode } from "react";
import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  IconButton,
  Tab,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Tabs,
  Typography,
} from "@mui/material";
import ArrowBackIcon from "@mui/icons-material/ArrowBack";
import FileDownloadIcon from "@mui/icons-material/FileDownload";
import { colors } from "@/app/theme/colors";
import { EmptyState } from "@/components/ui/EmptyState";
import { ErrorState } from "@/components/ui/ErrorState";
import { TableCard } from "@/components/ui/TableCard";
import {
  importModeLabel,
  importStatusColor,
  importStatusLabel,
} from "@/constants/import_status";
import { formatDateTime } from "@/libs/ui/formatDate";
import type {
  DetailTabValue,
  ImportHistoryDetailData,
  ImportHistoryDetailError,
  ImportHistoryDetailStudent,
} from "./types";

const ACTION_LABEL: Record<ImportHistoryDetailStudent["action"], string> = {
  created: "新規",
  updated: "更新",
};

type Props = {
  data: ImportHistoryDetailData;
  activeTab: DetailTabValue;
  exporting: boolean;
  // 表示中に再読み込みして失敗したか。内容は残したまま、再試行できるエラーを出す
  refreshError: boolean;
  onTabChange: (tab: DetailTabValue) => void;
  onExport: () => void;
  onReload: () => void;
  onRetry: () => void;
};

const SummaryItem = ({
  label,
  children,
}: {
  label: string;
  children: ReactNode;
}) => (
  <Box sx={{ minWidth: 140 }}>
    <Typography
      variant="caption"
      sx={{ color: colors.text.muted, display: "block", mb: 0.5 }}
    >
      {label}
    </Typography>
    <Typography variant="body2" sx={{ fontWeight: 500 }}>
      {children}
    </Typography>
  </Box>
);

const StudentTable = ({
  students,
}: {
  students: ImportHistoryDetailStudent[];
}) => {
  if (students.length === 0) {
    return <EmptyState message="取り込まれた生徒はいません" />;
  }

  return (
    <TableContainer>
      <Table size="small">
        <TableHead>
          <TableRow sx={{ bgcolor: colors.surface.light }}>
            {[
              "氏名",
              "氏名カナ",
              "メール",
              "生徒コード",
              "学年",
              "学級",
              "区分",
            ].map((label) => (
              <TableCell key={label} sx={{ fontWeight: 600 }}>
                {label}
              </TableCell>
            ))}
          </TableRow>
        </TableHead>
        <TableBody>
          {students.map((student) => (
            <TableRow key={student.id}>
              <TableCell>{student.name}</TableCell>
              <TableCell>{student.name_kana}</TableCell>
              <TableCell sx={{ wordBreak: "break-all" }}>
                {student.email}
              </TableCell>
              <TableCell>{student.student_number ?? "-"}</TableCell>
              <TableCell>{student.grade ?? "-"}</TableCell>
              <TableCell>{student.school_class ?? "-"}</TableCell>
              <TableCell>{ACTION_LABEL[student.action]}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  );
};

const ErrorTable = ({
  errors,
  failed,
}: {
  errors: ImportHistoryDetailError[];
  failed: boolean;
}) => {
  if (errors.length === 0) {
    // 失敗なのに行エラーが無いのは、行の処理以外(サーバー側の問題など)で止まったとき
    return (
      <EmptyState
        message={
          failed
            ? "行ごとのエラーは記録されていません。ファイルを確認し、解決しない場合は管理者に連絡してください。"
            : "エラーはありません"
        }
      />
    );
  }

  return (
    <TableContainer>
      <Table size="small">
        <TableHead>
          <TableRow sx={{ bgcolor: colors.surface.light }}>
            <TableCell align="right" sx={{ fontWeight: 600, width: 100 }}>
              行番号
            </TableCell>
            <TableCell sx={{ fontWeight: 600 }}>メッセージ</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {errors.map((error, index) => (
            <TableRow key={`${error.row_number}-${index}`}>
              <TableCell align="right">{error.row_number}</TableCell>
              <TableCell>{error.message}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  );
};

export const Presenter = ({
  data,
  activeTab,
  exporting,
  refreshError,
  onTabChange,
  onExport,
  onReload,
  onRetry,
}: Props) => {
  const unfinished = data.status === "processing" || data.status === "pending";
  const failed = data.status === "failed";

  return (
    <Box sx={{ p: 3 }}>
      {/* ヘッダー */}
      <Box
        sx={{
          display: "flex",
          alignItems: "center",
          gap: 1.5,
          mb: 3,
          pb: 1.5,
          borderBottom: `2px solid ${colors.border.light}`,
        }}
      >
        <IconButton
          component={Link}
          href="/teacher/csv-import/history"
          size="small"
          aria-label="インポート履歴一覧へ戻る"
        >
          <ArrowBackIcon fontSize="small" />
        </IconButton>
        <Typography
          variant="h5"
          component="h1"
          fontWeight={600}
          sx={{ color: colors.text.primary, letterSpacing: 0.3 }}
        >
          インポート履歴詳細
        </Typography>
        <Chip
          label={importStatusLabel[data.status]}
          size="small"
          color={importStatusColor[data.status]}
          variant="filled"
          sx={{
            borderRadius: "3px",
            fontWeight: 600,
            fontSize: "0.7rem",
            color: colors.text.inverse,
          }}
        />
        <Box sx={{ flexGrow: 1 }} />
        <Button
          variant="outlined"
          size="small"
          onClick={onExport}
          disabled={exporting || data.students.length === 0}
          startIcon={
            exporting ? (
              <CircularProgress size={16} color="inherit" />
            ) : (
              <FileDownloadIcon fontSize="small" />
            )
          }
          sx={{ borderRadius: "2px", textTransform: "none" }}
        >
          CSVエクスポート
        </Button>
      </Box>

      {refreshError && (
        // ErrorState 自身の余白(p: 3)ぶんを打ち消して、ページの余白と揃える
        <Box sx={{ mx: -3, my: -1 }}>
          <ErrorState
            message="最新の状態の取得に失敗しました"
            onRetry={onRetry}
          />
        </Box>
      )}

      {unfinished && (
        <Alert
          severity="info"
          sx={{ mb: 2 }}
          action={
            <Button color="inherit" size="small" onClick={onReload}>
              再読み込み
            </Button>
          }
        >
          処理中です。しばらくしてから再読み込みしてください。
        </Alert>
      )}

      {failed && (
        <Alert severity="warning" sx={{ mb: 2 }}>
          失敗したため、この取り込みでは生徒は1件も登録されていません。
        </Alert>
      )}

      {/* 実行結果サマリー */}
      <Box
        data-testid="import-summary"
        sx={{
          display: "flex",
          flexWrap: "wrap",
          gap: 3,
          mb: 3,
          p: 2,
          bgcolor: colors.surface.default,
          border: `1px solid ${colors.border.light}`,
        }}
      >
        <SummaryItem label="ファイル名">{data.file_name}</SummaryItem>
        <SummaryItem label="モード">{importModeLabel[data.mode]}</SummaryItem>
        <SummaryItem label="件数">{data.total_count}</SummaryItem>
        <SummaryItem label="成功数">{data.success_count}</SummaryItem>
        <SummaryItem label="エラー数">{data.error_count}</SummaryItem>
        <SummaryItem label="実行日時">
          {formatDateTime(data.created_at)}
        </SummaryItem>
        <SummaryItem label="開始日時">
          {formatDateTime(data.started_at)}
        </SummaryItem>
        <SummaryItem label="終了日時">
          {formatDateTime(data.finished_at)}
        </SummaryItem>
      </Box>

      {/* タブ */}
      <Box sx={{ borderBottom: `1px solid ${colors.border.light}`, mb: 2 }}>
        <Tabs
          value={activeTab}
          onChange={(_, value: DetailTabValue) => onTabChange(value)}
        >
          <Tab
            label={`取り込んだ生徒 (${data.students.length})`}
            value="students"
          />
          <Tab label={`エラー (${data.errors.length})`} value="errors" />
        </Tabs>
      </Box>

      <TableCard density="compact" mb={0}>
        {activeTab === "students" ? (
          <StudentTable students={data.students} />
        ) : (
          <ErrorTable errors={data.errors} failed={failed} />
        )}
      </TableCard>
    </Box>
  );
};
