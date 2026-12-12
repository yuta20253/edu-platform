# frozen_string_literal: true

# ImportHistoryのクエリオブジェクト(Admin::ImportHistoriesQuery / Teacher::ImportHistoriesQuery)で
# 共通のフィルタ・ソートロジックをまとめたモジュール。
# includeするクラスは @scope に ImportHistory の Relation を持つこと。
module ImportHistoriesFilterable
  SORT_WHITELIST = %w[created_at total_count success_count error_count status].freeze
  ORDER_WHITELIST = %w[asc desc].freeze
  DEFAULT_SORT = 'created_at'
  DEFAULT_ORDER = 'desc'

  def active
    @scope = @scope.active
    self
  end

  def by_status(status)
    return self unless status.is_a?(String) || status.is_a?(Symbol)
    return self if status.to_s.blank?
    return self unless ImportHistory.statuses.key?(status.to_s)

    # 処理中のまま固まった履歴は failed として絞り込む(DBの status は書き換えない)
    @scope = @scope.where(Arel.sql(ImportHistory.effective_status_sql).eq(ImportHistory.statuses[status.to_s]))
    self
  end

  def by_period(from, to)
    from_date = parse_date(from)
    to_date = parse_date(to)

    @scope = @scope.where(import_histories: { created_at: from_date.beginning_of_day.. }) if from_date
    @scope = @scope.where(import_histories: { created_at: ..to_date.end_of_day }) if to_date
    self
  end

  def order_by(sort, order)
    sort_key = SORT_WHITELIST.include?(sort.to_s) ? sort.to_s : DEFAULT_SORT
    order_dir = ORDER_WHITELIST.include?(order.to_s) ? order.to_s : DEFAULT_ORDER
    # タイブレークは id: :desc 固定。デフォルトの並び順（created_at desc = 新しい順）と
    # 向きを揃えるため、Admin::CoursesQuery の id: :asc とは意図的に異なる。
    @scope = @scope.order(order_clause(sort_key, order_dir)).order(id: :desc)
    self
  end

  def result
    @scope
  end

  private

  # status は、処理中のまま固まった履歴を failed とみなした値で並べる
  def order_clause(sort_key, order_dir)
    return { import_histories: { sort_key => order_dir } } unless sort_key == 'status'

    Arel.sql(ImportHistory.effective_status_sql).public_send(order_dir == 'asc' ? :asc : :desc)
  end

  def parse_date(value)
    return nil unless value.is_a?(String)
    return nil if value.blank?

    Date.parse(value)
  rescue ArgumentError
    nil
  end
end
