# frozen_string_literal: true

# Dumps every Rails route (main app plus mounted engines) as JSON for the
# Disgo parity inventory. Run with: bin/rails runner /disgo/dump_routes.rb OUT
# Each entry: {"verb","path","controller","action","engine"}; "(.:format)" is
# stripped, internal /rails/* routes are skipped. Duplicates (same verb+path)
# keep, in order of preference: the first route without request constraints
# (e.g. the blog plugin's host/path-gated routes lose to core's), else the
# first constrained route served by a core controller (app/controllers), else
# the first in precedence order.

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
      }
    end
  end
end

acc = []
walk(Rails.application.routes.routes, "", "", acc)

unique =
  acc
    .group_by { |r| [r["verb"], r["path"]] }
    .values
    .map do |group|
      group.find { |r| !r[:constrained] } || group.find { |r| core_controller?(r["controller"]) } ||
        group.first
    end
    .map { |r| r.except(:constrained) }
sorted = unique.sort_by { |r| [r["path"], r["verb"]] }

File.write(out_path, JSON.pretty_generate(sorted) + "\n")
warn "dump_routes: #{sorted.size} routes (#{acc.size - unique.size} duplicates dropped) -> #{out_path}"
