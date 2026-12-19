import { ImportHistoryDetail } from "@/features/teacher/ImportHistoryDetail";
import { isNumericId } from "@/libs/server/routeParams";
import { notFound } from "next/navigation";

type Props = { params: Promise<{ historyId: string }> };

export default async function CsvImportHistoryDetailPage({ params }: Props) {
  const { historyId } = await params;

  // id が数値でない場合はBFFへ問い合わせず404にする
  if (!isNumericId(historyId)) {
    notFound();
  }

  // 履歴を切り替えたときに前の履歴の内容や選択タブが残らないよう、key で作り直す
  return <ImportHistoryDetail key={historyId} historyId={Number(historyId)} />;
}
