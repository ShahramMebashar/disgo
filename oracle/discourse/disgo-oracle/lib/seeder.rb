# frozen_string_literal: true

# Loaded by plugin.rb; see reset_caches.rb for why it is required here.
require_relative "reset_caches"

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
      @topics = {}
      @suspensions = []
      @counts = { users: 0, categories: 0, topics: 0, posts: 0, likes: 0 }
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
        seed_groups
        seed_categories
        seed_topics
        seed_likes
        seed_badges
        # Last: a suspended user cannot post, so their posts come first.
        @suspensions.each { |user, u| seed_suspension(user, u) }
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

    # Upserts site_settings rows with the data_type the type supervisor gives
    # each setting, the way the verified baseline recipe inserts them
    # (research §0.2). The setter path (add_override!) would also apply
    # upcoming-change default overrides, which could re-enable settings such
    # as boards_enabled. The caller resets (SiteSetting.refresh!) afterwards.
    def seed_site_settings
      settings = @doc["site_settings"] || {}
      raise Error, "site_settings must be an object" if !settings.is_a?(Hash)
      settings.each do |k, v|
        raise Error, "unknown site setting #{k}" if !SiteSetting.has_setting?(k)
        val, type = SiteSetting.type_supervisor.to_db_value(k.to_sym, v)
        SiteSetting.provider.save(k, val, type)
      end
      SiteSetting.refresh! if settings.any?
    end

    def seed_users
      list("users").each do |u|
        username = fetch!(u, "username", "user")
        user =
          User.new(
            username: username,
            name: u["name"],
            active: u.fetch("active", true),
            approved: true,
            admin: !!u["admin"],
            moderator: !!u["moderator"],
            trust_level: u["trust_level"] || TrustLevel[1],
          )
        user.primary_email =
          UserEmail.new(email: fetch!(u, "email", "user #{username}"), primary: true)
        user.password = u["password"] if u["password"].present?
        user.staged = true if u["staged"]
        user.save!
        user.user_option.update!(hide_profile: true) if u["hide_profile"]
        seed_profile(user, u)
        @suspensions << [user, u] if u["suspended_till"].present?
        @users[username] = user
        @counts[:users] += 1
      end
      # Staff auto-group membership is what grant_admin!/grant_moderation! leave
      # behind; read_restricted staff categories check it.
      if @users.values.any?(&:staff?)
        Group.refresh_automatic_groups!(:admins, :moderators, :staff)
      end
    end

    # Profile fields go through UserProfile, which cooks the bio.
    def seed_profile(user, u)
      attrs = u.slice("location", "website")
      attrs["bio_raw"] = u["bio"] if u["bio"].present?
      user.user_profile.update!(attrs) if attrs.any?
    end

    # A suspension as UserSuspender leaves it: the columns and the
    # suspend_user log entry whose details are the reason.
    def seed_suspension(user, u)
      user.update_columns(suspended_at: Time.zone.now, suspended_till: Time.zone.parse(u["suspended_till"]))
      UserHistory.create!(
        action: UserHistory.actions[:suspend_user],
        acting_user_id: Discourse.system_user.id,
        target_user_id: user.id,
        details: u["suspend_reason"],
      )
    end

    VISIBILITY = { nil => :public, "public" => :public, "members" => :members, "staff" => :staff }.freeze

    # Custom groups with members; primary_for and flair_for make the group a
    # member's primary or flair group (and its title the member's title).
    def seed_groups
      list("groups").each do |g|
        name = fetch!(g, "name", "group")
        ctx = "group #{name}"
        vis = ->(key) do
          Group.visibility_levels.fetch(VISIBILITY.fetch(g[key]) { raise Error, "#{ctx}: bad #{key}" })
        end
        group =
          Group.create!(
            name: name,
            full_name: g["full_name"],
            title: g["title"],
            bio_raw: g["bio"],
            flair_icon: g["flair_icon"],
            flair_bg_color: g["flair_bg_color"],
            flair_color: g["flair_color"],
            visibility_level: vis.call("visibility"),
            members_visibility_level: vis.call("members_visibility"),
          )
        Array(g["users"]).each { |u| group.add(user!(u, ctx)) }
        Array(g["primary_for"]).each do |u|
          user!(u, ctx).update_columns(primary_group_id: group.id, title: group.title)
        end
        Array(g["flair_for"]).each { |u| user!(u, ctx).update_columns(flair_group_id: group.id) }
      end
    end

    # Badges through BadgeGranter (which ranks the featured badges); a topic
    # and post_number tie the grant to a post.
    def seed_badges
      list("badges").each do |b|
        ctx = "badge #{b.inspect}"
        badge = Badge.find_by(name: fetch!(b, "badge", ctx)) || raise(Error, "#{ctx}: unknown badge")
        opts = {}
        if b["topic"].present?
          topic = @topics[b["topic"]] || raise(Error, "#{ctx}: unknown topic")
          opts[:post_id] = topic.posts.find_by(post_number: b["post_number"] || 1)&.id ||
            raise(Error, "#{ctx}: no such post")
        end
        BadgeGranter.grant(badge, user!(fetch!(b, "user", ctx), ctx), opts) ||
          raise(Error, "#{ctx}: not granted")
      end
    end

    def seed_categories
      list("categories").each do |c|
        name = fetch!(c, "name", "category")
        ctx = "category #{name.inspect}"
        attrs = { name: name }
        attrs[:slug] = c["slug"] if c["slug"].present?
        attrs[:color] = c["color"] if c["color"].present?
        attrs[:text_color] = c["text_color"] if c["text_color"].present?
        attrs[:description] = c["description"] if c["description"].present?
        attrs[:parent_category_id] = category!(c["parent"], ctx).id if c["parent"].present?
        # A fresh site already seeds some categories (e.g. General/general);
        # a fixture naming one of those updates it instead of colliding.
        existing = Category.find_by(slug: attrs[:slug] || Slug.for(name))
        category = existing || Category.new(user: Discourse.system_user)
        category.assign_attributes(attrs)
        if (groups = c["read_restricted_groups"]).present?
          raise Error, "#{ctx}: read_restricted_groups must be an array" if !groups.is_a?(Array)
          category.set_permissions(groups.to_h { |g| [g, :full] })
        end
        # skip_validations seeds states the validators refuse but sites still
        # hold (a public subcategory of a restricted parent).
        c["skip_validations"] ? category.save!(validate: false) : category.save!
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
        if (to = t["private_message_to"]).present?
          opts[:archetype] = Archetype.private_message
          opts[:target_usernames] = Array(to).join(",")
        end
        first = PostCreator.create!(user!(fetch!(t, "user", ctx), ctx), opts)
        topic = first.topic
        @topics[title] = topic
        @counts[:topics] += 1
        @counts[:posts] += 1

        replies = t["replies"] || []
        raise Error, "#{ctx}: replies must be an array" if !replies.is_a?(Array)
        replies.each { |r| seed_reply(topic, r, "#{ctx} reply") }
        apply_topic_state(topic.reload, t)
      end
    end

    POST_TYPES = { nil => :regular, "regular" => :regular, "whisper" => :whisper }.freeze

    def seed_reply(topic, r, ctx)
      user = user!(fetch!(r, "user", ctx), ctx)
      post =
        if r["post_type"] == "small_action"
          topic.add_small_action(user, fetch!(r, "action_code", ctx))
        else
          type = POST_TYPES.fetch(r["post_type"]) { raise Error, "#{ctx}: bad post_type #{r["post_type"]}" }
          PostCreator.create!(
            user,
            topic_id: topic.id,
            raw: fetch!(r, "raw", ctx),
            post_type: Post.types[type],
            skip_validations: false,
          )
        end
      raise Error, "#{ctx}: post not created" if !post&.persisted?
      # cooked stands in for what the cook pipeline makes of an upload (a
      # lightboxed image) without seeding the upload itself.
      post.update_columns(cooked: r["cooked"]) if r["cooked"].present?
      @counts[:posts] += 1
      post.hide!(PostActionType.types[:inappropriate]) if r["hidden"]
      PostDestroyer.new(Discourse.system_user, post).destroy if r["deleted"]
    end

    # Status changes go through the same APIs staff use, so they leave the
    # small-action posts and logs a real site has.
    def apply_topic_state(topic, t)
      system = Discourse.system_user
      topic.update_pinned(true, true) if t["pinned_globally"]
      topic.update_pinned(true) if t["pinned"]
      topic.update_status("closed", true, system) if t["closed"]
      topic.update_status("archived", true, system) if t["archived"]
      topic.update_status("visible", false, system) if t["visible"] == false
      PostDestroyer.new(system, topic.ordered_posts.first).destroy if t["deleted"]
    end

    def seed_likes
      list("likes").each do |l|
        ctx = "like #{l.inspect}"
        user = user!(fetch!(l, "user", ctx), ctx)
        title = fetch!(l, "topic", ctx)
        topic = @topics[title] || raise(Error, "#{ctx}: unknown topic #{title}")
        post =
          topic.posts.find_by(post_number: fetch!(l, "post_number", ctx)) ||
            raise(Error, "#{ctx}: no such post")
        result = PostActionCreator.like(user, post)
        raise Error, "#{ctx}: #{result.errors.full_messages.join(", ")}" if result.failed?
        @counts[:likes] += 1
      end
    end
  end
end
