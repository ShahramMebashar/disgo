# frozen_string_literal: true
# Emits every string literal passed as the first argument of PrettyText.cook(...) / cook(...)
# in the pretty_text specs as a JSON array of {source, raw}. Skipped (non-literal or
# interpolated) inputs are counted on stderr.
# Uses Prism (Ruby's default parser, successor of Ripper) because it exposes unescaped literal values.
require "json"
require "prism"

root = ENV.fetch("DISCOURSE_ROOT", "/var/www/discourse")
files = (["spec/lib/pretty_text_spec.rb"] + Dir.chdir(root) { Dir.glob("spec/lib/pretty_text/**/*_spec.rb").sort })
files = files.select { |f| File.exist?(File.join(root, f)) }

def literal(node)
  case node
  when Prism::StringNode
    node.unescaped
  when Prism::InterpolatedStringNode
    parts = node.parts.map { |p| literal(p) }
    parts.any?(&:nil?) ? nil : parts.join
  end
end

class Walker < Prism::Visitor
  attr_reader :found, :skipped

  def initialize(file)
    @file = file
    @found = []
    @skipped = 0
  end

  def visit_call_node(node)
    if node.name == :cook && node.arguments
      recv = node.receiver
      ok = recv.nil? || (recv.is_a?(Prism::ConstantReadNode) && recv.name == :PrettyText)
      if ok
        raw = literal(node.arguments.arguments.first)
        if raw.nil?
          @skipped += 1
        else
          @found << { "source" => "#{@file}:#{node.location.start_line}", "raw" => raw }
        end
      end
    end
    super
  end
end

out = []
skipped = 0
files.each do |f|
  w = Walker.new(f)
  w.visit(Prism.parse(File.read(File.join(root, f))).value)
  out.concat(w.found)
  skipped += w.skipped
end
warn "extract_cook_inputs: files=#{files.size} literals=#{out.size} skipped_interpolated=#{skipped}"
puts JSON.generate(out)
