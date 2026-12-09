# frozen_string_literal: true

require 'rails_helper'

RSpec.describe AuthMailer, type: :mailer do
  describe '#invite_user' do
    let(:user) { build_stubbed(:user, email: 'a+b&c#d@example.com') }
    let(:mail) { described_class.invite_user(user, 'tok/en?x') }

    before { allow(ENV).to receive(:fetch).and_call_original }

    it '招待リンクのトークンと email を URL エンコードする' do
      allow(ENV).to receive(:fetch).with('FRONTEND_URL', nil).and_return('https://front.example.com')

      expect(mail.body.to_s).to include(
        'https://front.example.com/password/reset/tok%2Fen%3Fx?email=a%2Bb%26c%23d%40example.com'
      )
    end
  end
end
