# frozen_string_literal: true

module Teacher
  class ImportHistoryListSerializer < ActiveModel::Serializer
    attributes :id, :file_name, :status, :mode, :total_count, :success_count, :error_count, :created_at

    # 処理中のまま固まった履歴は、表示上 failed として返す
    def status
      object.effective_status
    end
  end
end
