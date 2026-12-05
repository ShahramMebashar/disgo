// Package domain is Disgo's own model and business logic (guardian, topics,
// posts, trust). It is pure Go: it must not import Laravel Go (go.laravel.com)
// or the compat or store layers. It models what Disgo is, not what Discourse's
// serializers return. This is enforced by tests/arch.
package domain
