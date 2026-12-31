package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// boundBody は、更新のリクエストボディの読み取り結果です。
// 本文の形の誤りは、読み取りの時点では返さず、requestErr・fieldErr に持たせます。
// Rails現行は、対象の不在（404）・権限不足（403）の判定の後に、本文の誤りを返すためです。
type boundBody struct {
	gradeScope          string
	manageOtherTeachers bool
	lockVersion         *int
	// requestErr は、teacher_permission キーの欠落・形の誤りと、lock_version の型違いです。
	requestErr error
	// fieldErr は、grade_scope・manage_other_teachers の欠落・型違いです。
	fieldErr error
}

// bindBody は、リクエストボディを読みます。
//
// 概要:
// JSONとして読めない本文だけは、Rails現行の ParseError と同じく、すぐ400のエラーにします。
// それ以外の形の誤りは、boundBody に持たせて、UseCaseの判定の位置で返します。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// 戻り値:
//   - boundBody: 読み取った値と、後で返すエラー
//   - error: 失敗の内容
//
// エラー:
//   - 400: 本文がJSONとして読めない
func bindBody(c *gin.Context) (boundBody, error) {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return boundBody{}, err
	}

	if len(bytes.TrimSpace(raw)) == 0 {
		return boundBody{requestErr: missingKeyError{}}, nil
	}

	var top struct {
		TeacherPermission json.RawMessage `json:"teacher_permission"`
	}

	if err = json.Unmarshal(raw, &top); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field == "" {
			// 最上位が JSON オブジェクトでない本文は、キーが無いのと同じ扱いにする
			return boundBody{requestErr: missingKeyError{}}, nil
		}

		return boundBody{}, malformedBodyError{}
	}

	return bindPermission(bytes.TrimSpace(top.TeacherPermission)), nil
}

// bindPermission は、teacher_permission キーの中身を読みます。
//
// 引数:
//   - raw: teacher_permission キーの値
//
// 戻り値:
//   - boundBody: 読み取った値と、後で返すエラー
func bindPermission(raw json.RawMessage) boundBody {
	if len(raw) == 0 || string(raw) == "null" {
		return boundBody{requestErr: missingKeyError{}}
	}

	// オブジェクトでない値は、キーが無いのと同じ扱いにする（Rails の params.expect と同じ）
	if raw[0] != '{' {
		return boundBody{requestErr: missingKeyError{}}
	}

	var fields struct {
		GradeScope          json.RawMessage `json:"grade_scope"`
		ManageOtherTeachers json.RawMessage `json:"manage_other_teachers"`
		LockVersion         json.RawMessage `json:"lock_version"`
	}
	// 値は RawMessage のまま受けるため、型違いでは失敗しない（構文は検査済み）
	_ = json.Unmarshal(raw, &fields)

	// 許可するキーが1つも無い（{}・関係ないキーだけ）場合も、Rails の params.expect と同じく、キーが無い扱いにする
	if len(fields.GradeScope) == 0 && len(fields.ManageOtherTeachers) == 0 &&
		len(fields.LockVersion) == 0 {
		return boundBody{requestErr: missingKeyError{}}
	}

	var body boundBody

	scope, scopeErr := decodeField[string](fields.GradeScope, "grade_scope")
	flag, flagErr := decodeField[bool](fields.ManageOtherTeachers, "manage_other_teachers")
	lock, lockErr := decodeField[int](fields.LockVersion, "lock_version")

	body.lockVersion = lock
	if lockErr != nil {
		body.requestErr = apperror.NewValidation([]apperror.FieldError{*lockErr})
	}

	var fieldErrs []apperror.FieldError

	if scope == nil || *scope == "" {
		fieldErrs = append(fieldErrs, requiredOrInvalid("grade_scope", scopeErr))
	} else {
		body.gradeScope = *scope
	}

	if flag == nil {
		fieldErrs = append(fieldErrs, requiredOrInvalid("manage_other_teachers", flagErr))
	} else {
		body.manageOtherTeachers = *flag
	}

	if len(fieldErrs) > 0 {
		body.fieldErr = apperror.NewValidation(fieldErrs)
	}

	return body
}

// decodeField は、項目を T として読みます。
//
// 引数:
//   - raw: 項目の値
//   - name: 項目のキー名
//
// 戻り値:
//   - *T: 読み取った値。未送信・null・型違いは nil
//   - *apperror.FieldError: 型違いの場合の、キー名つきの422の1件。それ以外は nil
func decodeField[T any](raw json.RawMessage, name string) (*T, *apperror.FieldError) {
	if len(raw) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return nil, nil
	}

	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		fe := formatError(name)

		return nil, &fe
	}

	return &v, nil
}

func formatError(name string) apperror.FieldError {
	return apperror.FieldError{Field: name, Message: name + "の形式が正しくありません"}
}

// requiredOrInvalid は、項目が読めなかったときの FieldError を返します。
//
// 概要:
// 型違いならその1件を、未送信なら「必須です」を返します。
//
// 引数:
//   - name: 項目のキー名
//   - state: 型違いの場合のエラー。未送信は nil
//
// 戻り値:
//   - apperror.FieldError: 返す FieldError
func requiredOrInvalid(name string, state *apperror.FieldError) apperror.FieldError {
	if state != nil {
		return *state
	}

	return apperror.FieldError{Field: name, Message: name + "は必須です"}
}
