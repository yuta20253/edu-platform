# frozen_string_literal: true

require 'rails_helper'

# 管理者が教員を追加してから、本人が招待を受諾するまでの横断的な振る舞いを確かめる。
RSpec.describe '管理者による教員追加と招待待ち', type: :request do
  let(:headers) do
    {
      'Content-Type' => 'application/json',
      'Accept' => 'application/json'
    }
  end

  let!(:admin_user) { create(:user, :admin, high_school: nil) }
  let!(:school)     { create(:high_school) }
  let!(:grade)      { create(:grade, high_school: school, year: 1) }
  let!(:login_teacher) do
    user = create(:user, :teacher, :invitation_completed, high_school: school, grade: nil)
    create(:teacher_permission, user: user, grade_scope: :all_grades, manage_other_teachers: true)
    user
  end
  let(:admin_cookie)   { login_and_get_cookie(admin_user.email) }
  let(:teacher_cookie) { login_and_get_cookie(login_teacher.email) }
  let(:new_email)      { 'invited@example.com' }
  let(:new_teacher_params) do
    {
      name: '招待太郎',
      name_kana: 'ショウタイ タロウ',
      email: new_email,
      grade_scope: 'own_grade',
      manage_other_teachers: false,
      grade_ids: [grade.id]
    }.to_json
  end

  def login_and_get_cookie(email, password = 'password')
    post '/api/v1/user/login',
         params: { email: email, password: password }.to_json,
         headers: headers
    response.headers['Set-Cookie']&.split(';')&.first
  end

  def add_teacher_as_admin
    post "/api/v1/admin/high_schools/#{school.id}/teachers",
         params: new_teacher_params,
         headers: headers.merge('Cookie' => admin_cookie)
  end

  def fetch_dashboard_stats
    get '/api/v1/admin/dashboard', headers: headers.merge('Cookie' => admin_cookie)
    response.parsed_body['stats']
  end

  def fetch_pending_teacher_emails
    get '/api/v1/teacher/teacher_notifications', headers: headers.merge('Cookie' => teacher_cookie)
    response.parsed_body.pluck('email')
  end

  before do
    # Bullet が複数件で検知できるよう、受諾済み・招待待ちの教員を複数用意しておく
    create_list(:user, 2, :teacher, :invitation_completed, high_school: school, grade: nil)
    create_list(:user, 2, :teacher, :invitation_pending, high_school: school, grade: nil)
  end

  describe '管理者が教員を追加したとき' do
    it '教員側の招待未完了の教員一覧に追加した教員が現れる' do
      add_teacher_as_admin

      expect(fetch_pending_teacher_emails).to include(new_email)
    end

    it 'ダッシュボードの pending_teacher_count だけが 1 増え、teacher_count は増えない' do
      before_stats = fetch_dashboard_stats
      add_teacher_as_admin
      after_stats = fetch_dashboard_stats

      expect(after_stats['pending_teacher_count']).to eq(before_stats['pending_teacher_count'] + 1)
      expect(after_stats['teacher_count']).to eq(before_stats['teacher_count'])
    end
  end

  describe '追加された教員が招待を受諾したとき' do
    let(:new_password) { 'new-password-123' }

    def accept_invitation(user)
      # メール本文からはトークンを取れないため、再発行したトークンを使う
      token = user.send(:set_reset_password_token)
      patch '/api/v1/password/reset',
            params: { password_reset: { reset_password_token: token,
                                        password: new_password,
                                        password_confirmation: new_password } }.to_json,
            headers: headers
    end

    it 'password_reset_required が false になり、新しいパスワードでログインでき、teacher_count へ移る' do
      add_teacher_as_admin
      user = User.find_by!(email: new_email)
      before_stats = fetch_dashboard_stats

      accept_invitation(user)
      expect(response).to have_http_status(:ok)
      expect(user.reload.password_reset_required).to be(false)

      post '/api/v1/user/login', params: { email: new_email, password: new_password }.to_json, headers: headers
      expect(response).to have_http_status(:ok)

      after_stats = fetch_dashboard_stats
      expect(after_stats['teacher_count']).to eq(before_stats['teacher_count'] + 1)
      expect(after_stats['pending_teacher_count']).to eq(before_stats['pending_teacher_count'] - 1)
    end
  end
end
