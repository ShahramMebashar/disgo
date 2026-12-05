# frozen_string_literal: true

module ::DisgoOracle
  # Creates a fixture document's records through Discourse model and service
  # APIs, so callbacks, validations and side effects match a real site.
  class Seeder
    class Error < StandardError
    end

    def initialize(doc)
      raise Error, "fixture must be a JSON object" if !doc.is_a?(Hash)
      @doc = doc
      @users = {}
      @categories = {}
      @counts = { users: 0, categories: 0, topics: 0, posts: 0 }
    end

    def seed!
      # Seeding many posts back to back is not what rate limits are for.
      was_disabled = RateLimiter.disabled?
      RateLimiter.disable
      seed_site_settings
      # All-or-nothing for the records. Site settings (and their Redis and
      # MessageBus side effects) are outside, so a failed seed still needs a
      # reset from the template.
      ActiveRecord::Base.transaction do
        seed_users
        seed_categories
        seed_topics
      end
      @counts
    ensure
      RateLimiter.enable if !was_disabled
    end

    private

    def list(key)
      value = @doc[key] || []
      raise Error, "#{key} must be an array" if !value.is_a?(Array)
      value
    end

    def fetch!(hash, key, ctx)
      value = hash[key]
      raise Error, "#{ctx}: missing #{key}" if value.blank?
      value
    end

    def seed_site_settings
      settings = @doc["site_settings"] || {}
      raise Error, "site_settings must be an object" if !settings.is_a?(Hash)
      settings.each { |k, v| SiteSetting.public_send("#{k}=", v) }
    end

    def seed_users
      list("users").each do |u|
        username = fetch!(u, "username", "user")
        user =
          User.new(
            username: username,
            name: u["name"],
            active: true,
            approved: true,
            admin: !!u["admin"],
            moderator: !!u["moderator"],
            trust_level: u["trust_level"] || TrustLevel[1],
          )
        user.primary_email =
          UserEmail.new(email: fetch!(u, "email", "user #{username}"), primary: true)
        user.password = u["password"] if u["password"].present?
        user.save!
        @users[username] = user
        @counts[:users] += 1
      end
    end

    def seed_categories
      list("categories").each do |c|
        name = fetch!(c, "name", "category")
        attrs = { name: name }
        attrs[:slug] = c["slug"] if c["slug"].present?
        attrs[:color] = c["color"] if c["color"].present?
        attrs[:text_color] = c["text_color"] if c["text_color"].present?
        attrs[:description] = c["description"] if c["description"].present?
        # A fresh site already seeds some categories (e.g. General/general);
        # a fixture naming one of those updates it instead of colliding.
        existing = Category.find_by(slug: attrs[:slug] || Slug.for(name))
        category =
          if existing
            existing.update!(attrs)
            existing
          else
            Category.create!(attrs.merge(user: Discourse.system_user))
          end
        @categories[category.slug] = category
        @counts[:categories] += 1
      end
    end

    def user!(username, ctx)
      @users[username] || User.find_by_username(username) ||
        raise(Error, "#{ctx}: unknown user #{username}")
    end

    def category!(slug, ctx)
      @categories[slug] || Category.find_by(slug: slug) ||
        raise(Error, "#{ctx}: unknown category #{slug}")
    end

    def seed_topics
      list("topics").each do |t|
        title = fetch!(t, "title", "topic")
        ctx = "topic #{title.inspect}"
        opts = { title: title, raw: fetch!(t, "raw", ctx), skip_validations: false }
        opts[:category] = category!(t["category"], ctx).id if t["category"].present?
        first = PostCreator.create!(user!(fetch!(t, "user", ctx), ctx), opts)
        @counts[:topics] += 1
        @counts[:posts] += 1

        replies = t["replies"] || []
        raise Error, "#{ctx}: replies must be an array" if !replies.is_a?(Array)
        replies.each do |r|
          PostCreator.create!(
            user!(fetch!(r, "user", "#{ctx} reply"), "#{ctx} reply"),
            topic_id: first.topic_id,
            raw: fetch!(r, "raw", "#{ctx} reply"),
            skip_validations: false,
          )
          @counts[:posts] += 1
        end
      end
    end
  end
end
