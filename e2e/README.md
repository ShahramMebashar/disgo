# e2e

`make e2e` runs the Playwright suite against the reference (:9292) and Disgo (:8000, `-tags disgotest`).
Every spec must call `test.use({ fixture: '<name>' })`; the auto fixture resets the side's database and app state per test.

Known limit: the per-test reset drops and recreates `disgo_app` under a live Disgo. `/__test/reset` discards idle pooled connections
(max-idle toggled to 0 and restored), but a connection checked out during the drop could still be dead. M1 DB specs that
hold connections across a reset should restart Disgo or add a reconnect hook.
