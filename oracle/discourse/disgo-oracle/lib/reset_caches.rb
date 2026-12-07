# frozen_string_literal: true

module ::DisgoOracle
  # /disgo-oracle/reset swaps the database and clears Redis and Rails.cache,
  # but Category keeps per-process DistributedCaches keyed by category id
  # (subcategory ids, urls, definition topic ids). After a reset to another
  # fixture they describe the previous database: a category list misses its
  # subcategories and badges link stale slugs. Clearing them with Rails.cache
  # keeps plugin.rb unchanged: its bytes feed every stylesheet digest
  # (Stylesheet::Manager.fs_assets_hash), which Disgo vendors.
  # ApplicationSerializer's fragment cache (SiteSerializer's group names
  # among others) is a per-process DistributedCache too: a fixture's public
  # groups would otherwise show in the next fixture's site preload.
  module ClearCategoryCaches
    def clear(*args, **kwargs)
      Category.clear_subcategory_ids
      Category.class_variable_get(:@@url_cache).clear
      Category.reset_topic_ids_cache
      ApplicationSerializer.fragment_cache.clear
      super
    end
  end
end

Rails.cache.singleton_class.prepend(::DisgoOracle::ClearCategoryCaches)
