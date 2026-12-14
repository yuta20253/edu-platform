# frozen_string_literal: true

module Csv
  # ImportHistoryのステータス遷移・ImportErrorの蓄積保存・トランザクション制御(全件成功 or 全件失敗)
  # を担う汎用サービス。行ごとのDB書き込みはrow_importerに委譲する。
  # form_classは `.from_csv_row(row)` を実装している必要がある。
  class BatchImportService
    require 'csv'

    # before_rows: トランザクション内・CSV行処理の前に一度だけ呼ぶフック(overwriteモードの事前削除等)
    # row_importer: 有効な行1件ごとに form を渡して呼ぶ callable。実際のUpsert処理を担う
    # form_context: form_class.from_csv_row(row, **form_context) にそのまま渡すキーワード引数
    # form_classは `.from_csv_row(row)` に加え、必須のCSVヘッダー配列を定数 `REQUIRED_HEADERS` として持つ必要がある。
    def initialize(import_history, form_class:, row_importer:, before_rows: nil, form_context: {})
      @import_history = import_history
      @file = import_history.file
      @form_class = form_class
      @row_importer = row_importer
      @before_rows = before_rows
      @form_context = form_context
      @errors = []
      @total_count = 0
    end

    def call
      return skip_import unless start_import!

      begin
        ActiveRecord::Base.transaction do
          @file.open do |template|
            validate_headers!(template.path)
            @before_rows&.call

            CSV.foreach(template.path, headers: true, encoding: 'bom|utf-8').with_index(2) do |row, line_number|
              @total_count += 1
              process_row(row, line_number)
            end
          end

          raise CsvImportError if @errors.any?

          complete_import!
        end
      rescue CsvImportError
        save_errors
        fail_import!
      rescue StandardError => e
        fail_import!
        raise e
      end
    end

    private

    # ヘッダーが不正な場合、行の処理に入る前に通常の行エラーと同じ経路(CsvImportError)でfailedにする。
    # row_number: 1はヘッダー行(1行目)を指す。
    def validate_headers!(path)
      Csv::HeaderValidator.new(path, @form_class).call
    rescue Csv::Errors::InvalidHeader => e
      @errors << {
        import_history_id: @import_history.id,
        row_number: 1,
        message: e.message,
        created_at: Time.current,
        updated_at: Time.current
      }
      raise CsvImportError
    end

    def process_row(row, line_number)
      form = @form_class.from_csv_row(row, **@form_context)

      unless form.valid?
        @errors << {
          import_history_id: @import_history.id,
          row_number: line_number,
          message: form.errors.full_messages.join(', '),
          created_at: Time.current,
          updated_at: Time.current
        }
        return
      end

      @row_importer.call(form)
    end

    # 着手できなかった(確定済み・着手済み、または pending のまま作られた履歴など)ことを残す。
    # 正常な防御でも、頻発するなら異常のため、原因を追えるようにする。
    def skip_import
      Rails.logger.warn(
        "#{self.class.name} skipped: import_history_id=#{@import_history.id} " \
        "status=#{@import_history.reload.status}"
      )
      nil
    end

    def start_import!
      updated = ImportHistory.where(id: @import_history.id, status: :processing, started_at: nil).update_all(
        started_at: Time.current, updated_at: Time.current
      )
      updated == 1
    end

    def complete_import!
      @import_history.update!(
        status: :completed,
        finished_at: Time.current,
        success_count: @total_count,
        total_count: @total_count
      )
    end

    def save_errors
      return if @errors.empty?

      ImportError.insert_all(@errors)
    end

    def fail_import!
      @import_history.update!(
        status: :failed,
        finished_at: Time.current,
        error_count: @errors.size,
        total_count: @total_count
      )
    end
  end
end
