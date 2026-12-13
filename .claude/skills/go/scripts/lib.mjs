// /go の検査スクリプトが共有する、Markdown を行単位で読むための小さな部品。
// 仕様書の内容には依存せず、書式（見出し・コードブロック・「」の引用）だけを扱う。

const FENCE = /^\s*(```+|~~~+)\s*([^\s`]*)/;

// 各行がコードブロックの中か、ブロックの言語は何か、囲みの行そのものかを返す。
// 閉じるのは、開いたときと同じ記号で、同じ長さ以上の囲みだけ（``` の中の ~~~ などは本文として扱う）。
export function scanLines(lines) {
  let open = null;
  let lang = "";
  return lines.map((line) => {
    const f = line.match(FENCE);
    if (f && !open) {
      open = f[1];
      lang = f[2] ?? "";
      return { inFence: false, lang: "", fenceLine: true };
    }
    if (f && open && f[1][0] === open[0] && f[1].length >= open.length && !f[2]) {
      open = null;
      lang = "";
      return { inFence: false, lang: "", fenceLine: true };
    }
    return { inFence: !!open, lang: open ? lang : "", fenceLine: false };
  });
}

// 見出しの行の番号と階層。コードブロックの中は数えない。
export function headings(lines, meta) {
  const out = [];
  lines.forEach((line, i) => {
    if (meta[i].inFence || meta[i].fenceLine) return;
    const h = line.match(/^(#{1,6})\s+(.*?)\s*$/);
    if (h) out.push({ index: i, level: h[1].length, text: h[2] });
  });
  return out;
}

// pattern に合う見出しから、同じか上の階層の次の見出しの手前までを [開始, 終了) で返す。
export function sectionRange(lines, meta, pattern) {
  const hs = headings(lines, meta);
  const start = hs.find((h) => pattern.test(lines[h.index]));
  if (!start) return null;
  const next = hs.find((h) => h.index > start.index && h.level <= start.level);
  return [start.index, next ? next.index : lines.length];
}

// s[open] の「から、対応する」までを読む。入れ子の「」は引用の一部として残す。
export function readQuote(s, open) {
  if (s[open] !== "「") return null;
  let depth = 0;
  for (let i = open; i < s.length; i++) {
    if (s[i] === "「") depth++;
    else if (s[i] === "」") {
      depth--;
      if (depth === 0) return { text: s.slice(open + 1, i), end: i + 1 };
    }
  }
  return null;
}

export function normalize(s) {
  return s.replace(/\s+/g, " ").trim();
}

// --name value、--flag、位置引数を読む。同じ名前を繰り返すと配列になる。
export function parseArgs(argv) {
  const out = { _: [] };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (!a.startsWith("--")) {
      out._.push(a);
      continue;
    }
    const name = a.slice(2);
    const next = argv[i + 1];
    const value = next === undefined || next.startsWith("--") ? true : (i++, next);
    if (out[name] === undefined) out[name] = value;
    else out[name] = [].concat(out[name], value);
  }
  return out;
}

// Markdown の表の1行をセルに分ける。\| はセルの区切りとしない。
export function tableCells(line) {
  const t = line.trim();
  if (!t.startsWith("|")) return null;
  const cells = [];
  let cur = "";
  for (let i = 1; i < t.length; i++) {
    if (t[i] === "\\" && t[i + 1] === "|") {
      cur += "|";
      i++;
    } else if (t[i] === "|") {
      cells.push(cur.trim());
      cur = "";
    } else cur += t[i];
  }
  if (cur.trim()) cells.push(cur.trim());
  return cells;
}

export function isSeparatorRow(cells) {
  return cells.every((c) => /^:?-+:?$/.test(c));
}

// 見出しの範囲にある最初の表を、見出し行の名前をキーにした行の配列で返す。
export function readTable(lines, range) {
  const [a, b] = range;
  let header = null;
  const rows = [];
  for (let i = a; i < b; i++) {
    const cells = tableCells(lines[i]);
    if (!cells) {
      if (header && rows.length) break;
      continue;
    }
    if (!header) {
      header = cells;
      continue;
    }
    if (isSeparatorRow(cells)) continue;
    const row = { _line: i + 1 };
    header.forEach((h, k) => (row[h] = cells[k] ?? ""));
    rows.push(row);
  }
  return { header, rows };
}

// `a`、`b` のようにバッククォートで囲んだ語を取り出す。
export function backticked(s) {
  return [...s.matchAll(/`([^`]+)`/g)].map((m) => m[1]);
}
