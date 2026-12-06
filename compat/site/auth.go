// Derived from Discourse lib/discourse.rb (BUILTIN_AUTH), lib/auth/*_authenticator.rb, lib/auth/auth_provider.rb, lib/discourse_id.rb and app/serializers/auth_provider_serializer.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

package site

import (
	"strings"

	"app/domain/rbjson"
	"app/domain/settings"
)

// authProvider is one Auth::AuthProvider of Discourse::BUILTIN_AUTH. Every
// built-in authenticator is a ManagedAuthenticator (can connect and revoke).
type authProvider struct {
	name, enable string
	required     []string
	frameWidth   any
	frameHeight  any
	icon         any
	providerURL  func(*settings.Settings) string
}

func fixedURL(u string) func(*settings.Settings) string {
	return func(*settings.Settings) string { return u }
}

// builtinAuth is Discourse::BUILTIN_AUTH in order (lib/discourse.rb:608-631).
// Plugin auth providers (apple, amazon, microsoft, oauth2-basic, OIDC, ...)
// are not modelled (docs/parity/M1-followups.md).
var builtinAuth = []authProvider{
	{name: "discourse_id", enable: "enable_discourse_id", required: []string{"discourse_id_client_id", "discourse_id_client_secret"},
		icon: "fab-discourse", providerURL: func(s *settings.Settings) string {
			if u := strings.TrimSpace(s.String("discourse_id_provider_url")); u != "" {
				return s.String("discourse_id_provider_url")
			}
			return "https://id.discourse.com" // DiscourseId::DEFAULT_PROVIDER_URL
		}},
	{name: "facebook", enable: "enable_facebook_logins", required: []string{"facebook_app_id", "facebook_app_secret"},
		frameWidth: 580, frameHeight: 400, icon: "fab-facebook", providerURL: fixedURL("https://www.facebook.com")},
	{name: "google_oauth2", enable: "enable_google_oauth2_logins", required: []string{"google_oauth2_client_id", "google_oauth2_client_secret"},
		frameWidth: 850, frameHeight: 500, providerURL: fixedURL("https://accounts.google.com")},
	{name: "github", enable: "enable_github_logins", required: []string{"github_client_id", "github_client_secret"},
		icon: "fab-github", providerURL: fixedURL("https://github.com")},
	{name: "twitter", enable: "enable_twitter_logins", required: []string{"twitter_consumer_key", "twitter_consumer_secret"},
		icon: "fab-x-twitter", providerURL: fixedURL("https://x.com")},
	{name: "discord", enable: "enable_discord_logins", required: []string{"discord_client_id", "discord_secret"},
		icon: "fab-discord", providerURL: fixedURL("https://discord.com")},
	{name: "linkedin_oidc", enable: "enable_linkedin_oidc_logins", required: []string{"linkedin_oidc_client_id", "linkedin_oidc_client_secret"},
		icon: "fab-linkedin-in", providerURL: fixedURL("https://www.linkedin.com")},
}

// enabled is Auth::Authenticator#enabled?: the enable setting and every required setting present.
func (p authProvider) enabled(s *settings.Settings) bool {
	if !s.Bool(p.enable) {
		return false
	}
	for _, r := range p.required {
		if strings.TrimSpace(s.String(r)) == "" {
			return false
		}
	}
	return true
}

// authProviders is Discourse.enabled_auth_providers through AuthProviderSerializer.
func authProviders(s *settings.Settings) []any {
	out := []any{}
	for _, p := range builtinAuth {
		if !p.enabled(s) {
			continue
		}
		out = append(out, rbjson.Object{{Key: "can_connect", Val: true}, {Key: "can_revoke", Val: true},
			{Key: "custom_url", Val: nil}, {Key: "frame_height", Val: p.frameHeight}, {Key: "frame_width", Val: p.frameWidth},
			{Key: "icon_override", Val: p.icon}, {Key: "name", Val: p.name}, {Key: "pretty_name_override", Val: nil},
			{Key: "provider_url", Val: p.providerURL(s)}, {Key: "title_override", Val: nil}})
	}
	return out
}
