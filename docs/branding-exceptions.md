# Branding exceptions

No user-facing Discourse name, logos or default copy ship in Disgo. These identifiers must stay because the wire protocol needs them.

| Identifier | Why it must stay | Spec ref |
|---|---|---|
| `X-Discourse-*` headers | Existing clients, bots and integrations depend on them | §4 |
| `Discourse` JS globals | The Ember frontend and plugins read them | §4 |
| `/session/sso*` routes | DiscourseConnect SSO is a guaranteed contract | §4 |
