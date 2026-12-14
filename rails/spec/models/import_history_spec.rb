# frozen_string_literal: true

# == Schema Information
#
# Table name: import_histories
#
#  id            :bigint           not null, primary key
#  user_id       :bigint           not null
#  unit_id       :bigint
#  file_name     :string(255)      not null
#  file_size     :bigint
#  content_type  :string(255)
#  status        :integer          default("pending"), not null
#  total_count   :integer          default(0), not null
#  success_count :integer          default(0), not null
#  error_count   :integer          default(0), not null
#  started_at    :datetime
#  finished_at   :datetime
#  deleted_at    :datetime
#  created_at    :datetime         not null
#  updated_at    :datetime         not null
#  mode          :integer          default("append"), not null
#  import_type   :integer          default("question"), not null
#
require 'rails_helper'

RSpec.describe ImportHistory, type: :model do
  describe '.model_name.human' do
    it 'モデル名が日本語になる' do
      expect(described_class.model_name.human).to eq('インポート履歴')
    end
  end

  describe '.human_attribute_name' do
    it 'unitが日本語になる' do
      expect(described_class.human_attribute_name(:unit)).to eq('単元')
    end
  end

  describe '.active' do
    let!(:alive) { create(:import_history) }
    let!(:dead) { create(:import_history, deleted_at: Time.current) }

    it 'deleted_at が NULL のレコードのみ返す' do
      expect(described_class.active).to contain_exactly(alive)
    end
  end

  describe '#import_errors' do
    let!(:history) { create(:import_history) }
    let!(:later_row) { create(:import_error, import_history: history, row_number: 5) }
    let!(:earlier_row) { create(:import_error, import_history: history, row_number: 2) }

    it 'row_number 昇順で返る（作成順に依らない）' do
      expect(history.import_errors).to eq([earlier_row, later_row])
    end

    it 'includes で preload しても追加クエリなしに row_number 昇順のまま返る' do
      reloaded = described_class.includes(:import_errors).find(history.id)

      queries = []
      callback = lambda { |_n, _s, _f, _id, payload|
        queries << payload[:sql] if payload[:name] != 'SCHEMA'
      }
      result = nil
      ActiveSupport::Notifications.subscribed(callback, 'sql.active_record') do
        result = reloaded.import_errors.to_a
      end

      expect(result).to eq([earlier_row, later_row])
      expect(queries).to be_empty
    end
  end

  describe 'mode enum' do
    it 'append / overwrite を持つ' do
      expect(described_class.modes.keys).to contain_exactly('append', 'overwrite')
    end

    it '不正な mode は validation で弾かれる' do
      history = build(:import_history, mode: :append)
      history.mode = 'invalid_mode'

      expect(history).not_to be_valid
      expect(history.errors[:mode]).to be_present
    end
  end

  describe 'import_type enum' do
    it 'question / student を持つ' do
      expect(described_class.import_types.keys).to contain_exactly('question', 'student')
    end

    it 'デフォルトは question' do
      expect(build(:import_history).import_type).to eq('question')
    end

    it '不正な import_type は validation で弾かれる' do
      history = build(:import_history)
      history.import_type = 'invalid_type'

      expect(history).not_to be_valid
      expect(history.errors[:import_type]).to be_present
    end
  end

  # 処理中のまま一定時間を超えた履歴は、プロセスの停止などで固まったものとして、表示上 failed として扱う(DBは書き換えない)
  describe '#effective_status' do
    def history_with(status:, created_at:, started_at: nil)
      build(:import_history, unit: nil, import_type: :student, status: status, created_at: created_at,
                             started_at: started_at)
    end

    it 'processing で、STALE_AFTER を超えていれば failed' do
      history = history_with(status: :processing, created_at: ImportHistory::STALE_AFTER.ago - 1.minute)

      expect(history.effective_status).to eq('failed')
    end

    it 'processing で、STALE_AFTER 以内なら processing のまま' do
      history = history_with(status: :processing, created_at: ImportHistory::STALE_AFTER.ago + 1.minute)

      expect(history.effective_status).to eq('processing')
    end

    # 着手が遅れた(キューが混んでいた等)だけの履歴を、固まったと誤判定しないよう、着手済みなら着手時刻から数える
    context '着手済み(started_at がある)の場合' do
      it 'created_at が古くても、着手から STALE_AFTER 以内なら processing のまま' do
        history = history_with(status: :processing, created_at: 1.hour.ago,
                               started_at: ImportHistory::STALE_AFTER.ago + 1.minute)

        expect(history.effective_status).to eq('processing')
      end

      it '着手から STALE_AFTER を超えていれば failed' do
        history = history_with(status: :processing, created_at: 1.hour.ago,
                               started_at: ImportHistory::STALE_AFTER.ago - 1.minute)

        expect(history.effective_status).to eq('failed')
      end
    end

    it 'DBの status は書き換えない' do
      history = create(:import_history, unit: nil, import_type: :student, status: :processing,
                                        created_at: ImportHistory::STALE_AFTER.ago - 1.minute)

      history.effective_status

      expect(history.reload.status).to eq('processing')
    end

    %i[pending completed failed].each do |status|
      it "#{status} は古くてもそのまま" do
        history = history_with(status: status, created_at: 1.day.ago)

        expect(history.effective_status).to eq(status.to_s)
      end
    end
  end

  describe 'unit の必須性' do
    it 'question の場合は unit が必須' do
      history = build(:import_history, unit: nil, import_type: :question)

      expect(history).not_to be_valid
      expect(history.errors[:unit]).to be_present
    end

    it 'student の場合は unit がなくても有効' do
      history = build(:import_history, unit: nil, import_type: :student)

      expect(history).to be_valid
    end
  end
end
