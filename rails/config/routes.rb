Rails.application.routes.draw do
  devise_for :users, skip: [:sessions, :registrations]

  namespace :api do
    namespace :v1 do
      devise_scope :user do
        post "/user/login", to: "sessions#create"
        delete "/user/logout", to: "sessions#destroy"
        post "/student/signup", to: "registrations#create"
        post "/teacher/signup", to: "registrations#create"
        post "/admin/signup",   to: "registrations#create"
      end

      post "/password/reset/request", to: "password_resets#create"
      patch "/password/reset", to: "password_resets#update"
      post "password/verify", to: "password_resets#verify"

      get "/me", to: "users#show"
      patch "/profile", to: "profiles#update"

      resources :prefectures, only: :index
      resources :addresses, only: :index

      resources :high_schools, only: [:index] do
        resources :grades, only: :index
      end

      namespace :student do
        resource :dashboard, only: :show
        resources :goals
        resources :draft_tasks, only: [:show, :create]
        resources :tasks, only: [:index, :show, :create, :update] do
          resource :submission, only: :update
          resources :units, only: :show do
            resources :questions, only: :index
            resources :study_logs, only: [:create, :update]
            resources :answers, only: [:create] do
              collection do
                patch :update
              end
            end
            resource :confirmation, only: :show
          end
        end
        resources :courses, only: :index
        resources :announcements, only: [:index, :show]
        resources :analytics, only: :index
        namespace :analytics do
          resource :summary, only: :show
        end
        resources :interview_requests, only: [:index, :show, :create, :destroy] do
          resources :messages, only: [:index, :create], controller: 'interview_request_messages'
        end
        resources :teachers, only: :index
        resource :calendar, only: :show
        resource :account_link, only: :create do
          post :preview, on: :member
        end
      end

      namespace :teacher do
        resources :colleagues, only: [:index, :show, :create], controller: "teachers"
        resources :students, only: [:index, :show, :create]
        resources :permissions, only: [:index, :show, :update]
        resources :announcements, only: [:index, :show, :create, :update, :new, :edit]
        resources :teacher_notifications, only: [:index, :create]
        resources :teacher_notification_results, only: :index
        resources :grades, only: :index
        resources :school_classes, only: [:index, :show]
        resources :school_class_requests, only: [:index, :show, :create, :update, :destroy]
        resources :interview_requests, only: [:index, :show, :create, :update, :destroy] do
          resources :messages, only: [:index, :create], controller: 'interview_request_messages'
        end
        resource :dashboard, only: :show
        resource :import_students, only: :create do
          post :dry_run, on: :member
        end
        resources :import_histories, only: [:index, :show] do
          get :export, on: :member
        end
      end

      namespace :admin do
        resource :dashboard, only: :show
        resource :analytics, only: :show
        resources :admins, only: [:index, :show, :create, :update, :destroy]
        resources :announcements, only: [:index, :show, :create, :update, :destroy] do
          post :publish, on: :member
        end
        resources :addresses, only: :index
        resources :high_schools, only: [:index, :show] do
          resources :teachers, only: [:index, :create, :update]
          resources :grades, only: :index
          resources :announcements, only: :index, module: :high_schools
        end

        get 'csv_template/questions', to: 'csv_templates#questions'

        resources :import_histories, only: %i[index show] do
          get :export, on: :member
        end

        resources :courses, only: [:index, :show] do
          resources :units, only: :show do
            resource :import_questions, only: :create do
              post :dry_run, on: :member
            end
          end
        end
      end
    end
  end

  # Define your application routes per the DSL in https://guides.rubyonrails.org/routing.html

  # Reveal health status on /up that returns 200 if the app boots with no exceptions, otherwise 500.
  # Can be used by load balancers and uptime monitors to verify that the app is live.
  get "up" => "rails/health#show", as: :rails_health_check

  mount LetterOpenerWeb::Engine, at: "/letter_opener" if Rails.env.development?

  # Defines the root path route ("/")
  # root "posts#index"
end
