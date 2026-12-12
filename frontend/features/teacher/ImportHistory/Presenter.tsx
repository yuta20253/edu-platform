"use client";

import Link from "next/link";
import { isValid } from "date-fns";
import { ja } from "date-fns/locale";
import {
  Alert,
  Box,
  Button,
  Chip,
  FormControl,
  IconButton,
  InputAdornment,
  Link as MuiLink,
  InputLabel,
  MenuItem,
  Select,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TableSortLabel,
  Typography,
} from "@mui/material";
import ClearIcon from "@mui/icons-material/Clear";
import { DatePicker, LocalizationProvider } from "@mui/x-date-pickers";
import { AdapterDateFns } from "@mui/x-date-pickers/AdapterDateFns";
import { jaJP } from "@mui/x-date-pickers/locales";
import { colors } from "@/app/theme/colors";
import { EmptyState } from "@/components/ui/EmptyState";
import { PaginationBar } from "@/components/ui/PaginationBar";
import { PerPageSelect } from "@/components/ui/PerPageSelect";
import { TableCard } from "@/components/ui/TableCard";
import {
  importModeLabel,
  importStatusColor,
  importStatusLabel,
} from "@/constants/import_status";
import { PER_PAGE_OPTIONS } from "@/constants/pagination";
import { dateToInput, dateToParam } from "@/libs/ui/dateInput";
import { formatDateTime } from "@/libs/ui/formatDate";
import type { ImportStatus } from "@/types/common/import_history";
import type {
  ImportHistoriesData,
  ImportHistoryFilters,
  ImportHistoryOrder,
  ImportHistorySort,
} from "./types";

// DatePickerは入力の途中で、まだ確定していないInvalid Dateをonchangeへ渡すことがある。
// これをそのままフィルタへ反映すると検索が走り日付欄の表示も乱れるため、
// 確定した値(null または有効なDate)のときだけ反映する。
const isCommittedDate = (date: Date | null) => !date || isValid(date);

const STATUS_OPTIONS: ImportStatus[] = [
  "pending",
  "processing",
  "completed",
  "failed",
];

// 取り込みがまだ終わっていない状態。この間は結果が確定していない
const UNFINISHED_STATUSES: ImportStatus[] = ["pending", "processing"];

const compactFieldSx = {
  "& .MuiOutlinedInput-root": {
    borderRadius: "2px",
    fontSize: "0.8125rem",
  },
  "& .MuiInputLabel-root": {
    fontSize: "0.8125rem",
  },
};

type Props = {
  data: ImportHistoriesData;
  filters: ImportHistoryFilters;
  sort: ImportHistorySort;
  order: ImportHistoryOrder;
  page: number;
  perPage: number;
  onStatusChange: (status: ImportStatus | "") => void;
  onFromChange: (from: string) => void;
  onToChange: (to: string) => void;
  onSortChange: (sort: ImportHistorySort) => void;
  onPageChange: (page: number) => void;
  onPerPageChange: (perPage: number) => void;
  onClearFilters: () => void;
  onReload: () => void;
};

export const Presenter = ({
  data,
  filters,
  sort,
  order,
  page,
  perPage,
  onStatusChange,
  onFromChange,
  onToChange,
  onSortChange,
  onPageChange,
  onPerPageChange,
  onClearFilters,
  onReload,
}: Props) => {
  const { import_histories: histories, meta } = data;

  const fromDate = dateToInput(filters.from);
  const toDate = dateToInput(filters.to);
  const dateRangeInvalid = !!fromDate && !!toDate && fromDate > toDate;
  const hasActiveFilters = !!filters.status || !!filters.from || !!filters.to;
  const hasUnfinished = histories.some((history) =>
    UNFINISHED_STATUSES.includes(history.status),
  );

  const sortLabel = (key: ImportHistorySort, label: string) => (
    <TableSortLabel
      active={sort === key}
      direction={sort === key ? order : "asc"}
      onClick={() => onSortChange(key)}
    >
      {label}
    </TableSortLabel>
  );

  return (
    <Box sx={{ p: 3 }}>
      <Box
        sx={{
          display: "flex",
          alignItems: "baseline",
          gap: 1.5,
          mb: 3,
          pb: 1.5,
          borderBottom: `2px solid ${colors.border.light}`,
        }}
      >
        <Typography
          variant="h5"
          component="h1"
          fontWeight={600}
          sx={{ color: colors.text.primary, letterSpacing: 0.3 }}
        >
          インポート履歴
        </Typography>
        <Typography variant="body2" sx={{ color: colors.text.muted }}>
          {meta.total_count} 件
        </Typography>
        <Button
          component={Link}
          href="/teacher/csv-import"
          size="small"
          sx={{ ml: "auto", textTransform: "none" }}
        >
          CSVインポートに戻る
        </Button>
      </Box>

      {hasUnfinished && (
        <Alert
          severity="info"
          sx={{ mb: 1.5 }}
          action={
            <Button color="inherit" size="small" onClick={onReload}>
              再読み込み
            </Button>
          }
        >
          処理中のインポートがあります。しばらくしてから再読み込みしてください。
        </Alert>
      )}

      {/* フィルタ */}
      <Box
        sx={{
          display: "flex",
          flexWrap: "wrap",
          alignItems: "flex-start",
          gap: 1.25,
          mb: 1.5,
          p: 1.5,
          bgcolor: colors.surface.default,
        }}
      >
        <FormControl size="small" sx={{ minWidth: 110, ...compactFieldSx }}>
          <InputLabel id="teacher-import-history-status-label">
            ステータス
          </InputLabel>
          <Select
            labelId="teacher-import-history-status-label"
            label="ステータス"
            value={filters.status}
            onChange={(e) =>
              onStatusChange(e.target.value as ImportStatus | "")
            }
            endAdornment={
              filters.status && (
                <InputAdornment position="end" sx={{ mr: 2 }}>
                  <IconButton
                    aria-label="ステータスをクリア"
                    size="small"
                    onClick={(e) => {
                      e.stopPropagation();
                      onStatusChange("");
                    }}
                  >
                    <ClearIcon fontSize="inherit" />
                  </IconButton>
                </InputAdornment>
              )
            }
          >
            <MenuItem value="">すべて</MenuItem>
            {STATUS_OPTIONS.map((status) => (
              <MenuItem key={status} value={status}>
                {importStatusLabel[status]}
              </MenuItem>
            ))}
          </Select>
        </FormControl>

        <LocalizationProvider
          dateAdapter={AdapterDateFns}
          adapterLocale={ja}
          localeText={
            jaJP.components.MuiLocalizationProvider.defaultProps.localeText
          }
        >
          <DatePicker
            label="開始日"
            format="yyyy/MM/dd"
            value={fromDate}
            maxDate={toDate ?? undefined}
            onChange={(date) => {
              if (isCommittedDate(date)) onFromChange(dateToParam(date));
            }}
            slotProps={{
              textField: {
                size: "small",
                sx: { width: 220, ...compactFieldSx },
              },
              field: { clearable: true },
            }}
          />
          <DatePicker
            label="終了日"
            format="yyyy/MM/dd"
            value={toDate}
            minDate={fromDate ?? undefined}
            onChange={(date) => {
              if (isCommittedDate(date)) onToChange(dateToParam(date));
            }}
            slotProps={{
              textField: {
                size: "small",
                error: dateRangeInvalid,
                helperText: dateRangeInvalid
                  ? "終了日は開始日以降の日付を指定してください"
                  : undefined,
                sx: { width: 220, ...compactFieldSx },
              },
              field: { clearable: true },
            }}
          />
        </LocalizationProvider>

        {hasActiveFilters && (
          <Button
            size="small"
            onClick={onClearFilters}
            sx={{
              color: colors.text.muted,
              textTransform: "none",
              fontSize: "0.8125rem",
            }}
          >
            フィルタを全てクリア
          </Button>
        )}
      </Box>

      {/* 表示件数 */}
      <Box sx={{ display: "flex", justifyContent: "flex-end", mb: 1.5 }}>
        <PerPageSelect
          value={perPage}
          options={PER_PAGE_OPTIONS}
          onChange={onPerPageChange}
        />
      </Box>

      <TableCard density="compact">
        {histories.length === 0 ? (
          hasActiveFilters ? (
            <EmptyState message="条件に一致するインポート履歴が見つかりません" />
          ) : (
            <EmptyState
              message="インポート履歴がありません"
              action={
                <Button component={Link} href="/teacher/csv-import">
                  CSVインポートへ
                </Button>
              }
            />
          )
        ) : (
          <TableContainer>
            <Table size="small">
              <TableHead>
                <TableRow sx={{ bgcolor: colors.surface.light }}>
                  <TableCell sx={{ fontWeight: 600 }}>
                    {sortLabel("created_at", "日時")}
                  </TableCell>
                  <TableCell sx={{ fontWeight: 600 }}>ファイル名</TableCell>
                  <TableCell sx={{ fontWeight: 600 }}>モード</TableCell>
                  <TableCell sx={{ fontWeight: 600 }} align="right">
                    {sortLabel("total_count", "件数")}
                  </TableCell>
                  <TableCell sx={{ fontWeight: 600 }} align="right">
                    {sortLabel("success_count", "成功数")}
                    {" / "}
                    {sortLabel("error_count", "エラー数")}
                  </TableCell>
                  <TableCell sx={{ fontWeight: 600 }}>
                    {sortLabel("status", "ステータス")}
                  </TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {histories.map((history) => (
                  <TableRow key={history.id}>
                    <TableCell>{formatDateTime(history.created_at)}</TableCell>
                    <TableCell sx={{ wordBreak: "break-all" }}>
                      <MuiLink
                        component={Link}
                        href={`/teacher/csv-import/history/${history.id}`}
                        underline="hover"
                      >
                        {history.file_name}
                      </MuiLink>
                    </TableCell>
                    <TableCell>{importModeLabel[history.mode]}</TableCell>
                    <TableCell align="right">{history.total_count}</TableCell>
                    <TableCell align="right">
                      {history.success_count} / {history.error_count}
                    </TableCell>
                    <TableCell>
                      <Chip
                        label={importStatusLabel[history.status]}
                        size="small"
                        color={importStatusColor[history.status]}
                        variant="filled"
                        sx={{
                          borderRadius: "3px",
                          fontWeight: 600,
                          fontSize: "0.7rem",
                          color: colors.text.inverse,
                        }}
                      />
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        )}
      </TableCard>

      <PaginationBar
        totalPages={meta.total_pages}
        page={page}
        onChange={onPageChange}
      />
    </Box>
  );
};
