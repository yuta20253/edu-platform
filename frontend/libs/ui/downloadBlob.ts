// Content-Disposition から filename を取り出す。
// RFC5987 形式（filename*=UTF-8''...）と素の filename の両方に対応する。
export const extractFileName = (contentDisposition: string | undefined) => {
  if (!contentDisposition) return null;

  const encoded = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i);
  if (encoded) {
    try {
      return decodeURIComponent(encoded[1]);
    } catch {
      // 不正なエスケープが含まれる場合はフォールバックへ委ねる
    }
  }

  // "filename*=" (RFC5987) に誤マッチしないよう、直後に "*" が
  // 続かない filename= だけを素のfilenameとして扱う
  const plain = contentDisposition.match(/filename(?!\*)="?([^";]+)"?/i);
  return plain ? plain[1] : null;
};

// Blob をファイルとして保存する(ブラウザのダウンロードを開始する)。
export const saveBlob = (blob: Blob, fileName: string) => {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = fileName;
  document.body.appendChild(anchor);
  anchor.click();
  document.body.removeChild(anchor);
  // click() 直後に revoke すると、ダウンロード開始前にURLが
  // 失効し大きなファイルで中断されうるため、遅延させて破棄する
  setTimeout(() => URL.revokeObjectURL(url), 0);
};
