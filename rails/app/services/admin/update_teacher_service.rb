# frozen_string_literal: true

module Admin
  class UpdateTeacherService
    class PermissionNotFoundError < StandardError
      def initialize(msg = '権限情報が見つかりません')
        super
      end
    end

    PERMISSION_KEYS = %i[grade_scope manage_other_teachers grade_ids].freeze

    def initialize(user:, params:)
      @user = user
      @params = params
    end

    def call
      ActiveRecord::Base.transaction do
        update_user_attributes
        update_permission_attributes
        update_teacher_grades

        @user.reload
      end
    end

    private

    def update_user_attributes
      user_attrs = @params.slice(:name, :name_kana, :email).compact
      validate_name_kana_format(user_attrs[:name_kana])
      @user.update!(user_attrs) if user_attrs.present?
    end

    # 一覧は name_kana の五十音順のため、他の登録経路と同じくカタカナだけを許す
    # (空は User の presence 検証に任せる)
    def validate_name_kana_format(name_kana)
      return if name_kana.blank? || NameValidatable::KATAKANA_REGEX.match?(name_kana)

      @user.errors.add(:name_kana, :invalid)
      raise ActiveRecord::RecordInvalid, @user
    end

    def update_permission_attributes
      if @user.teacher_permission.nil?
        raise PermissionNotFoundError if permission_params_given?

        return
      end

      permission_attrs = @params.slice(:grade_scope, :manage_other_teachers).compact
      permission_attrs[:lock_version] = @params[:permission_lock_version]
      @user.teacher_permission.update!(permission_attrs)
    end

    def permission_params_given?
      PERMISSION_KEYS.any? { |key| @params.key?(key) }
    end

    def update_teacher_grades
      return unless @params.key?(:grade_ids)

      @user.teacher_grades.destroy_all
      valid_grade_ids.each { |grade_id| @user.teacher_grades.create!(grade_id: grade_id) }
    end

    # grade_scopeがall_gradesの場合、クライアントが指定したgrade_idsは無視して
    # 所属校の全学年を設定する(grade_scopeとTeacherGradeの不整合を防ぐ)
    def valid_grade_ids
      return @user.high_school.grades.pluck(:id) if @user.teacher_permission.all_grades?

      # 対象教師の所属校に属さない学年IDが紛れ込んでも無視する
      @user.high_school.grades.where(id: Array(@params[:grade_ids])).pluck(:id)
    end
  end
end
