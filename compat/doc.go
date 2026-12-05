// Package compat is the Discourse wire contract: routes, serializers
// (presenters), preload, MessageBus, CSRF/_t, public API and DiscourseConnect.
// It translates domain objects into Discourse JSON and may import domain and
// store. Domain must never import compat.
package compat
