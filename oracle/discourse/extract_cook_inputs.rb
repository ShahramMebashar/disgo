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

NOT_LITERAL = Object.new

def value(node)
  case node
  when Prism::StringNode, Prism::InterpolatedStringNode
    literal(node) || NOT_LITERAL
  when Prism::SymbolNode
    node.unescaped
  when Prism::IntegerNode, Prism::FloatNode
    node.value
  when Prism::TrueNode
    true
  when Prism::FalseNode
    false
  when Prism::NilNode
    nil
  when Prism::ArrayNode
    vals = node.elements.map { |e| value(e) }
    vals.any? { |v| v.equal?(NOT_LITERAL) } ? NOT_LITERAL : vals
  else
    NOT_LITERAL
  end
end

# Returns a Hash of literal opts or nil when the opts argument is not a literal hash.
def opts_of(args)
  return {} if args.empty?
  return nil if args.size > 1
  h = args.first
  return nil unless h.is_a?(Prism::KeywordHashNode) || h.is_a?(Prism::HashNode)
  opts = {}
  h.elements.each do |e|
    return nil unless e.is_a?(Prism::AssocNode) && e.key.is_a?(Prism::SymbolNode)
    return :fixture_ids if %w[user_id topic_id].include?(e.key.unescaped)
    v = value(e.value)
    return nil if v.equal?(NOT_LITERAL)
    opts[e.key.unescaped] = v
  end
  opts
end

class Walker < Prism::Visitor
  attr_reader :found, :skips

  def initialize(file)
    @file = file
    @found = []
    @skips = Hash.new(0)
  end

  def visit_call_node(node)
    if node.name == :cook && node.arguments
      recv = node.receiver
      ok = recv.nil? || (recv.is_a?(Prism::ConstantReadNode) && recv.name == :PrettyText)
      handle(node) if ok
    end
    super
  end

  def handle(node)
    args = node.arguments.arguments
    first = args.first
    if first.is_a?(Prism::SplatNode)
      return @skips["first_arg_splat"] += 1
    end
    raw = literal(first)
    if raw.nil?
      return @skips[first.is_a?(Prism::InterpolatedStringNode) ? "first_arg_interpolated" : "first_arg_non_literal"] += 1
    end
    opts = opts_of(args.drop(1))
    return @skips["opts_requires_fixture_ids"] += 1 if opts == :fixture_ids
    return @skips["opts_non_literal"] += 1 if opts.nil?
    @found << { "source" => "#{@file}:#{node.location.start_line}", "raw" => raw, "opts" => opts }
  end
end

out = []
skips = Hash.new(0)
files.each do |f|
  w = Walker.new(f)
  w.visit(Prism.parse(File.read(File.join(root, f))).value)
  out.concat(w.found)
  w.skips.each { |k, v| skips[k] += v }
end
warn "extract_cook_inputs: files=#{files.size} literals=#{out.size} skipped=#{skips.values.sum} " + JSON.generate(skips.sort.to_h)
puts JSON.generate(out)
