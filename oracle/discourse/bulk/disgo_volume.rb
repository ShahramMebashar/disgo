# frozen_string_literal: true
#
# Disgo volume generator: deterministic, seedable synthetic forum data loaded
# with Discourse's own bulk-import tooling (script/bulk_import/base.rb).
# Test-only; runs inside the pinned reference image (oracle/bin/volume).
#
# Copyright (C) Disgo contributors. Licensed under the GNU GPL v2 (see LICENSE).
# Uses the Discourse bulk-import API (GPLv2, Civilized Discourse Construction Kit, Inc.).
#
# Usage (from /var/www/discourse, PG* env pointing at the reference database):
#   bundle exec ruby /disgo/bulk/disgo_volume.rb --seed 1 --users 200 --topics 1000 --posts 10000
#
# Cooking: base.rb pre-cooks with Redcarpet, which is not Discourse's pipeline.
# pre_cook is overridden to call PrettyText.cook (the same engine Post#cook
# uses) and baked_version is set to Post::BAKED_VERSION, so the reference never
# re-bakes the rows. Post bodies are drawn from a pool of --raw-pool distinct
# generated raws so cooking cost is bounded (PrettyText.cook is ~15ms/post;
# 1M posts cooked one by one would take ~4h). Each pool entry is cooked once.

require "optparse"

OPTS = { seed: 1, users: 200, topics: 1000, posts: 10_000, raw_pool: 5000 }
OptionParser
  .new do |o|
    o.on("--seed N", Integer) { |v| OPTS[:seed] = v }
    o.on("--users N", Integer) { |v| OPTS[:users] = v }
    o.on("--topics N", Integer) { |v| OPTS[:topics] = v }
    o.on("--posts N", Integer) { |v| OPTS[:posts] = v }
    o.on("--raw-pool N", Integer) { |v| OPTS[:raw_pool] = v }
  end
  .parse!(ARGV)

require "/var/www/discourse/script/bulk_import/base"

# Seeded markdown generator; a Ruby port of the variety in cmd/cookcorpus generate.
class DisgoVolumeMarkdown
  WORDS = %w[
    lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor
    incididunt ut labore et dolore magna aliqua forum topic reply post thread
  ]
  NON_ASCII = [
    "👩‍👩‍👧‍👦 family",
    "🏳️‍🌈 flag",
    "論壇 討論 回覆",
    "日本語のテキスト",
    "مرحبا بالعالم",
    "שלום עולם",
    "Ünïcödé café naïve",
  ]
  LANGS = ["go", "ruby", "js", "python", "sql", "bash", "json", "", "text"]
  EMOJIS = %w[smile heart +1 tada thinking wave rocket]
  URLS = %w[https://example.com https://example.com/a/b?c=d&e=f http://example.org/path#frag]
  HTML_BITS = [
    "<b>bold</b>",
    "<details><summary>s</summary>body</details>",
    "<span style=\"color:red\">s</span>",
  ]

  def initialize(rng, usernames, category_slugs)
    @r = rng
    @users = usernames
    @cats = category_slugs
  end

  def pick(a) = a[@r.rand(a.size)]

  def sentence(n) = Array.new(1 + @r.rand(n)) { pick(WORDS) }.join(" ")

  def title(i) = "#{Array.new(3 + @r.rand(5)) { pick(WORDS) }.join(" ").capitalize} #{i}"

  def inline
    case @r.rand(13)
    when 0
      "**#{sentence(3)}**"
    when 1
      "*#{sentence(3)}*"
    when 2
      "~~#{sentence(3)}~~"
    when 3
      "`#{pick(WORDS)}()`"
    when 4
      "[#{sentence(2)}](#{pick(URLS)})"
    when 5
      pick(URLS)
    when 6
      "@#{pick(@users)}"
    when 7
      "##{pick(@cats)}"
    when 8
      ":#{pick(EMOJIS)}:"
    when 9
      pick(HTML_BITS)
    when 10
      pick(NON_ASCII)
    else
      sentence(8)
    end
  end

  def para = Array.new(1 + @r.rand(4)) { inline }.join(" ")

  def list
    ordered = @r.rand(2) == 0
    Array.new(2 + @r.rand(4)) { |i| "#{ordered ? "#{i + 1}." : "-"} #{para}" }.join("\n")
  end

  def block
    case @r.rand(10)
    when 0
      "#{"#" * (1 + @r.rand(3))} #{sentence(5)}"
    when 1, 2
      list
    when 3
      "> #{para}"
    when 4
      "```#{pick(LANGS)}\n#{Array.new(1 + @r.rand(4)) { sentence(5) }.join("\n")}\n```"
    when 5
      "[quote=\"#{pick(@users)}, post:1, topic:1\"]\n#{para}\n[/quote]"
    when 6
      "| a | b |\n| --- | :---: |\n| #{inline} | #{inline} |"
    else
      para
    end
  end

  # Unique raws; deterministic for a given seed.
  def pool(n)
    seen = {}
    out = []
    while out.size < n
      raw = Array.new(1 + @r.rand(4)) { block }.join("\n\n")
      next if seen[raw]
      seen[raw] = true
      out << raw
    end
    out
  end
end

class BulkImport::DisgoVolume < BulkImport::Base
  BASE_TIME = Time.utc(2024, 1, 1)
  LIKE = 2 # PostActionType.types[:like]

  def initialize(opts)
    super()
    @o = opts
    @rng = Random.new(opts[:seed])
    @cooked = {}
  end

  # The importer runs against a pristine snapshot: no previous import to resume.
  def execute
    o = @o
    n_cats = [[o[:topics] / 200, 5].max, 50].min
    n_pms = [o[:topics] / 100, 1].max
    usernames = (1..o[:users]).map { |i| "user#{i}" }
    slugs = (1..n_cats).map { |i| "volume-#{i}" }
    md = DisgoVolumeMarkdown.new(@rng, usernames.first(5) + ["nobody"], slugs.first(3) + ["missing"])
    pool = md.pool([o[:raw_pool], o[:posts]].min)

    @before = counts
    puts "Planning #{o[:users]} users, #{n_cats} categories, #{o[:topics]} topics, #{n_pms} PMs, #{o[:posts]} posts..."
    topics, posts, pm_users = plan(md, n_cats, n_pms, pool.size)
    likes = plan_likes(posts)
    @want = { users: o[:users], categories: n_cats, topics: topics.size, posts: posts.size, likes: likes[:rows].size }

    create_users(1..o[:users]) do |i|
      {
        imported_id: i,
        username: "user#{i}",
        name: "User #{i}",
        email: "user#{i}@volume.invalid",
        trust_level: 1 + (i % 3),
        created_at: BASE_TIME,
        last_seen_at: BASE_TIME,
      }
    end
    create_user_emails(1..o[:users]) do |i|
      {
        imported_id: i,
        user_id: user_id_from_imported_id(i),
        email: "user#{i}@volume.invalid",
        created_at: BASE_TIME,
      }
    end

    create_categories(1..n_cats) do |i|
      {
        imported_id: i,
        name: "Volume #{i}",
        slug: "volume-#{i}",
        description: "Synthetic volume category #{i}.",
        created_at: BASE_TIME,
      }
    end

    create_topics(topics) do |t|
      row = {
        imported_id: t[:id],
        title: t[:title],
        user_id: user_id_from_imported_id(t[:user]),
        created_at: t[:at],
        archived: false,
        pinned_globally: false,
      }
      if t[:pm]
        row[:archetype] = Archetype.private_message
        row[:category_id] = nil
      else
        row[:category_id] = category_id_from_imported_id(t[:cat])
      end
      row
    end

    create_topic_allowed_users(pm_users) do |topic, user|
      { topic_id: topic_id_from_imported_id(topic), user_id: user_id_from_imported_id(user) }
    end

    create_records(posts, "post", POST_COLUMNS + [:baked_version]) do |p|
      {
        imported_id: p[:id],
        topic_id: topic_id_from_imported_id(p[:topic]),
        user_id: user_id_from_imported_id(p[:user]),
        raw: pool[p[:raw]],
        created_at: p[:at],
        reply_to_post_number: p[:reply_to],
        like_count: likes[:count][p[:id]] || 0,
        baked_version: Post::BAKED_VERSION,
        # Post#omit_nofollow? for the author (consumed by process_post/pre_cook; not a column).
        omit_nofollow: omit_nofollow?(trust_level_of(p[:user])),
      }
    end

    create_post_actions(likes[:rows]) do |post, user, at|
      {
        post_id: post_id_from_imported_id(post),
        user_id: user_id_from_imported_id(user),
        post_action_type_id: LIKE,
        created_at: at,
      }
    end
  end

  # base.rb logs and swallows COPY failures; refuse to report success on a partial import.
  def execute_after
    after = counts
    got = after.to_h { |k, v| [k, v - @before[k]] }
    raise "volume import incomplete: want #{@want}, got #{got}" if got != @want
    puts "Imported #{got}"
  end

  def counts
    {
      users: User.unscoped.count,
      categories: Category.unscoped.count,
      topics: Topic.unscoped.count,
      posts: Post.unscoped.count,
      likes: PostAction.unscoped.where(post_action_type_id: LIKE).count,
    }
  end

  # process_raw converts foreign BBCode ([QUOTE="x"] → [QUOTE=x], escapes HTML);
  # the generated raws are already Discourse markdown, so keep them verbatim.
  def process_raw(raw) = raw

  # The base class cooks inside process_post, so the author's omit_nofollow is
  # stashed for pre_cook (Post#markdown_options passes it to PrettyText.cook).
  def process_post(post)
    @omit_nofollow = post[:omit_nofollow] == true
    super
  end

  # Cooked once per (raw, omit_nofollow). Post#cook options that need records
  # the importer lacks (onebox, hashtag/mention lookups) stay deferred: see
  # docs/parity/M0b-followups.md.
  def pre_cook(raw)
    @cooked[[raw, @omit_nofollow]] ||= PrettyText.cook(raw, omit_nofollow: @omit_nofollow)
  end

  # Mirrors Post#add_nofollow?: TL3+ authors omit nofollow unless
  # tl3_links_no_follow is set (the volume has no staff authors).
  def omit_nofollow?(trust_level) = trust_level >= 3 && !SiteSetting.tl3_links_no_follow

  # Matches the create_users block: trust_level 1 + (imported id % 3).
  def trust_level_of(imported_user_id) = 1 + (imported_user_id % 3)

  private

  # Topics, posts and PM participants in chronological order: every event is one
  # minute after the previous; replies go to an already-created topic.
  def plan(md, n_cats, n_pms, pool_size)
    o = @o
    topics = []
    posts = []
    pm_users = []
    replies_left = [o[:posts] - o[:topics], 0].max
    topics_left = o[:topics]
    posts_in = Hash.new(0)
    at = BASE_TIME
    pid = 0
    while topics_left > 0 || replies_left > 0
      at += 60
      new_topic =
        topics.empty? || replies_left == 0 ||
          (topics_left > 0 && @rng.rand(topics_left + replies_left) < topics_left)
      if new_topic
        t = { id: topics.size + 1, title: md.title(topics.size + 1), user: 1 + @rng.rand(o[:users]), cat: 1 + @rng.rand(n_cats), at: at }
        topics << t
        topics_left -= 1
        topic = t[:id]
        user = t[:user]
      else
        topic = topics[@rng.rand(topics.size)][:id]
        user = 1 + @rng.rand(o[:users])
        replies_left -= 1
      end
      posts_in[topic] += 1
      n = posts_in[topic]
      reply_to = n > 2 && @rng.rand(5) == 0 ? 2 + @rng.rand(n - 2) : nil
      posts << { id: pid += 1, topic: topic, user: user, raw: @rng.rand(pool_size), at: at, reply_to: reply_to }
    end

    n_pms.times do |k|
      at += 60
      id = o[:topics] + k + 1
      a = 1 + @rng.rand(o[:users])
      b = 1 + (a % o[:users])
      topics << { id: id, title: md.title(id), user: a, pm: true, at: at }
      pm_users << [id, a] << [id, b]
      (1 + @rng.rand(3)).times do |j|
        posts << { id: pid += 1, topic: id, user: j.even? ? a : b, raw: @rng.rand(pool_size), at: at + j }
      end
    end
    [topics, posts, pm_users]
  end

  # About one like per four posts, never by the author, at most once per user.
  def plan_likes(posts)
    users = @o[:users]
    seen = {}
    rows = []
    count = Hash.new(0)
    (posts.size / 4).times do
      p = posts[@rng.rand(posts.size)]
      u = 1 + @rng.rand(users)
      next if u == p[:user] || seen[[p[:id], u]]
      seen[[p[:id], u]] = true
      count[p[:id]] += 1
      rows << [p[:id], u, p[:at] + 30]
    end
    { rows: rows, count: count }
  end
end

BulkImport::DisgoVolume.new(OPTS).run
