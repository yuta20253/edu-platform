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

const get = (id: string) =>
  GET(new Request(`http://localhost/api/teacher/import_histories/${id}`), {
    params: Promise.resolve({ id }),
  });

describe("GET /api/teacher/import_histories/[id]", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(backendFetch).mockResolvedValue({
      status: 200,
      data: { id: 7, students: [], errors: [] },
      setCookie: null,
    });
  });

  it("指定したIDの履歴をバックエンドへ問い合わせ、レスポンスをそのまま返す", async () => {
    const res = await get("7");

    expect(backendFetch).toHaveBeenCalledWith(
      "/api/v1/teacher/import_histories/7",
    );
    expect(res.status).toBe(200);
    expect(await res.json()).toEqual({ id: 7, students: [], errors: [] });
  });

  it("バックエンドが返した set-cookie を引き継ぐ", async () => {
    vi.mocked(backendFetch).mockResolvedValue({
      status: 200,
      data: {},
      setCookie: "session=abc",
    });

    const res = await get("7");

    expect(res.headers.get("set-cookie")).toBe("session=abc");
  });

  it.each(["abc", "1abc", "1/2", "-1", "1.5", ""])(
    "数値以外のID(%s)はバックエンドへ問い合わせず 400 を返す",
    async (id) => {
      const res = await get(id);

      expect(res.status).toBe(400);
      expect(backendFetch).not.toHaveBeenCalled();
    },
  );

  it("他の教員の履歴など、バックエンドが 404 のときは 404 を返す", async () => {
    vi.mocked(backendFetch).mockRejectedValue(
      new BackendFetchError(404, "not found", '{"errors":["見つかりません"]}'),
    );

    const res = await get("7");

    expect(res.status).toBe(404);
  });

  it("未認証のときは 401 を返す", async () => {
    vi.mocked(backendFetch).mockRejectedValue(new BackendUnauthorizedError());

    const res = await get("7");

    expect(res.status).toBe(401);
  });
});
