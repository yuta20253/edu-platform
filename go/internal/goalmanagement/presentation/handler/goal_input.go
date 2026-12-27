package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/request"
)

// bindJSON は、本文を req に読み込みます。空の本文と、オブジェクトでない本文は、
// キーが無いのと同じ扱いにするため、req を変えずに nil を返します。
func bindJSON(c *gin.Context, req any) error {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}

	if err = json.Unmarshal(raw, req); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field == "" {
			return nil
		}

		return errMalformedBody
	}

	return nil
}

// apply は、入力を goal に反映して検証します。失敗はすべてまとめた422のエラーです。
// 期限日を解釈できない場合は、そのメッセージを先頭にし、期限日の未入力は加えません。
func apply(goal *application.Goal, title, description, dueDate request.LooseString) error {
	goal.Title = valueOf(title)
	goal.Description = description.Ptr()

	parsed, dateErr := application.NewDueDate(valueOf(dueDate))
	goal.DueDate = parsed

	var messages []string
	if dateErr != nil {
		messages = append(messages, dateErr.Error())
	}
	for _, err := range unjoin(goal.Validate()) {
		if dateErr != nil && errors.Is(err, application.ErrDueDateRequired) {
			continue
		}
		messages = append(messages, err.Error())
	}

	if len(messages) > 0 {
		return unprocessable(messages...)
	}

	return nil
}

func valueOf(s request.LooseString) string {
	if p := s.Ptr(); p != nil {
		return *p
	}

	return ""
}

// unjoin は、errors.Join でまとめたエラーを、個々のエラーに分けます。
func unjoin(err error) []error {
	if err == nil {
		return nil
	}

	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		return joined.Unwrap()
	}

	return []error{err}
}

// sameInput は、更新で入力する項目が a と b ですべて同じかを返します。
// description は、nil と空文字列を別の値とします。
func sameInput(a, b application.Goal) bool {
	sameDescription := a.Description == nil && b.Description == nil ||
		a.Description != nil && b.Description != nil && *a.Description == *b.Description

	return a.Title == b.Title && sameDescription && a.DueDate.String() == b.DueDate.String()
}
