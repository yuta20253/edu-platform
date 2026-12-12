import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { GET } from "./route";

const cookieGetAll = vi.fn();
vi.mock("next/headers", () => ({
  cookies: async () => ({ getAll: cookieGetAll }),
}));

const get = (id: string) =>
  GET(
    new Request(`http://localhost/api/teacher/import_histories/${id}/export`),
    { params: Promise.resolve({ id }) },
  );

const csvResponse = () =>
  new Response("﻿氏名,氏名カナ\n山田太郎,ヤマダタロウ\n", {
    status: 200,
    headers: {
      "content-type": "text/csv; charset=UTF-8",
      "content-disposition": 'attachment; filename="import_history_7.csv"',
    },
  });

describe("GET /api/teacher/import_histories/[id]/export", () => {
  const fetchMock = vi.fn();

  beforeEach(() => {
    vi.clearAllMocks();
    vi.stubGlobal("fetch", fetchMock);
    vi.stubEnv("API_URL", "http://backend.test");
    cookieGetAll.mockReturnValue([{ name: "_session", value: "abc" }]);
    fetchMock.mockResolvedValue(csvResponse());
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.unstubAllEnvs();
  });

  it("Cookie を付けてバックエンドのエクスポートを取得する", async () => {
    await get("7");

    expect(fetchMock).toHaveBeenCalledWith(
      "http://backend.test/api/v1/teacher/import_histories/7/export",
      expect.objectContaining({ headers: { Cookie: "_session=abc" } }),
    );
  });

  it("CSV の本文と Content-Type・Content-Disposition をそのまま返す", async () => {
    const res = await get("7");

    expect(res.status).toBe(200);
    expect(res.headers.get("content-type")).toBe("text/csv; charset=UTF-8");
    expect(res.headers.get("content-disposition")).toBe(
      'attachment; filename="import_history_7.csv"',
    );
    expect(await res.text()).toBe("﻿氏名,氏名カナ\n山田太郎,ヤマダタロウ\n");
  });

  it.each(["abc", "1abc", "1/2", "-1", ""])(
    "数値以外のID(%s)はバックエンドへ問い合わせず 400 を返す",
    async (id) => {
      const res = await get(id);

      expect(res.status).toBe(400);
      expect(fetchMock).not.toHaveBeenCalled();
    },
  );

  it("API_URL が未設定のときは 500 を返す", async () => {
    vi.stubEnv("API_URL", "");

    const res = await get("7");

    expect(res.status).toBe(500);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it.each([
    [401, "UNAUTHORIZED"],
    [404, "NOT_FOUND"],
  ])("バックエンドが %i のときは %s を返す", async (status, message) => {
    fetchMock.mockResolvedValue(new Response("", { status }));

    const res = await get("7");

    expect(res.status).toBe(status);
    expect(await res.json()).toEqual({ message });
  });

  it("バックエンドが 5xx のときはそのステータスで返す", async () => {
    fetchMock.mockResolvedValue(new Response("", { status: 503 }));

    const res = await get("7");

    expect(res.status).toBe(503);
  });

  it("バックエンドへの接続に失敗したときは 500 を返す", async () => {
    fetchMock.mockRejectedValue(new TypeError("fetch failed"));

    const res = await get("7");

    expect(res.status).toBe(500);
  });
});
