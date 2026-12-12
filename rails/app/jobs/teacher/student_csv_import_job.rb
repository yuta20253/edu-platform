# frozen_string_literal: true

module Teacher
  class StudentCsvImportJob < ApplicationJob
    queue_as :default

    # 取り込みの失敗は、履歴がfailedになり、ユーザーが再アップロードして再実行する設計。
    # 自動の再実行(同じ履歴の二重処理)を避けるため再送せず、原因はログに残す。
    discard_on StandardError do |job, error|
      Rails.logger.error(
        "#{job.class.name} discarded: import_history_id=#{job.arguments.first} " \
        "#{error.class}: #{error.message}"
      )
    end

    def perform(import_history_id)
      history = ImportHistory.find(import_history_id)
      Teacher::StudentCsvBatchImportService.new(history).call
    end
  end
end
