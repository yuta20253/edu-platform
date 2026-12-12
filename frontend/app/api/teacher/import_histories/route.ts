import { backendFetch } from "@/libs/server/backend/fetch";
import { handleBackendRouteError } from "@/libs/server/backend/handleRouteError";
import { type NextRequest, NextResponse } from "next/server";

// 教員は自分の実行分しか参照できないため、実行者を指定する user_id などは転送しない。
const FORWARD_PARAM_KEYS = [
  "page",
  "per_page",
  "status",
  "from",
  "to",
  "sort",
  "order",
] as const;

// 教員のインポート履歴一覧の取得
export async function GET(request: NextRequest) {
  const { searchParams } = request.nextUrl;
  const params = new URLSearchParams();
  for (const key of FORWARD_PARAM_KEYS) {
    const value = searchParams.get(key);
    if (value) params.set(key, value);
  }

  try {
    const { status, data, setCookie } = await backendFetch(
      `/api/v1/teacher/import_histories?${params.toString()}`,
    );

    const res = NextResponse.json(data, { status });
    if (setCookie) res.headers.set("set-cookie", setCookie);
    return res;
  } catch (error) {
    return handleBackendRouteError(error, "インポート履歴の取得に失敗しました");
  }
}
