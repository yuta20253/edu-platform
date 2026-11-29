# frozen_string_literal: true

module Api
  module V1
    module Admin
      class AnnouncementsController < BaseController
        before_action :set_announcement, only: %i[show update destroy publish]
        before_action :authorize_announcement, only: %i[update destroy publish]

        def index
          announcements = AnnouncementsQuery.new
                                            .search(params[:q])
                                            .filter_by_status(params[:status])
                                            .order_default
                                            .result
                                            .includes(:publisher, :announcement_targets)
                                            .page(sanitized_page).per(sanitized_per_page)

          render json: {
            announcements: ActiveModelSerializers::SerializableResource.new(
              announcements, each_serializer: ::Admin::AnnouncementListSerializer
            ),
            meta: pagination_meta(announcements)
          }
        end

        def show
          render json: { announcement: ::Admin::AnnouncementDetailSerializer.new(@announcement) }
        end

        def create
          form = ::Admin::AnnouncementForm.new(publisher: current_user, **announcement_params.to_h.symbolize_keys)

          if form.save
            render json: { message: 'お知らせを作成しました。', announcement_id: form.announcement.id }, status: :created
          else
            render json: { errors: form.errors.full_messages }, status: :unprocessable_content
          end
        end

        def update
          form = ::Admin::AnnouncementForm.new(announcement: @announcement, **announcement_params.to_h.symbolize_keys)

          if form.save
            render json: { message: 'お知らせを更新しました。' }, status: :ok
          else
            render json: { errors: form.errors.full_messages }, status: :unprocessable_content
          end
        end

        def destroy
          @announcement.destroy!
          head :no_content
        end

        def publish
          publisher = ::Admin::PublishAnnouncementService.new(@announcement)

          if publisher.call
            render json: { message: 'お知らせを配信しました。' }, status: :ok
          else
            render json: { errors: @announcement.errors.full_messages }, status: :unprocessable_content
          end
        end

        private

        def set_announcement
          @announcement = announcement_scope.find(params.expect(:id))
        end

        def authorize_announcement
          authorize @announcement
        end

        def announcement_scope
          Announcement.where(publisher_id: User.admins.select(:id))
        end

        def announcement_params
          params.expect(announcement: %i[title content status scheduled_at])
        end
      end
    end
  end
end
