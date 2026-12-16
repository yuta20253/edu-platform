import { NextRequest } from "next/server";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { backendFetch } from "@/libs/server/backend/fetch";
import {
  BackendFetchError,
  BackendUnauthorizedError,
} from "@/libs/server/backend/error";
import { GET } from "./route";

vi.mock("@/libs/server/backend/fetch", () => ({
  backendFetch: vi.fn(),
}));

const get = (query: string) =>
  GET(new NextRequest(`http://localhost/api/teacher/import_histories${query}`));

describe("GET /api/teacher/import_histories", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(backendFetch).mockResolvedValue({
      status: 200,
      data: { import_histories: [], meta: {} },
      setCookie: null,
    });
  });

  it("許可したクエリをバックエンドへ転送する", async () => {
    await get(
      "?page=2&per_page=50&status=failed&from=2026-12-01&to=2026-12-31&sort=total_count&order=asc",
    );

    expect(backendFetch).toHaveBeenCalledTimes(1);
    const [path] = vi.mocked(backendFetch).mock.calls[0];
    const url = new URL(`http://localhost${path}`);
    expect(url.pathname).toBe("/api/v1/teacher/import_histories");
    expect(Object.fromEntries(url.searchParams)).toEqual({
      page: "2",
      per_page: "50",
      status: "failed",
      from: "2026-12-01",
      to: "2026-12-31",
      sort: "total_count",
      order: "asc",
    });
  });

  it("許可していないクエリ(他ユーザーの絞り込みなど)は転送しない", async () => {
    await get("?user_id=99&unit_id=1&course_id=2&page=1");

    const [path] = vi.mocked(backendFetch).mock.calls[0];
    const url = new URL(`http://localhost${path}`);
    expect(Object.fromEntries(url.searchParams)).toEqual({ page: "1" });
  });

  it("空のクエリは転送しない", async () => {
    await get("?status=&from=");

    expect(backendFetch).toHaveBeenCalledWith(
      "/api/v1/teacher/import_histories?",
    );
  });

  it("バックエンドのレスポンスとステータスをそのまま返す", async () => {
    vi.mocked(backendFetch).mockResolvedValue({
      status: 200,
      data: { import_histories: [{ id: 1 }], meta: { total_count: 1 } },
      setCookie: "session=abc",
    });

    const res = await get("");

    expect(res.status).toBe(200);
    expect(await res.json()).toEqual({
      import_histories: [{ id: 1 }],
      meta: { total_count: 1 },
    });
    expect(res.headers.get("set-cookie")).toBe("session=abc");
  });

  it("未認証のときは 401 を返す", async () => {
    vi.mocked(backendFetch).mockRejectedValue(new BackendUnauthorizedError());

    const res = await get("");

    expect(res.status).toBe(401);
  });

  it("バックエンドが失敗したときはそのステータスを返す", async () => {
    vi.mocked(backendFetch).mockRejectedValue(
      new BackendFetchError(503, "unavailable"),
    );

    const res = await get("");

    expect(res.status).toBe(503);
  });
});
