# frozen_string_literal: true

# Dumps every Rails route (main app plus mounted engines) as JSON for the
# Disgo parity inventory. Run with: bin/rails runner /disgo/dump_routes.rb OUT
# Each entry: {"verb","path","controller","action","engine","alternatives"};
# "(.:format)" is stripped, internal /rails/* routes are skipped. Exactly one
# entry per verb+path. When several routes share a verb+path, the primary
# controller/action is the one Rails itself dispatches to: each member's path
# is turned into a concrete sample (params filled from requirements, optional
# groups dropped) and passed to recognize_path. If recognition fails, the
# fallback is: first route without request constraints, else first served by a
# core controller (app/controllers), else first in precedence order. Every
# other route sharing the verb+path is listed in "alternatives" as
# {"controller","action","requirements"}. See ADR 0003 "routes.json format".

require "json"

out_path = ARGV[0] || "/tmp/routes.json"

def engine_class(route)
  app = route.app
  rack_app = app.respond_to?(:rack_app) ? app.rack_app : app
  rack_app.is_a?(Class) && rack_app < Rails::Engine ? rack_app : nil
end

def clean_path(path)
  path = path.gsub("(.:format)", "")
  path = path.squeeze("/")
  path = path.chomp("/") if path.length > 1
  path.empty? ? "/" : path
end

def constrained?(route)
  app = route.app
  app.respond_to?(:constraints) && app.constraints.any?
end

def core_controller?(controller)
  return false if controller.empty?
  @core_controllers ||= {}
  @core_controllers.fetch(controller) do
    @core_controllers[controller] = File.exist?(
      Rails.root.join("app", "controllers", "#{controller}_controller.rb"),
    )
  end
end

SAMPLE_CANDIDATES = %w[
  1 foo abc css css.map js map json html xml rss txt png svg en a-b
  0000000000000000000000000000000000000000 0123456789abcdef0123456789abcdef
].freeze

def sample_for(route, name, glob)
  req = route.requirements[name.to_sym]
  case req
  when String, Symbol
    req.to_s
  when Array
    req.first.to_s
  when Regexp
    anchored = Regexp.new("\\A(?:#{req.source})\\z", req.options)
    SAMPLE_CANDIDATES.find { |c| anchored.match?(c) } || "1"
  else
    glob ? "a" : "1"
  end
end

def sample_path(route, full_spec)
  path = full_spec.dup
  nil while path.gsub!(/\([^()]*\)/, "")
  path = path.gsub(/([:*])(\w+)/) { sample_for(route, $2, $1 == "*") }
  path.empty? ? "/" : path
end

def requirements_for(route)
  reqs = {}
  route.requirements.each do |key, value|
    next if %i[controller action].include?(key)
    reqs[key.to_s] = case value
    when Regexp then value.source
    when Array then value.map(&:to_s).join("|")
    else value.to_s
    end
  end
  app = route.app
  if app.respond_to?(:constraints) && app.constraints.any?
    reqs["constraint"] = app.constraints.map { |c| c.is_a?(Proc) ? "proc" : c.class.name }.join(",")
  end
  reqs.sort.to_h
end

def recognized_member(group)
  verb = group.first["verb"]
  return nil if verb == "ANY"
  group.each do |member|
    sample = sample_path(member[:route], member[:spec])
    result =
      begin
        Rails.application.routes.recognize_path(sample, method: verb.downcase.to_sym)
      rescue StandardError
        nil
      end
    next if !result
    hits = group.select { |r| r["controller"] == result[:controller].to_s && r["action"] == result[:action].to_s }
    return hits.first if hits.size >= 1 && hits.map { |h| h[:route] }.uniq.size == 1
  end
  nil
end

def verbs_for(route)
  verb = route.verb.to_s
  verb.empty? ? ["ANY"] : verb.split("|").map(&:upcase)
end

def walk(routes, prefix, engine_name, acc)
  routes.each do |route|
    next if route.respond_to?(:internal) && route.internal

    spec = route.path.spec.to_s
    full = clean_path(prefix + spec)
    next if full == "/rails" || full.start_with?("/rails/")

    if (engine = engine_class(route))
      walk(engine.routes.routes, full == "/" ? "" : full, engine.engine_name.to_s, acc)
      next
    end

    verbs_for(route).each do |verb|
      acc << {
        "verb" => verb,
        "path" => full,
        "controller" => route.defaults[:controller].to_s,
        "action" => route.defaults[:action].to_s,
        "engine" => engine_name,
        :constrained => constrained?(route),
        :route => route,
        :spec => prefix + spec,
      }
    end
  end
end

acc = []
walk(Rails.application.routes.routes, "", "", acc)

stats = Hash.new(0)
unique =
  acc
    .group_by { |r| [r["verb"], r["path"]] }
    .values
    .map do |group|
      primary =
        if group.size == 1
          group.first
        elsif (hit = recognized_member(group))
          stats[:recognized] += 1
          hit
        else
          stats[:fallback] += 1
          group.find { |r| !r[:constrained] } ||
            group.find { |r| core_controller?(r["controller"]) } || group.first
        end
      alternatives =
        (group - [primary])
          .map do |r|
            {
              "controller" => r["controller"],
              "action" => r["action"],
              "requirements" => requirements_for(r[:route]),
            }
          end
          .sort_by { |a| [a["controller"], a["action"], a["requirements"].to_a] }
      primary.except(:constrained, :route, :spec).merge("alternatives" => alternatives)
    end
sorted = unique.sort_by { |r| [r["path"], r["verb"]] }

File.write(out_path, JSON.pretty_generate(sorted) + "\n")
warn "dump_routes: #{sorted.size} entries from #{acc.size} routes; " \
       "#{stats[:recognized]} shared verb+path resolved by recognize_path, " \
       "#{stats[:fallback]} by fallback -> #{out_path}"
