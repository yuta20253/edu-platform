# frozen_string_literal: true

require 'rails_helper'

# 管理者の単元詳細・ダッシュボードの「最近の取り込み」で使う共通シリアライザ
RSpec.describe ImportHistorySerializer do
  def status_of(history)
    ActiveModelSerializers::SerializableResource.new(history, serializer: described_class).as_json[:status]
  end

  # 処理中のまま STALE_AFTER を超えた履歴は、表示上 failed として返す(DBの status は processing のまま)
  it '処理中のまま固まった履歴は failed' do
    history = create(:import_history, status: :processing, created_at: ImportHistory::STALE_AFTER.ago - 1.minute)

    expect(status_of(history)).to eq('failed')
  end

  it '実行中の履歴は processing' do
    history = create(:import_history, status: :processing, created_at: ImportHistory::STALE_AFTER.ago + 1.minute)

    expect(status_of(history)).to eq('processing')
  end

  it '完了した履歴は古くても completed' do
    history = create(:import_history, status: :completed, created_at: 1.day.ago)

    expect(status_of(history)).to eq('completed')
  end
end
