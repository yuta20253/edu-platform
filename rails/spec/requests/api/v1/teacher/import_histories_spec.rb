# frozen_string_literal: true

require 'rails_helper'

RSpec.describe 'Api::V1::Teacher::ImportHistories', type: :request do
  let(:headers) do
    {
      'Content-Type' => 'application/json',
      'Accept' => 'application/json'
    }
  end
  let!(:high_school) { create(:high_school) }
  let!(:teacher) { create(:user, :teacher, high_school: high_school) }
  let(:cookie) { login_and_get_cookie(teacher) }

  def login_and_get_cookie(user)
    post '/api/v1/user/login',
         params: { email: user.email, password: 'password' }.to_json,
         headers: headers
    response.headers['Set-Cookie']&.split(';')&.first
  end

  def capture_queries(&)
    queries = []
    callback = lambda { |_n, _s, _f, _id, payload|
      queries << payload[:sql] if payload[:name] != 'SCHEMA'
    }
    ActiveSupport::Notifications.subscribed(callback, 'sql.active_record', &)
    queries
  end

  def import_students!(history, count)
    Array.new(count) do |i|
      year = (i % 3) + 1
      grade = Grade.find_by(high_school: high_school,
                            year: year) || create(:grade, high_school: high_school,
                                                          year: year)
      school_class = create(:school_class, grade: grade, name: "#{i}組")
      student = create(:user, :student, high_school: high_school, grade: grade, school_class: school_class,
                                        name: "生徒#{i}")
      ImportedStudent.create!(import_history: history, user: student, action: :created)
    end
  end

  describe 'GET /api/v1/teacher/import_histories' do
    subject { get '/api/v1/teacher/import_histories', headers: headers.merge('Cookie' => cookie) }

    context '自分の生徒インポート履歴が存在する場合' do
      let!(:mine) { create(:import_history, user: teacher, unit: nil, import_type: :student, status: :completed) }

      it 'ステータス200で、その履歴が含まれる' do
        subject
        expect(response).to have_http_status(:ok)
        ids = response.parsed_body['import_histories'].pluck('id')
        expect(ids).to contain_exactly(mine.id)
      end
    end

    context '生徒・エラーが紐づく履歴が存在する場合' do
      let!(:mine) { create(:import_history, user: teacher, unit: nil, import_type: :student, status: :completed) }

      before do
        import_students!(mine, 3)
        create(:import_error, import_history: mine, row_number: 2, message: 'エラー')
      end

      it '一覧では imported_students / import_errors を読み込まない' do
        request_headers = headers.merge('Cookie' => cookie)
        queries = capture_queries { get '/api/v1/teacher/import_histories', headers: request_headers }

        expect(queries.grep(/FROM `imported_students`/i)).to be_empty
        expect(queries.grep(/FROM `import_errors`/i)).to be_empty
      end
    end

    context '他の教員が実行した履歴が存在する場合' do
      let!(:other_teacher) { create(:user, :teacher, high_school: create(:high_school)) }
      let!(:others) { create(:import_history, user: other_teacher, unit: nil, import_type: :student) }

      it '結果に含まれない' do
        subject
        ids = response.parsed_body['import_histories'].pluck('id')
        expect(ids).not_to include(others.id)
      end
    end

    context '自分が実行した問題インポート(生徒インポートではない)履歴が存在する場合' do
      let!(:question_import) { create(:import_history, user: teacher, import_type: :question) }

      it '結果に含まれない' do
        subject
        ids = response.parsed_body['import_histories'].pluck('id')
        expect(ids).not_to include(question_import.id)
      end
    end

    context '未ログインの場合' do
      let(:cookie) { nil }

      it '401が返される' do
        subject
        expect(response).to have_http_status(:unauthorized)
      end
    end

    context '生徒でログインした場合' do
      let!(:student_user) { create(:user, :student, high_school: high_school) }
      let(:cookie) { login_and_get_cookie(student_user) }

      it '403が返される' do
        subject
        expect(response).to have_http_status(:forbidden)
      end
    end
  end

  describe 'GET /api/v1/teacher/import_histories/:id' do
    subject { get "/api/v1/teacher/import_histories/#{history.id}", headers: headers.merge('Cookie' => cookie) }

    let!(:grade) { create(:grade, high_school: high_school, year: 1) }
    let!(:school_class) { create(:school_class, grade: grade, name: 'A組') }
    let!(:history) { create(:import_history, user: teacher, unit: nil, import_type: :student, status: :completed) }

    context '成功行・失敗行が存在する場合' do
      let!(:student) do
        create(:user, :student, high_school: high_school, grade: grade, school_class: school_class,
                                name: '山田太郎', student_number: 'TST-ABC123')
      end

      before do
        ImportedStudent.create!(import_history: history, user: student, action: :created)
        create(:import_error, import_history: history, row_number: 3, message: '氏名は必須です')
      end

      it 'ステータス200で、生徒情報とエラー情報が含まれる' do
        subject
        expect(response).to have_http_status(:ok)
        body = response.parsed_body

        expect(body['students']).to contain_exactly(
          hash_including(
            'name' => '山田太郎',
            'student_number' => 'TST-ABC123',
            'grade' => '高１生',
            'school_class' => 'A組',
            'action' => 'created'
          )
        )
        expect(body['errors']).to contain_exactly(
          hash_including('row_number' => 3, 'message' => '氏名は必須です')
        )
      end
    end

    context '学級未所属の生徒が含まれる場合' do
      let!(:student) { create(:user, :student, high_school: high_school, grade: grade, school_class: nil) }

      before { ImportedStudent.create!(import_history: history, user: student, action: :created) }

      it '200が返り、school_class は null になる' do
        subject
        expect(response).to have_http_status(:ok)
        expect(response.parsed_body['students']).to contain_exactly(hash_including('school_class' => nil))
      end
    end

    context '生徒数が多い場合' do
      let!(:imported_students) { import_students!(history, 5) }

      it '複数件でも全件を返す(N+1 は Bullet が検知する)' do
        # Bullet は 2 件以上を読み込んだときだけ N+1 を検知する。件数を 1 にしないこと
        subject

        names = response.parsed_body['students'].pluck('name')
        expect(names).to match_array(imported_students.map { |is| is.user.name })
      end
    end

    context '他の教員が実行した履歴の場合' do
      let!(:other_teacher) { create(:user, :teacher, high_school: create(:high_school)) }
      let(:history) { create(:import_history, user: other_teacher, unit: nil, import_type: :student) }

      it '404が返される' do
        subject
        expect(response).to have_http_status(:not_found)
      end
    end
  end

  # 処理中のまま STALE_AFTER を超えた履歴は、表示上 failed として返す(DBの status は processing のまま)
  describe '処理中のまま固まった履歴の status' do
    let!(:stale) do
      create(:import_history, user: teacher, unit: nil, import_type: :student, status: :processing,
                              created_at: ImportHistory::STALE_AFTER.ago - 1.minute)
    end
    let!(:running) do
      create(:import_history, user: teacher, unit: nil, import_type: :student, status: :processing,
                              created_at: ImportHistory::STALE_AFTER.ago + 1.minute)
    end

    it '一覧では、固まった履歴は failed、実行中の履歴は processing' do
      get '/api/v1/teacher/import_histories', headers: headers.merge('Cookie' => cookie)

      statuses = response.parsed_body['import_histories'].to_h { |h| [h['id'], h['status']] }
      expect(statuses).to eq(stale.id => 'failed', running.id => 'processing')
    end

    it '詳細では、固まった履歴は failed' do
      get "/api/v1/teacher/import_histories/#{stale.id}", headers: headers.merge('Cookie' => cookie)

      expect(response.parsed_body['status']).to eq('failed')
    end

    it '詳細では、実行中の履歴は processing' do
      get "/api/v1/teacher/import_histories/#{running.id}", headers: headers.merge('Cookie' => cookie)

      expect(response.parsed_body['status']).to eq('processing')
    end
  end

  describe 'GET /api/v1/teacher/import_histories/:id/export' do
    subject { get "/api/v1/teacher/import_histories/#{history.id}/export", headers: headers.merge('Cookie' => cookie) }

    let!(:grade) { create(:grade, high_school: high_school, year: 1) }
    let!(:school_class) { create(:school_class, grade: grade, name: 'A組') }
    let!(:history) { create(:import_history, user: teacher, unit: nil, import_type: :student, status: :completed) }
    let!(:student) do
      create(:user, :student, high_school: high_school, grade: grade, school_class: school_class,
                              name: '山田太郎', student_number: 'TST-ABC123')
    end

    before { ImportedStudent.create!(import_history: history, user: student, action: :created) }

    it 'CSVファイルとしてダウンロードできる' do
      subject
      expect(response).to have_http_status(:ok)
      expect(response.headers['Content-Type']).to include('text/csv')
      expect(response.headers['Content-Disposition']).to include('attachment')
      expect(response.body).to include('山田太郎', 'TST-ABC123')
    end

    context '学級未所属の生徒が含まれる場合' do
      let!(:no_class_student) do
        create(:user, :student, high_school: high_school, grade: grade, school_class: nil, name: '鈴木花子')
      end

      before { ImportedStudent.create!(import_history: history, user: no_class_student, action: :created) }

      it '500にならずCSVが返り、その生徒の行も含まれる' do
        subject
        expect(response).to have_http_status(:ok)
        expect(response.body).to include('鈴木花子')
      end
    end

    context '生徒数が多い場合' do
      let!(:imported_students) { import_students!(history, 5) }

      it '複数件でも全件を返す(N+1 は Bullet が検知する)' do
        # Bullet は 2 件以上を読み込んだときだけ N+1 を検知する。件数を 1 にしないこと
        subject

        expect(response.body).to include(*imported_students.map { |is| is.user.name })
      end
    end

    context '他の教員が実行した履歴の場合' do
      let!(:other_teacher) { create(:user, :teacher, high_school: create(:high_school)) }
      let(:history) { create(:import_history, user: other_teacher, unit: nil, import_type: :student) }

      it '404が返される' do
        subject
        expect(response).to have_http_status(:not_found)
      end
    end
  end
end
