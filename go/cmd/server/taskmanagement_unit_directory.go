package main

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// taskUnitDirectory は、taskmanagement の UnitDirectory を curriculum の公開操作で満たします。
// 両 Context が互いを import しないように、組み立て側に置きます。
type taskUnitDirectory struct {
	curriculumContext *curriculum.Context
}

// newTaskUnitDirectory は、taskmanagement に渡す UnitDirectory を返します。
func newTaskUnitDirectory(curriculumContext *curriculum.Context) taskmanagement.UnitDirectory {
	return taskUnitDirectory{curriculumContext: curriculumContext}
}

// ExistsAll は、unitIDs の単元がすべて存在するかを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - bool: すべて存在すれば真
//   - error: 失敗の内容
func (d taskUnitDirectory) ExistsAll(
	ctx context.Context, unitIDs taskmanagement.UnitIDSet,
) (bool, error) {
	return d.curriculumContext.ExistsAllUnits(ctx, unitIDs.Slice())
}

// FindUnitsByIDs は、unitIDs の単元の情報を返します。
//
// 概要:
// 教科の名前は空です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - []taskmanagement.UnitRef: 単元の情報の一覧
//   - error: 失敗の内容
func (d taskUnitDirectory) FindUnitsByIDs(
	ctx context.Context, unitIDs taskmanagement.UnitIDSet,
) ([]taskmanagement.UnitRef, error) {
	if len(unitIDs) == 0 {
		return []taskmanagement.UnitRef{}, nil
	}

	units, err := d.curriculumContext.FindUnitsByIDs(ctx, unitIDs.Slice())
	if err != nil {
		return nil, err
	}

	refs := make([]taskmanagement.UnitRef, 0, len(units))
	for _, u := range units {
		refs = append(refs, taskmanagement.UnitRef{
			ID: u.ID, CourseID: u.CourseID, UnitName: u.UnitName,
			CourseLevelNumber: u.CourseLevelNumber, CourseLevelName: u.CourseLevelName,
		})
	}

	return refs, nil
}

// FindUnitsWithSubjectsByIDs は、unitIDs の単元の情報を、教科の名前を含めて返します。
//
// 概要:
// 教科が無いコースの単元は、教科の名前を空にします。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - []taskmanagement.UnitRef: 単元の情報の一覧
//   - error: 失敗の内容
func (d taskUnitDirectory) FindUnitsWithSubjectsByIDs(
	ctx context.Context, unitIDs taskmanagement.UnitIDSet,
) ([]taskmanagement.UnitRef, error) {
	refs, err := d.FindUnitsByIDs(ctx, unitIDs)
	if err != nil || len(refs) == 0 {
		return refs, err
	}

	courseIDs := make([]uint, 0, len(refs))
	for _, r := range refs {
		courseIDs = append(courseIDs, r.CourseID)
	}
	subjects, err := d.curriculumContext.FindCourseSubjects(ctx, courseIDs)
	if err != nil {
		return nil, err
	}
	names := make(map[uint]string, len(subjects))
	for _, s := range subjects {
		names[s.CourseID] = s.SubjectName
	}
	for i := range refs {
		refs[i].CourseSubjectName = names[refs[i].CourseID]
	}

	return refs, nil
}
