package gormrepo_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// historyData は、解答履歴を作るための利用者・タスク・単元です。
type historyData struct {
	t        *testing.T
	tx       *gorm.DB
	courseID uint
}

func newHistoryData(t *testing.T) historyData {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.QuestionHistories)
	tx := testdb.Begin(t, db)
	subject := testdb.Insert(t, tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})

	return historyData{t: t, tx: tx, courseID: course}
}

func (d historyData) user() uint {
	d.t.Helper()

	suffix := testdb.Unique(d.t)

	return testdb.Insert(d.t, d.tx, testdb.Users, map[string]any{
		"email": "history" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
}

func (d historyData) task(userID uint) uint {
	d.t.Helper()

	return testdb.Insert(d.t, d.tx, testdb.Tasks,
		map[string]any{"user_id": userID, "title": "タスク", "content": "内容"})
}

func (d historyData) unit() uint {
	d.t.Helper()

	return testdb.Insert(d.t, d.tx, testdb.Units,
		map[string]any{"course_id": d.courseID, "unit_name": "単元"})
}

// question は、unitID の新しい問題と選択肢を作ります。
func (d historyData) question(unitID uint) (questionID, choiceID uint) {
	d.t.Helper()

	questionID = testdb.Insert(d.t, d.tx, testdb.Questions, map[string]any{
		"unit_id": unitID, "question_text": "問題", "correct_answer": "1",
	})
	choiceID = testdb.Insert(d.t, d.tx, testdb.QuestionChoices,
		map[string]any{"question_id": questionID, "choice_number": 1})

	return questionID, choiceID
}

// answer は、unitID の新しい問題への解答履歴を作り、問題の識別子を返します。
func (d historyData) answer(userID, taskID, unitID uint, extra map[string]any) uint {
	d.t.Helper()

	question, choice := d.question(unitID)
	values := map[string]any{
		"user_id": userID, "task_id": taskID, "course_id": d.courseID, "unit_id": unitID,
		"question_id": question, "question_choice_id": choice, "answered_at": time.Now().UTC(),
	}
	for k, v := range extra {
		values[k] = v
	}
	testdb.Insert(d.t, d.tx, testdb.QuestionHistories, values)

	return question
}

// closedDB は、接続を閉じた DB を返します。問い合わせは必ず失敗します。
func closedDB(t *testing.T) *gorm.DB {
	t.Helper()

	closed := testdb.Open(t)
	sqlDB, err := closed.DB()
	if err == nil {
		err = sqlDB.Close()
	}
	if err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}

	return closed
}

func TestQuestionHistoryRepository_FindStartedUnitIDs(t *testing.T) {
	d := newHistoryData(t)
	userID, otherID := d.user(), d.user()
	taskID, otherTaskID, emptyTaskID := d.task(userID), d.task(userID), d.task(userID)
	unit1, unit2, otherUnit := d.unit(), d.unit(), d.unit()
	d.answer(userID, taskID, unit1, nil)
	d.answer(userID, taskID, unit1, nil)
	d.answer(userID, taskID, unit2, map[string]any{"deleted_at": time.Now().UTC()})
	d.answer(userID, otherTaskID, otherUnit, nil)
	d.answer(otherID, taskID, otherUnit, nil)
	repo := gormrepo.NewQuestionHistoryRepository(d.tx)

	t.Run("本人のタスクの単元を重複なく返し論理削除を除外しない", func(t *testing.T) {
		got, err := repo.FindStartedUnitIDs(t.Context(), userID, taskID)
		if err != nil {
			t.Fatalf("FindStartedUnitIDs() error = %v", err)
		}
		if want := []uint{unit1, unit2}; !slices.Equal(got.Slice(), want) {
			t.Errorf("FindStartedUnitIDs() = %v, want %v", got.Slice(), want)
		}
	})

	t.Run("解答が無ければ空の集合", func(t *testing.T) {
		got, err := repo.FindStartedUnitIDs(t.Context(), userID, emptyTaskID)
		if err != nil || len(got) != 0 {
			t.Errorf("FindStartedUnitIDs() = %v, %v, want 空", got, err)
		}
	})

	t.Run("取得の失敗を返す", func(t *testing.T) {
		closed := testdb.Open(t)
		sqlDB, err := closed.DB()
		if err == nil {
			err = sqlDB.Close()
		}
		if err != nil {
			t.Fatalf("接続を閉じられませんでした: %v", err)
		}

		failing := gormrepo.NewQuestionHistoryRepository(closed)
		if _, err = failing.FindStartedUnitIDs(t.Context(), userID, taskID); err == nil {
			t.Error("FindStartedUnitIDs() error = nil, want error")
		}
	})
}

// historyKey は、1件の解答履歴を特定する値です。
type historyKey struct {
	userID, taskID, unitID, questionID, choiceID uint
}

func (d historyData) key() historyKey {
	d.t.Helper()

	userID := d.user()
	k := historyKey{userID: userID, taskID: d.task(userID), unitID: d.unit()}
	k.questionID, k.choiceID = d.question(k.unitID)

	return k
}

func newEntity(
	t *testing.T, d historyData, k historyKey, correct bool, at time.Time,
) *entity.QuestionHistory {
	t.Helper()

	spent, err := valueobject.NewTimeSpentSec(new(12))
	if err != nil {
		t.Fatalf("NewTimeSpentSec() error = %v", err)
	}
	answeredAt, err := valueobject.NewAnsweredAt(at)
	if err != nil {
		t.Fatalf("NewAnsweredAt() error = %v", err)
	}
	selected := 2
	if correct {
		selected = 1
	}
	h, err := entity.NewQuestionHistory(
		k.userID, k.taskID, d.courseID, k.unitID, k.questionID, k.choiceID, new("解答"),
		spent, valueobject.NewJudgement(selected, 1), true, answeredAt)
	if err != nil {
		t.Fatalf("NewQuestionHistory() error = %v", err)
	}

	return h
}

var testAnsweredAt = time.Date(2026, 12, 1, 3, 4, 5, 0, time.UTC)

func findByKey(
	t *testing.T, repo repository.QuestionHistoryRepository, k historyKey,
) *entity.QuestionHistory {
	t.Helper()

	h, err := repo.FindByAnswerKey(t.Context(), k.userID, k.taskID, k.unitID, k.questionID)
	if err != nil {
		t.Fatalf("FindByAnswerKey() error = %v", err)
	}

	return h
}

func TestQuestionHistoryRepository_Create(t *testing.T) {
	d := newHistoryData(t)
	k := d.key()
	repo := gormrepo.NewQuestionHistoryRepository(d.tx)

	t.Run("判定の結果と解答日時を保存する", func(t *testing.T) {
		if err := repo.Create(t.Context(), newEntity(t, d, k, true, testAnsweredAt)); err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		got := findByKey(t, repo, k)
		if got.ID() == 0 || !got.IsCorrect() || !got.AnsweredAt().Value().Equal(testAnsweredAt) {
			t.Errorf("保存した内容 = %+v", got)
		}
		if got.CourseID() != d.courseID || got.QuestionChoiceID() != k.choiceID ||
			*got.AnswerText() != "解答" || *got.TimeSpentSec().Value() != 12 ||
			!got.ExplanationViewed() {
			t.Errorf("保存した内容 = %+v", got)
		}
	})

	t.Run("同じ生徒・タスク・単元・問題の2件目はエラー", func(t *testing.T) {
		if err := repo.Create(t.Context(), newEntity(t, d, k, false, testAnsweredAt)); err == nil {
			t.Error("Create() error = nil, want error")
		}
	})
}

func TestQuestionHistoryRepository_Update(t *testing.T) {
	d := newHistoryData(t)
	k := d.key()
	repo := gormrepo.NewQuestionHistoryRepository(d.tx)
	if err := repo.Create(t.Context(), newEntity(t, d, k, true, testAnsweredAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	_, otherChoice := d.question(k.unitID)
	h := findByKey(t, repo, k)
	at, err := valueobject.NewAnsweredAt(testAnsweredAt.Add(time.Hour))
	if err != nil {
		t.Fatalf("NewAnsweredAt() error = %v", err)
	}
	err = h.Reanswer(otherChoice, nil, valueobject.TimeSpentSec{},
		valueobject.NewJudgement(2, 1), false, at)
	if err != nil {
		t.Fatalf("Reanswer() error = %v", err)
	}

	if err := repo.Update(t.Context(), h); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	got := findByKey(t, repo, k)
	if got.QuestionChoiceID() != otherChoice || got.AnswerText() != nil ||
		!got.TimeSpentSec().IsZero() || got.IsCorrect() || got.ExplanationViewed() ||
		!got.AnsweredAt().Value().Equal(at.Value()) {
		t.Errorf("更新後の内容 = %+v", got)
	}
	if got.ID() != h.ID() || got.UserID() != k.userID || got.CourseID() != d.courseID {
		t.Errorf("更新対象でない列が変わっています: %+v", got)
	}

	failing := gormrepo.NewQuestionHistoryRepository(closedDB(t))
	if err := failing.Update(t.Context(), h); err == nil {
		t.Error("Update() error = nil, want error")
	}
}

func TestQuestionHistoryRepository_FindByAnswerKey(t *testing.T) {
	d := newHistoryData(t)
	k := d.key()
	repo := gormrepo.NewQuestionHistoryRepository(d.tx)
	if err := repo.Create(t.Context(), newEntity(t, d, k, true, testAnsweredAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	t.Run("4条件に一致する履歴を返す", func(t *testing.T) {
		got := findByKey(t, repo, k)
		if got.UserID() != k.userID || got.TaskID() != k.taskID ||
			got.UnitID() != k.unitID || got.QuestionID() != k.questionID {
			t.Errorf("FindByAnswerKey() = %+v", got)
		}
	})

	other := d.user()
	for name, ids := range map[string][4]uint{
		"操作者が違う": {other, k.taskID, k.unitID, k.questionID},
		"タスクが違う": {k.userID, k.taskID + 1, k.unitID, k.questionID},
		"単元が違う":  {k.userID, k.taskID, k.unitID + 1, k.questionID},
		"問題が違う":  {k.userID, k.taskID, k.unitID, k.questionID + 1},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := repo.FindByAnswerKey(t.Context(), ids[0], ids[1], ids[2], ids[3])
			if !errors.Is(err, domain.ErrQuestionHistoryNotFound) {
				t.Errorf("error = %v, want ErrQuestionHistoryNotFound", err)
			}
		})
	}

	t.Run("論理削除した履歴も返す", func(t *testing.T) {
		err := d.tx.Exec("UPDATE question_histories SET deleted_at = ? WHERE user_id = ?",
			time.Now().UTC(), k.userID).Error
		if err != nil {
			t.Fatalf("論理削除に失敗しました: %v", err)
		}
		findByKey(t, repo, k)
	})

	t.Run("取得の失敗は見つからないと区別する", func(t *testing.T) {
		failing := gormrepo.NewQuestionHistoryRepository(closedDB(t))
		_, err := failing.FindByAnswerKey(t.Context(), k.userID, k.taskID, k.unitID, k.questionID)
		if err == nil || errors.Is(err, domain.ErrQuestionHistoryNotFound) {
			t.Errorf("error = %v, want 取得の失敗", err)
		}
	})
}

// answeredData は、本人の2単元の解答履歴と、数えてはいけない他の解答履歴です。
type answeredData struct {
	historyData
	userID, taskID, unit uint
	active, deleted      uint // 問題の識別子
}

func newAnsweredData(t *testing.T) answeredData {
	t.Helper()

	d := newHistoryData(t)
	userID, otherID := d.user(), d.user()
	a := answeredData{historyData: d, userID: userID, taskID: d.task(userID), unit: d.unit()}
	a.active = d.answer(userID, a.taskID, a.unit, nil)
	a.deleted = d.answer(userID, a.taskID, a.unit,
		map[string]any{"deleted_at": time.Now().UTC()})
	d.answer(userID, a.taskID, d.unit(), nil)
	d.answer(userID, d.task(userID), a.unit, nil)
	d.answer(otherID, a.taskID, a.unit, nil)

	return a
}

func TestQuestionHistoryRepository_FindAnsweredQuestionIDs(t *testing.T) {
	a := newAnsweredData(t)
	repo := gormrepo.NewQuestionHistoryRepository(a.tx)

	t.Run("指定の単元の問題を論理削除した履歴も含めて返す", func(t *testing.T) {
		got, err := repo.FindAnsweredQuestionIDs(t.Context(), a.userID, a.taskID, a.unit)
		if err != nil {
			t.Fatalf("FindAnsweredQuestionIDs() error = %v", err)
		}
		if want := []uint{a.active, a.deleted}; !slices.Equal(got.Slice(), want) {
			t.Errorf("FindAnsweredQuestionIDs() = %v, want %v", got.Slice(), want)
		}
	})

	t.Run("取得の失敗を返す", func(t *testing.T) {
		failing := gormrepo.NewQuestionHistoryRepository(closedDB(t))
		_, err := failing.FindAnsweredQuestionIDs(t.Context(), a.userID, a.taskID, a.unit)
		if err == nil {
			t.Error("FindAnsweredQuestionIDs() error = nil, want error")
		}
	})
}

func TestQuestionHistoryRepository_FindByQuestionIDs(t *testing.T) {
	a := newAnsweredData(t)
	repo := gormrepo.NewQuestionHistoryRepository(a.tx)
	find := func(ids ...uint) []uint {
		t.Helper()

		got, err := repo.FindByQuestionIDs(
			t.Context(), a.userID, a.taskID, a.unit, valueobject.NewQuestionIDSet(ids))
		if err != nil {
			t.Fatalf("FindByQuestionIDs() error = %v", err)
		}
		questions := make([]uint, 0, len(got))
		for _, h := range got {
			questions = append(questions, h.QuestionID())
		}
		slices.Sort(questions)

		return questions
	}

	for name, tt := range map[string]struct{ ids, want []uint }{
		"指定の問題だけ":     {ids: []uint{a.active}, want: []uint{a.active}},
		"論理削除した履歴も返す": {ids: []uint{a.deleted}, want: []uint{a.deleted}},
		"空の集合":        {ids: nil, want: []uint{}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := find(tt.ids...); !slices.Equal(got, tt.want) {
				t.Errorf("FindByQuestionIDs() = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("取得の失敗を返す", func(t *testing.T) {
		failing := gormrepo.NewQuestionHistoryRepository(closedDB(t))
		_, err := failing.FindByQuestionIDs(t.Context(), a.userID, a.taskID, a.unit,
			valueobject.NewQuestionIDSet([]uint{a.active}))
		if err == nil {
			t.Error("FindByQuestionIDs() error = nil, want error")
		}
	})
}

func TestQuestionHistoryRepository_CountAnsweredByTask(t *testing.T) {
	d := newHistoryData(t)
	userID, otherID := d.user(), d.user()
	taskID, unitID := d.task(userID), d.unit()
	d.answer(userID, taskID, unitID, nil)
	d.answer(userID, taskID, d.unit(), nil)
	d.answer(userID, taskID, unitID, map[string]any{"deleted_at": time.Now().UTC()})
	deletedQuestion := d.answer(userID, taskID, unitID, nil)
	d.answer(userID, d.task(userID), unitID, nil)
	d.answer(otherID, taskID, unitID, nil)
	err := d.tx.Exec("UPDATE questions SET deleted_at = ? WHERE id = ?",
		time.Now().UTC(), deletedQuestion).Error
	if err != nil {
		t.Fatalf("問題の論理削除に失敗しました: %v", err)
	}
	repo := gormrepo.NewQuestionHistoryRepository(d.tx)

	t.Run("論理削除した履歴と問題を除いて数える", func(t *testing.T) {
		got, err := repo.CountAnsweredByTask(t.Context(), userID, taskID)
		if err != nil || got != 2 {
			t.Errorf("CountAnsweredByTask() = %d, %v, want 2", got, err)
		}
	})

	t.Run("取得の失敗を返す", func(t *testing.T) {
		failing := gormrepo.NewQuestionHistoryRepository(closedDB(t))
		if _, err := failing.CountAnsweredByTask(t.Context(), userID, taskID); err == nil {
			t.Error("CountAnsweredByTask() error = nil, want error")
		}
	})
}
