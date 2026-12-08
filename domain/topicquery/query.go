// Package topicquery is Discourse's TopicQuery as anonymous topic lists need
// it: the public list options and their validators, the ordering, pinned
// paging and the top period choice. Building the SQL is the store's job.
//
// Derived from Discourse (GPLv2): lib/topic_query.rb, lib/topic_query_params.rb,
// app/controllers/list_controller.rb (best_period_for) and app/models/top_topic.rb.
package topicquery

import (
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// DefaultPerPage is TopicQuery::DEFAULT_PER_PAGE_COUNT.
const DefaultPerPage = 30

// pgMaxInt is TopicQuery::PG_MAX_INT.
const pgMaxInt = 2147483647

// InvalidParameters is Discourse::InvalidParameters: a 400 whose message
// names the offending parameter (or explains the period).
type InvalidParameters struct{ Message string }

func (e *InvalidParameters) Error() string { return "invalid parameters: " + e.Message }

// Param is one list option as the request gave it, for list URLs. Array
// values encode as key[]=v.
type Param struct {
	Key    string
	Value  string
	Values []string
}

// Options are the validated public list options of a request
// (build_topic_list_options). Unset numbers are 0; MinPosts and MaxPosts
// are nil when absent.
type Options struct {
	Page         int
	PerPage      int
	Before       int
	BumpedBefore int
	Order        string
	Ascending    string
	MinPosts     *int
	MaxPosts     *int
	Status       string
	// Search is the keyword search term; State the topic notification
	// state filter.
	Search          string
	State           string
	NoSubcategories bool
	// TopicIDs is param_to_integer_list(:topic_ids): nil when absent.
	TopicIDs []int64
	params   []Param
}

// Params are the options the request carried, in public_valid_options
// order, then topic_ids.
func (o Options) Params() []Param { return o.params }

var intRe = regexp.MustCompile(`\A-?[0-9]+\z`)

type validator func(v string, array bool) bool

func intIn(lo, hi int) validator {
	return func(v string, array bool) bool {
		if array || !intRe.MatchString(v) {
			return false
		}
		n, err := strconv.ParseInt(v, 10, 64)
		return err == nil && n >= int64(lo) && n <= int64(hi)
	}
}

func str(_ string, array bool) bool         { return !array }
func arrayOrString(string, bool) bool       { return true }
func trueOrFalse(v string, array bool) bool { return !array && (v == "true" || v == "false") }

// publicValidOptions is TopicQuery.public_valid_options with its validators.
func publicValidOptions(maxPage int) []struct {
	key   string
	valid validator
} {
	return []struct {
		key   string
		valid validator
	}{
		{"page", intIn(0, maxPage)}, {"per_page", intIn(1, 100)}, {"before", intIn(0, pgMaxInt)},
		{"bumped_before", intIn(0, pgMaxInt)}, {"topic_ids", arrayOrString}, {"category", str}, {"order", str},
		{"ascending", trueOrFalse}, {"min_posts", intIn(0, pgMaxInt)}, {"max_posts", intIn(0, pgMaxInt)},
		{"status", str}, {"filter", str}, {"state", str}, {"search", str}, {"q", str}, {"f", str}, {"subset", str},
		{"group_name", str}, {"tags", arrayOrString}, {"match_all_tags", trueOrFalse}, {"no_subcategories", trueOrFalse},
		{"no_tags", trueOrFalse}, {"exclude_tag", str},
	}
}

// ParseOptions is build_topic_list_options: every present, non-blank
// public option is validated (InvalidParameters names the first invalid
// one) and kept. maxPage is SiteSetting.max_topic_query_page_param.
// Rails reads key[] as an array and the last of repeated scalars.
func ParseOptions(q url.Values, maxPage int) (Options, error) {
	var o Options
	for _, opt := range publicValidOptions(maxPage) {
		if nestedHash(q, opt.key) {
			return Options{}, &InvalidParameters{Message: opt.key}
		}
		values, array := q[opt.key+"[]"]
		if !array {
			v, ok := q[opt.key]
			if !ok || len(v) == 0 || v[len(v)-1] == "" {
				continue
			}
			values = v[len(v)-1:]
		} else if len(values) == 0 {
			continue
		}
		if !opt.valid(values[0], array) {
			return Options{}, &InvalidParameters{Message: opt.key}
		}
		if opt.key == "topic_ids" {
			continue // param_to_integer_list below
		}
		p := Param{Key: opt.key, Value: values[0]}
		if array {
			p = Param{Key: opt.key, Values: values}
		}
		o.params = append(o.params, p)
		o.set(opt.key, values[0])
	}
	o.TopicIDs = integerList(q)
	if o.TopicIDs != nil {
		vals := make([]string, len(o.TopicIDs))
		for i, id := range o.TopicIDs {
			vals[i] = strconv.FormatInt(id, 10)
		}
		o.params = append(o.params, Param{Key: "topic_ids", Values: vals})
	}
	return o, nil
}

// nestedHash reports whether Rack parses key as a Hash: a key[sub]=v pair
// (key[]=v is an array). No validator accepts a Hash.
func nestedHash(q url.Values, key string) bool {
	for k := range q {
		if rest, ok := strings.CutPrefix(k, key+"["); ok && !strings.HasPrefix(rest, "]") {
			return true
		}
	}
	return false
}

func (o *Options) set(key, v string) {
	n, _ := strconv.Atoi(v)
	switch key {
	case "page":
		o.Page = n
	case "per_page":
		o.PerPage = n
	case "before":
		o.Before = n
	case "bumped_before":
		o.BumpedBefore = n
	case "order":
		o.Order = v
	case "ascending":
		o.Ascending = v
	case "min_posts":
		o.MinPosts = &n
	case "max_posts":
		o.MaxPosts = &n
	case "status":
		o.Status = v
	case "search":
		o.Search = v
	case "state":
		o.State = v
	case "no_subcategories":
		o.NoSubcategories = v == "true"
	}
}

// integerList is param_to_integer_list(:topic_ids): a comma-separated
// string or an array, each value through String#to_i.
func integerList(q url.Values) []int64 {
	values, array := q["topic_ids[]"]
	if !array {
		v, ok := q["topic_ids"]
		if !ok || len(v) == 0 {
			return nil
		}
		values = strings.Split(v[len(v)-1], ",")
		if v[len(v)-1] == "" {
			values = nil
		}
	}
	out := make([]int64, 0, len(values))
	for _, s := range values {
		out = append(out, ToI(s))
	}
	return out
}

var leadingIntRe = regexp.MustCompile(`^\s*[-+]?[0-9]+`)

// ToI is String#to_i: the leading integer, else 0.
func ToI(s string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(leadingIntRe.FindString(s)), 10, 64)
	return n
}

// ValidSearchTerm is Topic::KeywordSearch.valid_term?: a present term of
// at least min characters.
func ValidSearchTerm(term string, min int) bool {
	return strings.TrimSpace(term) != "" && utf8.RuneCountInString(term) >= min
}

// TSQueryTerm is Search.set_tsquery_weight_filter with prefix matching:
// the term quoted for TO_TSQUERY (escape_string doubles quotes, then
// backslashes are doubled) and marked as a prefix.
func TSQueryTerm(term string) string {
	term = strings.ReplaceAll(strings.ReplaceAll(term, "'", "''"), `\`, `\\`)
	return "'" + term + "':*"
}

// QueryString is Hash#to_query: each pair form-encoded (arrays as
// key[]=v), the encoded pairs sorted as strings.
func QueryString(params []Param) string {
	var parts []string
	for _, p := range params {
		if p.Values != nil {
			for _, v := range p.Values {
				parts = append(parts, url.QueryEscape(p.Key+"[]")+"="+url.QueryEscape(v))
			}
			continue
		}
		parts = append(parts, url.QueryEscape(p.Key)+"="+url.QueryEscape(p.Value))
	}
	sort.Strings(parts)
	return strings.Join(parts, "&")
}

// tsConfigs is Search.ts_config's language to text search configuration.
var tsConfigs = map[string]string{"da": "danish", "nl": "dutch", "en": "english", "fi": "finnish", "fr": "french",
	"de": "german", "hu": "hungarian", "it": "italian", "nb": "norwegian", "pt": "portuguese", "ro": "romanian",
	"ru": "russian", "es": "spanish", "sv": "swedish", "tr": "turkish"}

// TSConfig is Search.ts_config: the text search configuration for a
// locale ("simple" for locales without a stemmer).
func TSConfig(locale string) string {
	lang, _, _ := strings.Cut(locale, "_")
	if c, ok := tsConfigs[lang]; ok {
		return c
	}
	return "simple"
}
