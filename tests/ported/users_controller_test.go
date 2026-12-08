package ported_test

import (
	"strings"
	"testing"
)

// spec/requests/users_controller_spec.rb, the anonymous examples of #show
// and #summary (the M1 actions). Every other describe is a logged-in or
// non-M1 action.

// usersForum is the spec's fab!s that the anonymous examples read: user,
// user1 (someusername), another_user, admin, moderator, an inactive user.
func usersForum(t *testing.T) (f *forum, user, user1, another int64) {
	f = newForum(t)
	user = f.user("user", userOpts{})
	user1 = f.user("someusername", userOpts{})
	another = f.user("another_user", userOpts{})
	f.user("moderator", userOpts{moderator: true})
	f.user("inactive_user", userOpts{inactive: true})
	f.setting("hide_email_address_taken", "false")
	return f, user, user1, another
}

func userJSON(t *testing.T, f *forum, path string) map[string]any {
	t.Helper()
	r := f.getJSON(path).AssertOK().AssertHeader("X-Robots-Tag", "noindex")
	u, _ := decode(t, r)["user"].(map[string]any)
	return u
}

// "returns success" (anon, the system user)
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowAnonReturnsSuccess(t *testing.T) {
	f, _, _, _ := usersForum(t)
	f.exec(`insert into user_options (user_id) values (-1)`)
	f.exec(`insert into user_stats (user_id, new_since) values (-1, now())`)
	f.exec(`insert into user_profiles (user_id, views) values (-1, 0)`)
	u := userJSON(t, f, "/u/system.json")
	if u["username"] != "system" || u["profile_hidden"] == true || u["trust_level"] == nil {
		t.Fatalf("username %v, profile_hidden %v, trust_level %v", u["username"], u["profile_hidden"], u["trust_level"])
	}
}

// "returns a hidden profile"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowAnonReturnsAHiddenProfile(t *testing.T) {
	f, _, _, _ := usersForum(t)
	f.exec(`insert into user_options (user_id, hide_profile) values (-1, true)`)
	f.exec(`insert into user_stats (user_id, new_since) values (-1, now())`)
	f.exec(`insert into user_profiles (user_id, views) values (-1, 0)`)
	u := userJSON(t, f, "/u/system.json")
	if u["username"] != "system" || u["profile_hidden"] != true || u["trust_level"] != nil {
		t.Fatalf("username %v, profile_hidden %v, trust_level %v", u["username"], u["profile_hidden"], u["trust_level"])
	}
}

// "returns 403 to anonymous users when profiles are hidden"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowAnonForbiddenWhenProfilesAreHidden(t *testing.T) {
	f, _, _, _ := usersForum(t)
	f.setting("hide_user_profiles_from_public", "true")
	f.getJSON("/u/user.json").AssertStatus(403).AssertHeader("X-Robots-Tag", "noindex")
	t.Run("messages.json", func(t *testing.T) {
		t.Skip("the /u/:username/messages tab is not an M1 route (M1-followups Profile gaps)")
	})
}

// "returns 403 to crawlers when profiles are hidden"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowCrawlerForbiddenWhenProfilesAreHidden(t *testing.T) {
	f, _, _, _ := usersForum(t)
	f.setting("hide_user_profiles_from_public", "true")
	r := f.crawler("/u/user").AssertStatus(403).AssertHeader("X-Robots-Tag", "noindex")
	if !strings.Contains(r.Body, `<body class="crawler`) {
		t.Fatal("no body.crawler")
	}
}

// "does not leak retained custom avatar and gravatar images to anonymous viewers"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowDoesNotLeakRetainedAvatars(t *testing.T) {
	f, _, _, another := usersForum(t)
	f.exec(`update user_stats set post_count = 1 where user_id = ?`, another)
	f.exec(`insert into uploads (id, user_id, original_filename, filesize, url, sha1, extension, created_at, updated_at) values
		(201, ?, 'a.png', 10, '/uploads/default/original/1X/a.png', 'a1', 'png', now(), now()),
		(202, ?, 'b.png', 10, '/uploads/default/original/1X/b.png', 'b1', 'png', now(), now())`, another, another)
	f.exec(`insert into user_avatars (user_id, custom_upload_id, gravatar_upload_id, created_at, updated_at) values (?, 201, 202, now(), now())`, another)
	u := userJSON(t, f, "/u/another_user.json")
	for _, k := range []string{"custom_avatar_upload_id", "custom_avatar_template", "gravatar_avatar_upload_id", "gravatar_avatar_template"} {
		if _, ok := u[k]; ok {
			t.Errorf("user has %s", k)
		}
	}
}

func profileViews(t *testing.T, f *forum, user int64) int64 {
	t.Helper()
	n, err := selectOne[int64](f, `select count(*) from user_profile_views where user_profile_id = ?`, user)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// "tracks an anonymous profile view"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowTracksAnAnonymousProfileView(t *testing.T) {
	f, _, _, another := usersForum(t)
	f.browser("/")
	f.getJSON("/u/another_user.json").AssertOK()
	if n := profileViews(t, f, another); n != 1 {
		t.Fatalf("%d profile views, want 1 (anonymous)", n)
	}
	if n, _ := selectOne[int64](f, `select count(*) from user_profile_views where user_profile_id = ? and user_id is null`, another); n != 1 {
		t.Fatal("the view is not anonymous")
	}
}

// "skips tracking"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowSkipsTracking(t *testing.T) {
	f, user, _, _ := usersForum(t)
	f.getJSON("/u/user.json?skip_track_visit=true").AssertOK()
	if n := profileViews(t, f, user); n != 0 {
		t.Fatalf("%d profile views, want 0", n)
	}
}

// The "when logged in" context: returns success, avatar metadata, not
// found and inactive users, show_inactive_accounts, invalid access,
// profile views, external ids, include_post_count_for.
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowLoggedIn(t *testing.T) {
	t.Skip(loggedIn + " (22 examples)")
}

// "returns the user"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowReturnsTheUserPage(t *testing.T) {
	f, _, _, _ := usersForum(t)
	if body := f.browser("/u/someusername").AssertOK().Body; !strings.Contains(body, "someusername") {
		t.Fatal("the page does not name the user")
	}
}

// "does not return a private user profile"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowDoesNotReturnAPrivateProfile(t *testing.T) {
	f, _, user1, _ := usersForum(t)
	f.exec(`update user_profiles set bio_raw = 'Hello world!', bio_cooked = '<p>Hello world!</p>' where user_id = ?`, user1)
	f.exec(`update user_options set hide_profile = true where user_id = ?`, user1)
	if body := f.browser("/u/someusername").AssertOK().Body; strings.Contains(body, "Hello world!") {
		t.Fatal("the hidden bio is in the page")
	}
}

// "when username contains a period": "returns the user"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowUsernameWithAPeriod(t *testing.T) {
	f, _, user1, _ := usersForum(t)
	f.exec(`update users set username = 'test.test', username_lower = 'test.test' where id = ?`, user1)
	if body := f.browser("/u/test.test").AssertOK().Body; !strings.Contains(body, "test.test") {
		t.Fatal("the page does not name the user")
	}
}

// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_ShowAuthTokenIPVisibility(t *testing.T) {
	t.Skip(loggedIn + " (3 examples)")
}

// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_AnonymousAccountPenaltyPrivacy(t *testing.T) {
	t.Skip("anonymous posting shadows and /user-cards.json: M2 (accounts); its final step signs in")
}

// summaryForum is the #summary before block: post_count 1 for user,
// user1 and user_deferred.
func summaryForum(t *testing.T) (f *forum, user, user1, deferred int64) {
	f, user, user1, _ = usersForum(t)
	deferred = f.user("user_deferred", userOpts{})
	f.exec(`update user_stats set post_count = 1 where user_id in (?, ?, ?)`, user, user1, deferred)
	return f, user, user1, deferred
}

func summaryJSON(t *testing.T, f *forum, username string) map[string]any {
	t.Helper()
	return decode(t, f.getJSON("/u/"+username+"/summary.json").AssertOK())
}

// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_SummaryCachesPerTranslationPreference(t *testing.T) {
	t.Skip("content localization: M1-followups (Content localization)")
}

// "generates summary info"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_SummaryGeneratesSummaryInfo(t *testing.T) {
	f, user, _, _ := summaryForum(t)
	f.topic(topicOpts{user: user}) // create_post: a topic and its first post
	f.exec(`update user_stats set topic_count = 1, post_count = 1 where user_id = ?`, user)
	r := f.getJSON("/u/user/summary.json").AssertOK().AssertHeader("X-Robots-Tag", "noindex")
	s := dig(decode(t, r), "user_summary")
	if dig(s, "topic_count") != float64(1) || dig(s, "post_count") != float64(1) {
		t.Fatalf("topic_count %v, post_count %v", dig(s, "topic_count"), dig(s, "post_count"))
	}
}

// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_SummaryOmitsLinksOfHiddenPosts(t *testing.T) {
	t.Skip(loggedIn)
}

// "returns 403 for anonymous users" (hide_user_profiles_from_public)
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_SummaryForbiddenWhenProfilesAreHidden(t *testing.T) {
	f, _, _, _ := summaryForum(t)
	f.setting("hide_user_profiles_from_public", "true")
	f.getJSON("/u/user/summary.json").AssertStatus(403)
	t.Run("returns 200 for logged in users", func(t *testing.T) { t.Skip(loggedIn) })
}

// "when `hide_profile` user option is checked"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_SummaryHiddenProfile(t *testing.T) {
	f, _, user1, _ := summaryForum(t)
	f.exec(`update user_options set hide_profile = true where user_id = ?`, user1)
	f.getJSON("/u/someusername/summary.json").AssertStatus(404)
	f.setting("allow_users_to_hide_profile", "false")
	f.getJSON("/u/someusername/summary.json").AssertOK()
}

// likePost is create_and_like_post: likee's topic, liked by liker
// (the like and was_liked user actions).
func likePost(f *forum, likee, liker int64) {
	topic := f.topic(topicOpts{user: likee})
	post := firstPost(f, topic)
	f.exec(`insert into post_actions (post_id, user_id, post_action_type_id, created_at, updated_at) values (?, ?, 2, now(), now())`, post, liker)
	f.exec(`update posts set like_count = 1 where id = ?`, post)
	f.exec(`insert into user_actions (action_type, user_id, target_topic_id, target_post_id, acting_user_id, created_at, updated_at) values
		(1, ?, ?, ?, ?, now(), now()), (2, ?, ?, ?, ?, now(), now())`, liker, topic, post, liker, likee, topic, post, liker)
}

// "returns data for automatic groups flair"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_SummaryFlairOfAutomaticGroups(t *testing.T) {
	f, _, _, deferred := summaryForum(t)
	liker := f.user("liker", userOpts{admin: true, moderator: true, trustLevel: 1})
	f.exec(`update users set trust_level = 1 where id = ?`, liker)
	likePost(f, deferred, liker)
	u := dig(summaryJSON(t, f, "user_deferred"), "user_summary", "most_liked_by_users", 0)
	if dig(u, "admin") != true || dig(u, "moderator") != true || dig(u, "trust_level") != float64(1) {
		t.Fatalf("most_liked_by_users[0] = %v", u)
	}
}

// "returns data for flair when an icon is used"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_SummaryFlairIcon(t *testing.T) {
	f, _, _, deferred := summaryForum(t)
	g := f.group("Groupie")
	f.exec(`update groups set flair_bg_color = '111111', flair_color = '999999', flair_icon = 'icon' where id = ?`, g)
	liker := f.user("liker", userOpts{})
	f.exec(`update users set flair_group_id = ? where id = ?`, g, liker)
	f.exec(`insert into group_users (group_id, user_id, created_at, updated_at) values (?, ?, now(), now())`, g, liker)
	likePost(f, deferred, liker)
	u := dig(summaryJSON(t, f, "user_deferred"), "user_summary", "most_liked_by_users", 0)
	for k, v := range map[string]any{"flair_name": "Groupie", "flair_url": "icon", "flair_bg_color": "111111", "flair_color": "999999"} {
		if got := dig(u, k); got != v {
			t.Errorf("%s = %v, want %v", k, got, v)
		}
	}
}

// "returns data for flair when an image is used"
//
// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_SummaryFlairImage(t *testing.T) {
	f, _, _, deferred := summaryForum(t)
	f.exec(`insert into uploads (id, user_id, original_filename, filesize, url, sha1, extension, created_at, updated_at)
		values (301, -1, 'flair.png', 10, '/uploads/default/original/1X/flair.png', 'f1', 'png', now(), now())`)
	g := f.group("Groupie")
	f.exec(`update groups set flair_bg_color = '111111', flair_upload_id = 301 where id = ?`, g)
	liker := f.user("liker", userOpts{})
	f.exec(`update users set flair_group_id = ? where id = ?`, g, liker)
	f.exec(`insert into group_users (group_id, user_id, created_at, updated_at) values (?, ?, now(), now())`, g, liker)
	likePost(f, deferred, liker)
	u := dig(summaryJSON(t, f, "user_deferred"), "user_summary", "most_liked_by_users", 0)
	for k, v := range map[string]any{"flair_name": "Groupie", "flair_url": "/uploads/default/original/1X/flair.png", "flair_bg_color": "111111"} {
		if got := dig(u, k); got != v {
			t.Errorf("%s = %v, want %v", k, got, v)
		}
	}
}

// parity:spec:spec/requests/users_controller_spec.rb
func TestUsersController_SummaryLocalizedTopicTitles(t *testing.T) {
	t.Skip("content localization: M1-followups (Content localization)")
}
