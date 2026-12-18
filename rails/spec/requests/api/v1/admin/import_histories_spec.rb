# frozen_string_literal: true

require 'rails_helper'

RSpec.describe 'Api::V1::Admin::ImportHistories', type: :request do
  let(:headers) do
    {
      'Content-Type' => 'application/json',
      'Accept' => 'application/json'
    }
  end

  def login_and_get_cookie(user)
    post '/api/v1/user/login',
         params: { email: user.email, password: 'password' }.to_json,
         headers: headers
    response.headers['Set-Cookie']&.split(';')&.first
  end

  describe 'GET /api/v1/admin/import_histories' do
    context '正常系' do
      context 'インポート履歴が存在しない場合' do
        subject { get '/api/v1/admin/import_histories', headers: headers.merge('Cookie' => cookie) }

        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        it 'ステータス200が返される' do
          subject
          expect(response).to have_http_status(:ok)
        end

        it 'import_histories は空配列、meta は0件の値を返す' do
          subject
          body = response.parsed_body
          expect(body['import_histories']).to eq([])
          expect(body['meta']).to include(
            'current_page' => 1,
            'total_pages' => 0,
            'total_count' => 0,
            'per_page' => 20
          )
        end
      end

      context '1件の履歴が存在する場合' do
        subject { get '/api/v1/admin/import_histories', headers: headers.merge('Cookie' => cookie) }

        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let!(:executor) { create(:user, :admin, high_school: nil, name: '実行太郎') }
        let!(:course) { create(:course, level_name: '基礎英語') }
        let!(:unit) { create(:unit, course: course, unit_name: '単元1') }
        let!(:history) do
          create(:import_history, user: executor, unit: unit, status: :completed,
                                  total_count: 10, success_count: 8, error_count: 2)
        end
        let(:cookie) { login_and_get_cookie(admin_user) }

        it '必要なフィールドが含まれる' do
          subject
          item = response.parsed_body['import_histories'].first
          expect(item.keys).to include(
            'id', 'course', 'unit', 'user', 'file_name', 'status', 'mode',
            'total_count', 'success_count', 'error_count', 'created_at'
          )
        end

        it 'course / unit / user がネストされたハッシュで返る' do
          subject
          item = response.parsed_body['import_histories'].first
          expect(item['course']).to eq('id' => course.id, 'level_name' => '基礎英語')
          expect(item['unit']).to eq('id' => unit.id, 'unit_name' => '単元1')
          expect(item['user']).to eq('id' => executor.id, 'name' => '実行太郎')
        end

        it '件数系フィールドと status が正しい' do
          subject
          item = response.parsed_body['import_histories'].first
          expect(item['id']).to eq(history.id)
          expect(item['status']).to eq('completed')
          expect(item['total_count']).to eq(10)
          expect(item['success_count']).to eq(8)
          expect(item['error_count']).to eq(2)
        end

        it 'meta.total_count が1になる' do
          subject
          expect(response.parsed_body['meta']['total_count']).to eq(1)
        end
      end

      context 'ページネーション' do
        subject do
          get '/api/v1/admin/import_histories', params: query_params, headers: headers.merge('Cookie' => cookie)
        end

        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        before { create_list(:import_history, 25) }

        context 'デフォルト per_page=20' do
          let(:query_params) { {} }

          it '20件返し、meta に current_page/per_page/total_count が入る' do
            subject
            body = response.parsed_body
            expect(body['import_histories'].size).to eq(20)
            expect(body['meta']).to include('current_page' => 1, 'per_page' => 20, 'total_count' => 25)
          end
        end

        context 'page=2 を指定' do
          let(:query_params) { { page: 2 } }

          it '残り5件を返す' do
            subject
            expect(response.parsed_body['import_histories'].size).to eq(5)
          end
        end

        context 'per_page=150 を指定（上限超過）' do
          let(:query_params) { { per_page: 150 } }

          it 'meta.per_page は100に丸められる' do
            subject
            expect(response.parsed_body['meta']['per_page']).to eq(100)
          end
        end
      end

      context 'status パラメータ指定時' do
        subject do
          get '/api/v1/admin/import_histories', params: { status: 'failed' }, headers: headers.merge('Cookie' => cookie)
        end

        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let!(:completed) { create(:import_history, status: :completed) }
        let!(:failed) { create(:import_history, status: :failed) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        it '指定した status のみ返す' do
          subject
          ids = response.parsed_body['import_histories'].pluck('id')
          expect(ids).to contain_exactly(failed.id)
        end
      end

      context 'course_id パラメータ指定時' do
        subject do
          get '/api/v1/admin/import_histories', params: { course_id: course_a.id },
                                                headers: headers.merge('Cookie' => cookie)
        end

        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let!(:course_a) { create(:course) }
        let!(:course_b) { create(:course) }
        let!(:unit_a) { create(:unit, course: course_a) }
        let!(:unit_b) { create(:unit, course: course_b) }
        let!(:history_a) { create(:import_history, unit: unit_a) }
        let!(:history_b) { create(:import_history, unit: unit_b) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        it '指定 course に属する履歴のみ返す' do
          subject
          ids = response.parsed_body['import_histories'].pluck('id')
          expect(ids).to contain_exactly(history_a.id)
        end
      end

      context 'unit_id パラメータ指定時' do
        subject do
          get '/api/v1/admin/import_histories', params: { unit_id: unit_a.id },
                                                headers: headers.merge('Cookie' => cookie)
        end

        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let!(:unit_a) { create(:unit) }
        let!(:unit_b) { create(:unit) }
        let!(:history_a) { create(:import_history, unit: unit_a) }
        let!(:history_b) { create(:import_history, unit: unit_b) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        it '指定 unit の履歴のみ返す' do
          subject
          ids = response.parsed_body['import_histories'].pluck('id')
          expect(ids).to contain_exactly(history_a.id)
        end
      end

      context 'user_id パラメータ指定時' do
        subject do
          get '/api/v1/admin/import_histories', params: { user_id: executor_a.id },
                                                headers: headers.merge('Cookie' => cookie)
        end

        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let!(:executor_a) { create(:user, :admin, high_school: nil) }
        let!(:executor_b) { create(:user, :admin, high_school: nil) }
        let!(:history_a) { create(:import_history, user: executor_a) }
        let!(:history_b) { create(:import_history, user: executor_b) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        it '指定 user (実行者) の履歴のみ返す' do
          subject
          ids = response.parsed_body['import_histories'].pluck('id')
          expect(ids).to contain_exactly(history_a.id)
        end
      end

      context 'sort/order パラメータ指定時' do
        subject do
          get '/api/v1/admin/import_histories', params: { sort: 'total_count', order: 'asc' },
                                                headers: headers.merge('Cookie' => cookie)
        end

        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let!(:small) { create(:import_history, total_count: 1) }
        let!(:large) { create(:import_history, total_count: 10) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        it '指定した sort/order で並び替えて返す' do
          subject
          ids = response.parsed_body['import_histories'].pluck('id')
          expect(ids).to eq([small.id, large.id])
        end
      end

      context 'sort/order パラメータ未指定時' do
        subject { get '/api/v1/admin/import_histories', headers: headers.merge('Cookie' => cookie) }

        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let!(:old) { create(:import_history, created_at: 3.days.ago) }
        let!(:recent) { create(:import_history, created_at: 1.day.ago) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        it '作成日時の降順（デフォルト）で返す' do
          subject
          ids = response.parsed_body['import_histories'].pluck('id')
          expect(ids).to eq([recent.id, old.id])
        end
      end

      context 'from/to パラメータ指定時' do
        subject do
          get '/api/v1/admin/import_histories', params: { from: 6.days.ago.to_date.to_s, to: 2.days.ago.to_date.to_s },
                                                headers: headers.merge('Cookie' => cookie)
        end

        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let!(:old) { create(:import_history, created_at: 10.days.ago) }
        let!(:mid) { create(:import_history, created_at: 5.days.ago) }
        let!(:recent) { create(:import_history, created_at: 1.day.ago) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        it '期間内の履歴のみ返す' do
          subject
          ids = response.parsed_body['import_histories'].pluck('id')
          expect(ids).to contain_exactly(mid.id)
        end
      end
    end

    context '異常系' do
      context '未認証アクセス' do
        it '401が返される' do
          get '/api/v1/admin/import_histories', headers: headers
          expect(response).to have_http_status(:unauthorized)
        end
      end

      context '管理者以外のアクセス（生徒）' do
        let!(:student_user) { create(:user) }

        it '403が返される' do
          cookie = login_and_get_cookie(student_user)
          get '/api/v1/admin/import_histories', headers: headers.merge('Cookie' => cookie)
          expect(response).to have_http_status(:forbidden)
        end
      end

      context '管理者以外のアクセス（教員）' do
        let!(:teacher_user) { create(:user, :teacher) }

        it '403が返される' do
          cookie = login_and_get_cookie(teacher_user)
          get '/api/v1/admin/import_histories', headers: headers.merge('Cookie' => cookie)
          expect(response).to have_http_status(:forbidden)
        end
      end
    end
  end

  describe 'GET /api/v1/admin/import_histories/:id' do
    context '正常系' do
      subject { get "/api/v1/admin/import_histories/#{history.id}", headers: headers.merge('Cookie' => cookie) }

      let!(:admin_user) { create(:user, :admin, high_school: nil) }
      let!(:executor) { create(:user, :admin, high_school: nil, name: '実行太郎') }
      let!(:course) { create(:course, level_name: '基礎英語') }
      let!(:unit) { create(:unit, course: course, unit_name: '単元1') }
      let!(:history) do
        create(:import_history, user: executor, unit: unit, status: :completed,
                                total_count: 3, success_count: 1, error_count: 2)
      end
      let(:cookie) { login_and_get_cookie(admin_user) }

      it 'ステータス200が返される' do
        subject
        expect(response).to have_http_status(:ok)
      end

      it '基本フィールドが含まれる' do
        subject
        body = response.parsed_body
        expect(body.keys).to include(
          'id', 'course', 'unit', 'user', 'file_name', 'status', 'mode',
          'total_count', 'success_count', 'error_count',
          'started_at', 'finished_at', 'created_at', 'errors', 'warnings'
        )
      end

      it 'course / unit / user がネストされたハッシュで返る' do
        subject
        body = response.parsed_body
        expect(body['course']).to eq('id' => course.id, 'level_name' => '基礎英語')
        expect(body['unit']).to eq('id' => unit.id, 'unit_name' => '単元1')
        expect(body['user']).to eq('id' => executor.id, 'name' => '実行太郎')
      end

      it 'warnings は常に空配列' do
        subject
        expect(response.parsed_body['warnings']).to eq([])
      end

      context 'エラー行が存在する場合' do
        let!(:earlier_error) { create(:import_error, import_history: history, row_number: 3, message: '問題文は必須です') }
        let!(:later_error) { create(:import_error, import_history: history, row_number: 5, message: '正解の形式が不正') }

        it 'errors に全件、row_number 昇順で含まれる' do
          subject
          errors = response.parsed_body['errors']
          expect(errors.size).to eq(2)
          expect(errors.pluck('row_number')).to eq([3, 5])
          expect(errors.first['message']).to eq('問題文は必須です')
        end
      end

      context 'エラー行が存在しない場合' do
        it 'errors は空配列' do
          subject
          expect(response.parsed_body['errors']).to eq([])
        end
      end
    end

    context '異常系' do
      context '未認証アクセス' do
        let!(:history) { create(:import_history) }

        it '401が返される' do
          get "/api/v1/admin/import_histories/#{history.id}", headers: headers
          expect(response).to have_http_status(:unauthorized)
        end
      end

      context '管理者以外のアクセス（生徒）' do
        let!(:student_user) { create(:user) }
        let!(:history) { create(:import_history) }

        it '403が返される' do
          cookie = login_and_get_cookie(student_user)
          get "/api/v1/admin/import_histories/#{history.id}", headers: headers.merge('Cookie' => cookie)
          expect(response).to have_http_status(:forbidden)
        end
      end

      context '管理者以外のアクセス（教員）' do
        let!(:teacher_user) { create(:user, :teacher) }
        let!(:history) { create(:import_history) }

        it '403が返される' do
          cookie = login_and_get_cookie(teacher_user)
          get "/api/v1/admin/import_histories/#{history.id}", headers: headers.merge('Cookie' => cookie)
          expect(response).to have_http_status(:forbidden)
        end
      end

      context '存在しない id' do
        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        it '404が返される' do
          get '/api/v1/admin/import_histories/0', headers: headers.merge('Cookie' => cookie)
          expect(response).to have_http_status(:not_found)
        end
      end
    end
  end

  # 処理中のまま STALE_AFTER を超えた履歴は、表示上 failed として返す(DBの status は processing のまま)
  describe '処理中のまま固まった履歴の status' do
    let!(:admin_user) { create(:user, :admin, high_school: nil) }
    let(:cookie) { login_and_get_cookie(admin_user) }
    let!(:stale) do
      create(:import_history, status: :processing, created_at: ImportHistory::STALE_AFTER.ago - 1.minute)
    end
    let!(:running) do
      create(:import_history, status: :processing, created_at: ImportHistory::STALE_AFTER.ago + 1.minute)
    end

    it '一覧では、固まった履歴は failed、実行中の履歴は processing' do
      get '/api/v1/admin/import_histories', headers: headers.merge('Cookie' => cookie)

      statuses = response.parsed_body['import_histories'].to_h { |h| [h['id'], h['status']] }
      expect(statuses).to eq(stale.id => 'failed', running.id => 'processing')
    end

    it '詳細では、固まった履歴は failed' do
      get "/api/v1/admin/import_histories/#{stale.id}", headers: headers.merge('Cookie' => cookie)

      expect(response.parsed_body['status']).to eq('failed')
    end

    it '詳細では、実行中の履歴は processing' do
      get "/api/v1/admin/import_histories/#{running.id}", headers: headers.merge('Cookie' => cookie)

      expect(response.parsed_body['status']).to eq('processing')
    end
  end

  describe 'GET /api/v1/admin/import_histories/:id/export' do
    context '正常系' do
      subject { get "/api/v1/admin/import_histories/#{history.id}/export", headers: headers.merge('Cookie' => cookie) }

      let!(:admin_user) { create(:user, :admin, high_school: nil) }
      let!(:history) do
        create(:import_history, status: :completed, total_count: 2, success_count: 1, error_count: 1)
      end
      let!(:import_error) { create(:import_error, import_history: history, row_number: 4, message: '選択肢が不足しています') }
      let(:cookie) { login_and_get_cookie(admin_user) }

      it 'ステータス200が返される' do
        subject
        expect(response).to have_http_status(:ok)
      end

      it 'Content-Type が text/csv になる' do
        subject
        expect(response.headers['Content-Type']).to include('text/csv')
      end

      it 'Content-Disposition が attachment になる' do
        subject
        expect(response.headers['Content-Disposition']).to include('attachment')
      end

      it 'CSV本文にエラー内容が含まれる' do
        subject
        expect(response.body).to include('選択肢が不足しています')
        expect(response.body).to include('total:2')
      end
    end

    context '異常系' do
      context '未認証アクセス' do
        let!(:history) { create(:import_history) }

        it '401が返される' do
          get "/api/v1/admin/import_histories/#{history.id}/export", headers: headers
          expect(response).to have_http_status(:unauthorized)
        end
      end

      context '管理者以外のアクセス（生徒）' do
        let!(:student_user) { create(:user) }
        let!(:history) { create(:import_history) }

        it '403が返される' do
          cookie = login_and_get_cookie(student_user)
          get "/api/v1/admin/import_histories/#{history.id}/export", headers: headers.merge('Cookie' => cookie)
          expect(response).to have_http_status(:forbidden)
        end
      end

      context '管理者以外のアクセス（教員）' do
        let!(:teacher_user) { create(:user, :teacher) }
        let!(:history) { create(:import_history) }

        it '403が返される' do
          cookie = login_and_get_cookie(teacher_user)
          get "/api/v1/admin/import_histories/#{history.id}/export", headers: headers.merge('Cookie' => cookie)
          expect(response).to have_http_status(:forbidden)
        end
      end

      context '存在しない id' do
        let!(:admin_user) { create(:user, :admin, high_school: nil) }
        let(:cookie) { login_and_get_cookie(admin_user) }

        it '404が返される' do
          get '/api/v1/admin/import_histories/0/export', headers: headers.merge('Cookie' => cookie)
          expect(response).to have_http_status(:not_found)
        end
      end
    end
  end
end
