import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { extractFileName, saveBlob } from "./downloadBlob";

describe("extractFileName", () => {
  it("ヘッダーが無いときは null を返す", () => {
    expect(extractFileName(undefined)).toBeNull();
    expect(extractFileName("")).toBeNull();
  });

  it("素の filename を取り出す", () => {
    expect(
      extractFileName('attachment; filename="import_history_7.csv"'),
    ).toBe("import_history_7.csv");
    expect(extractFileName("attachment; filename=import_history_7.csv")).toBe(
      "import_history_7.csv",
    );
  });

  it("RFC5987 形式(filename*=UTF-8'')を優先してデコードする", () => {
    expect(
      extractFileName(
        "attachment; filename=\"fallback.csv\"; filename*=UTF-8''%E5%B1%A5%E6%AD%B4.csv",
      ),
    ).toBe("履歴.csv");
  });

  it("RFC5987 のデコードに失敗したときは素の filename に委ねる", () => {
    expect(
      extractFileName(
        "attachment; filename*=UTF-8''%E0%A4%A; filename=\"plain.csv\"",
      ),
    ).toBe("plain.csv");
  });

  it("filename が無いときは null を返す", () => {
    expect(extractFileName("attachment")).toBeNull();
  });
});

describe("saveBlob", () => {
  const createObjectURL = vi.fn(() => "blob:mock");
  const revokeObjectURL = vi.fn();

  beforeEach(() => {
    vi.useFakeTimers();
    vi.stubGlobal("URL", { createObjectURL, revokeObjectURL });
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it("指定したファイル名でダウンロードを開始し、ダウンロード要素を残さない", () => {
    const click = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(function (this: HTMLAnchorElement) {
        expect(this.download).toBe("out.csv");
        expect(this.href).toBe("blob:mock");
      });
    const blob = new Blob(["a"], { type: "text/csv" });

    saveBlob(blob, "out.csv");

    expect(createObjectURL).toHaveBeenCalledWith(blob);
    expect(click).toHaveBeenCalledTimes(1);
    expect(document.querySelector("a[download]")).toBeNull();
  });

  it("URL は click の直後ではなく、遅延させて破棄する", () => {
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => {});

    saveBlob(new Blob(["a"]), "out.csv");
    expect(revokeObjectURL).not.toHaveBeenCalled();

    vi.runAllTimers();
    expect(revokeObjectURL).toHaveBeenCalledWith("blob:mock");
  });
});
