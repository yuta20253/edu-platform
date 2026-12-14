# frozen_string_literal: true

require 'rails_helper'

RSpec.describe Teacher::StudentCsvImportJob, type: :job do
  let(:import_history) { create(:import_history, unit: nil, import_type: :student, status: :processing) }
  let(:service) { instance_double(Teacher::StudentCsvBatchImportService, call: nil) }

  before do
    allow(Teacher::StudentCsvBatchImportService).to receive(:new).and_return(service)
  end

  describe '#perform' do
    context '正常系' do
      it '履歴を渡して取り込みサービスを呼ぶ' do
        described_class.perform_now(import_history.id)

        expect(Teacher::StudentCsvBatchImportService).to have_received(:new).with(import_history)
        expect(service).to have_received(:call)
      end
    end

    # 失敗した取り込みは、履歴がfailedになりユーザーが再アップロードする設計のため、自動で再実行しない
    context '取り込みサービスがStandardErrorを投げた場合' do
      before do
        allow(service).to receive(:call).and_raise(StandardError, 'boom')
        allow(Rails.logger).to receive(:error)
      end

      it '例外を再送せず(再実行の対象にしない)、ジョブとして終了する' do
        expect { described_class.perform_now(import_history.id) }.not_to raise_error
      end

      it '原因が分かるようにエラーをログに残す' do
        described_class.perform_now(import_history.id)

        expect(Rails.logger).to have_received(:error).with(/boom/)
      end
    end
  end
end
