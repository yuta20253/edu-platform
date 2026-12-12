import { backendFetch } from "@/libs/server/backend/fetch";
import { handleBackendRouteError } from "@/libs/server/backend/handleRouteError";
import { isNumericId } from "@/libs/server/routeParams";
import { NextResponse } from "next/server";

type Params = { params: Promise<{ id: string }> };

// 教員のインポート履歴詳細の取得。他の教員の履歴はバックエンドが 404 を返す
export async function GET(_request: Request, { params }: Params) {
  const { id } = await params;

  // id は数値IDのみ許容。不正値は バックエンドへ問い合わせる前に弾く
  if (!isNumericId(id)) {
    return NextResponse.json({ message: "BAD_REQUEST" }, { status: 400 });
  }

  try {
    const { status, data, setCookie } = await backendFetch(
      `/api/v1/teacher/import_histories/${id}`,
    );

    const res = NextResponse.json(data, { status });
    if (setCookie) res.headers.set("set-cookie", setCookie);
    return res;
  } catch (error) {
    return handleBackendRouteError(error, "インポート履歴の取得に失敗しました");
  }
}
