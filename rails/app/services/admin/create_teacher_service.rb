# frozen_string_literal: true

module Admin
  class CreateTeacherService < Common::CreateUserService
    def initialize(school:, attributes:)
      super()
      @school = school
      @attributes = attributes
    end

    private

    def role_name
      :teacher
    end

    def build_user(role, password)
      user = User.new(
        name: @attributes[:name],
        name_kana: @attributes[:name_kana],
        email: @attributes[:email],
        user_role: role,
        high_school: @school,
        password: password,
        password_confirmation: password,
        password_reset_required: true
      )
      # User#validates :name・:name_kana の presence は on: :update のみのため、作成時にも
      # 明示的にチェックする(フォームの必須入力を素通しでAPIを叩かれた場合の防御)
      user.errors.add(:name, :blank) if user.name.blank?
      user.errors.add(:name_kana, :blank) if user.name_kana.blank?
      # 一覧は name_kana の五十音順のため、他の登録経路と同じくカタカナだけを許す
      if user.name_kana.present? && !NameValidatable::KATAKANA_REGEX.match?(user.name_kana)
        user.errors.add(:name_kana, :invalid)
      end
      raise ActiveRecord::RecordInvalid, user if user.errors.any?

      user
    end

    def after_create(user)
      permission = user.create_teacher_permission!(
        grade_scope: @attributes[:grade_scope],
        manage_other_teachers: @attributes[:manage_other_teachers]
      )

      grade_ids_for(permission).each { |grade_id| user.teacher_grades.create!(grade_id: grade_id) }
    end

    # grade_scopeがall_gradesの場合、クライアントが指定したgrade_idsは無視して
    # 所属校の全学年を設定する(grade_scopeとTeacherGradeの不整合を防ぐ)
    def grade_ids_for(permission)
      return @school.grades.pluck(:id) if permission.all_grades?

      # 対象校に属さない学年IDが紛れ込んでも無視する(他校の学年に紐付けられないようにする)
      @school.grades.where(id: Array(@attributes[:grade_ids])).pluck(:id)
    end
  end
end
