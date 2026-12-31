// Command commentdiff は、2つのディレクトリの Go ファイルを比べ、コメント以外の差分を検出します。
//
// コメントを除いたトークン列と、ディレクティブのコメント（nolint・go:・+build）を比べます。
// ディレクティブは、内容、トークン列の中の順序、行末か単独の行かを比べます。
//
// 使い方: go run ./tools/commentdiff <変更前のディレクトリ> <変更後のディレクトリ>
package main

import (
	"errors"
	"fmt"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// targetDirs は、比べるディレクトリです。
var targetDirs = []string{"cmd", "internal"}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "使い方: commentdiff <変更前のディレクトリ> <変更後のディレクトリ>")
		os.Exit(2)
	}

	count, err := compareDirs(os.Args[1], os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("OK: %d ファイルはコメント以外の差分がありません\n", count)
}

// compareDirs は、targetDirs 配下の Go ファイルを比べ、比べたファイル数を返します。
//
// 引数:
//   - oldRoot: 変更前のディレクトリ
//   - newRoot: 変更後のディレクトリ
//
// 戻り値:
//   - int: 比べたファイル数
//   - error: 失敗の内容
func compareDirs(oldRoot, newRoot string) (int, error) {
	oldFiles, err := goFiles(oldRoot)
	if err != nil {
		return 0, err
	}
	newFiles, err := goFiles(newRoot)
	if err != nil {
		return 0, err
	}
	if !slices.Equal(oldFiles, newFiles) {
		return 0, errors.New("ファイルの一覧が一致しません")
	}

	var errs []error
	for _, name := range oldFiles {
		oldSrc, err := os.ReadFile(filepath.Join(oldRoot, name))
		if err != nil {
			return 0, fmt.Errorf("%s を読めません: %w", name, err)
		}
		newSrc, err := os.ReadFile(filepath.Join(newRoot, name))
		if err != nil {
			return 0, fmt.Errorf("%s を読めません: %w", name, err)
		}
		if err := compare(oldSrc, newSrc); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
		}
	}

	return len(oldFiles), errors.Join(errs...)
}

// goFiles は、root の targetDirs 配下の Go ファイルを、root からの相対パスで返します。
//
// 引数:
//   - root: 走査の起点のディレクトリ
//
// 戻り値:
//   - []string: 相対パスの一覧
//   - error: 失敗の内容
func goFiles(root string) ([]string, error) {
	var files []string
	for _, dir := range targetDirs {
		walk := func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			files = append(files, rel)

			return nil
		}
		if err := filepath.WalkDir(filepath.Join(root, dir), walk); err != nil {
			return nil, fmt.Errorf("%s を走査できません: %w", dir, err)
		}
	}

	return files, nil
}

// compare は、2つのソースがコメントを除いて一致するかを調べます。
//
// 引数:
//   - oldSrc: 変更前のソース
//   - newSrc: 変更後のソース
//
// 戻り値:
//   - error: 失敗の内容
func compare(oldSrc, newSrc []byte) error {
	oldTokens, newTokens := tokens(oldSrc), tokens(newSrc)

	for i := range min(len(oldTokens), len(newTokens)) {
		if oldTokens[i] != newTokens[i] {
			return fmt.Errorf("%d番目のトークンが違います: %q と %q", i, oldTokens[i], newTokens[i])
		}
	}
	if len(oldTokens) != len(newTokens) {
		return errors.New("トークンの数が違います")
	}

	return nil
}

// tokens は、ソースのトークン列を返します。
//
// 概要:
// コメントはディレクティブだけを残します。行末のディレクティブには印を付けるため、
// トークン列の中の順序と、行末か単独の行かの違いを比較で検出できます。
//
// 引数:
//   - src: Go のソース
//
// 戻り値:
//   - []string: トークン列
func tokens(src []byte) []string {
	var s scanner.Scanner
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	s.Init(file, src, nil, scanner.ScanComments)

	var result []string
	lastLine := 0 // 直前の、コメント以外のトークンの行
	for {
		pos, tok, lit := s.Scan()
		if tok != token.COMMENT {
			lastLine = file.Line(pos)
		}
		switch tok {
		case token.EOF:
			return result
		case token.COMMENT:
			if isDirective(lit) {
				if file.Line(pos) == lastLine {
					lit = "行末 " + lit
				}
				result = append(result, lit)
			}
		case token.SEMICOLON:
			// 自動で補われた区切りと、書かれた区切りを同じに扱う
			result = append(result, ";")
		default:
			result = append(result, tok.String()+" "+lit)
		}
	}
}

// isDirective は、コメントがツールへの指示かを返します。
//
// 引数:
//   - comment: コメント
//
// 戻り値:
//   - bool: 指示なら真
func isDirective(comment string) bool {
	for _, prefix := range []string{"//nolint", "//go:", "// +build"} {
		if strings.HasPrefix(comment, prefix) {
			return true
		}
	}

	return false
}
