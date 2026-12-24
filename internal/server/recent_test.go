package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"homelibrary/internal/auth"
)

const day = 24 * time.Hour

// signedIn rewrites this browser's session in the store, as if its owner had signed in ago.
func (c *client) signedIn(ago time.Duration) {
	c.t.Helper()
	c.rewrite(func(ctx context.Context) {
		c.a.sessions.Put(ctx, "signed_in", time.Now().Add(-ago).Unix())
		c.a.sessions.SetDeadline(ctx, time.Now().Add(30*day))
	})
}

// signedInBefore rewrites the session as one from before sessions said when they were signed
// in, which ended half a year after.
func (c *client) signedInBefore(ago time.Duration) {
	c.t.Helper()
	c.rewrite(func(ctx context.Context) {
		c.a.sessions.Remove(ctx, "signed_in")
		c.a.sessions.SetDeadline(ctx, time.Now().Add(180*day-ago))
	})
}

func (c *client) rewrite(change func(ctx context.Context)) {
	c.t.Helper()
	ctx, err := c.a.sessions.Load(context.Background(), c.cookie)
	if err != nil {
		c.t.Fatal(err)
	}
	change(ctx)
	if _, _, err := c.a.sessions.Commit(ctx); err != nil {
		c.t.Fatal(err)
	}
}

func (c *client) role() string {
	c.t.Helper()
	return decode[struct{ Role string }](c.t, c.expect(http.MethodGet, "/api/v1/me", "", http.StatusOK)).Role
}

// A sign-in lasts 30 days from when it was made, whatever its session's own end says, and one
// from before the limit was 30 days is held to it too.
func TestSignInLasts30Days(t *testing.T) {
	a := newApp(t)
	fresh := owner(t, a)
	if left := lifetime(fresh.expect(http.MethodPost, "/api/v1/auth/setup", `{"code":"`+setupCode(t, a)+`"}`, http.StatusNoContent)); left > 30*day+time.Minute {
		t.Errorf("a new sign-in lasts %s", left)
	}
	for _, tc := range []struct {
		name string
		set  func(c *client)
		want string
	}{
		{"29 days old", func(c *client) { c.signedIn(29 * day) }, "owner"},
		{"30 days old", func(c *client) { c.signedIn(30 * day) }, "none"},
		{"29 days old, from before", func(c *client) { c.signedInBefore(29 * day) }, "owner"},
		{"31 days old, from before", func(c *client) { c.signedInBefore(31 * day) }, "none"},
	} {
		me := owner(t, a)
		tc.set(me)
		w := me.expect(http.MethodGet, "/api/v1/me", "", http.StatusOK)
		if got := decode[struct{ Role string }](t, w).Role; got != tc.want {
			t.Errorf("%s: signed in as %q, want %q", tc.name, got, tc.want)
		}
		if cleared := w.Header().Get("Clear-Site-Data") != ""; cleared != (tc.want == "none") {
			t.Errorf("%s: Clear-Site-Data %q", tc.name, w.Header().Get("Clear-Site-Data"))
		}
		// It stays over: nothing the browser does next brings it back.
		if got := me.role(); got != tc.want {
			t.Errorf("%s: then signed in as %q, want %q", tc.name, got, tc.want)
		}
	}
}

// Taking a setup code moves the owner's session to a fresh token without putting off its end.
func TestSetupCodeKeepsTheSignInsEnd(t *testing.T) {
	a := newApp(t)
	for _, set := range []func(c *client){
		func(c *client) { c.signedIn(20 * day) },
		func(c *client) { c.signedInBefore(20 * day) },
	} {
		me := owner(t, a)
		set(me)
		before, err := a.sessions.Load(context.Background(), me.cookie)
		if err != nil {
			t.Fatal(err)
		}
		ends := a.sessions.Deadline(before)
		w := me.expect(http.MethodPost, "/api/v1/auth/setup", `{"code":"`+setupCode(t, a)+`"}`, http.StatusNoContent)
		if off := time.Until(ends) - lifetime(w); off.Abs() > time.Minute {
			t.Errorf("taking a code moved the session's end by %s", off)
		}
		if got := me.role(); got != "owner" {
			t.Errorf("the owner who took a code is %s", got)
		}
	}
}

// A visitor's visit isn't a sign-in: it goes on while the link does.
func TestVisitLastsHalfAYear(t *testing.T) {
	a := newApp(t)
	_, token, err := auth.NewShare(context.Background(), a.db, "Mom", time.Time{}, scope("all", true, "none"))
	if err != nil {
		t.Fatal(err)
	}
	visitor := &client{t: t, a: a}
	if left := lifetime(visitor.expect(http.MethodGet, "/s/"+token, "", http.StatusSeeOther)); left < 179*day {
		t.Errorf("a visit lasts %s", left)
	}
}

// notRecent checks that w refuses the owner because their sign-in isn't recent, in the problem
// type the page knows it by.
func notRecent(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	var p struct {
		Type, Detail string
		Status       int
	}
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusForbidden || p.Status != w.Code || p.Type != auth.NotRecent || p.Detail == "" {
		t.Errorf("answered %d %s, want a 403 of type %s", w.Code, w.Body.String(), auth.NotRecent)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("the refusal's Content-Type is %q", ct)
	}
}

// A new way in, a passkey or a setup code, takes a sign-in from the last ten minutes. One from
// before sessions said when they were signed in counts as older, however new it is.
func TestNewWayInNeedsARecentSignIn(t *testing.T) {
	a := newApp(t)
	me := owner(t, a)
	me.signedIn(9 * time.Minute)
	me.expect(http.MethodPost, "/api/v1/passkeys/begin", "", http.StatusOK)
	me.expect(http.MethodPost, "/api/v1/passkeys", `{"credential":{"id":"x"}}`, http.StatusBadRequest)
	me.expect(http.MethodPost, "/api/v1/setup-codes", "", http.StatusOK)

	for _, set := range []func(c *client){
		func(c *client) { c.signedIn(11 * time.Minute) },
		func(c *client) { c.signedInBefore(time.Minute) },
	} {
		set(me)
		notRecent(t, me.do(http.MethodPost, "/api/v1/passkeys/begin", ""))
		notRecent(t, me.do(http.MethodPost, "/api/v1/passkeys", `{"credential":{"id":"x"}}`))
		notRecent(t, me.do(http.MethodPost, "/api/v1/setup-codes", ""))
		// Everything else is as it was: the owner is signed in, and reads their passkeys.
		me.expect(http.MethodGet, "/api/v1/passkeys", "", http.StatusOK)
	}
	(&client{t: t, a: a}).expect(http.MethodPost, "/api/v1/setup-codes", "", http.StatusUnauthorized)
}

// addPasskey runs both steps of making a passkey and returns it.
func (c *client) addPasskey() *authenticator {
	c.t.Helper()
	opts := decode[creation](c.t, c.expect(http.MethodPost, "/api/v1/passkeys/begin", "", http.StatusOK))
	key := newAuthenticator(c.t, "http://"+host)
	c.expect(http.MethodPost, "/api/v1/passkeys", `{"name":"Phone","credential":`+key.create(opts)+`}`, http.StatusCreated)
	return key
}

// signIn signs this browser in with the passkey.
func (c *client) signIn(key *authenticator) {
	c.t.Helper()
	opts := decode[options](c.t, c.expect(http.MethodPost, "/api/v1/auth/passkey/begin", "", http.StatusOK))
	c.expect(http.MethodPost, "/api/v1/auth/passkey/finish", `{"credential":`+key.get(opts.PublicKey.Challenge)+`}`, http.StatusOK)
}

// The first passkey, made with a setup code, signs its device in, and that sign-in is recent:
// it makes another passkey at once. Once it is older, confirming with the passkey makes it
// recent again, on a fresh token.
func TestConfirmingMakesASignInRecent(t *testing.T) {
	a := newApp(t)
	device := &client{t: t, a: a}
	device.expect(http.MethodPost, "/api/v1/auth/setup", `{"code":"`+setupCode(t, a)+`"}`, http.StatusNoContent)
	key := device.addPasskey()
	if got := device.role(); got != "owner" {
		t.Fatalf("the device that made a passkey is %s", got)
	}
	device.addPasskey()

	device.signedIn(time.Hour)
	notRecent(t, device.do(http.MethodPost, "/api/v1/passkeys/begin", ""))
	taken := &client{t: t, a: a, cookie: device.cookie} // a copy of the session, elsewhere
	device.signIn(key)
	device.addPasskey()
	device.expect(http.MethodPost, "/api/v1/setup-codes", "", http.StatusOK)
	if got := taken.role(); got != "none" {
		t.Errorf("the session from before confirming still signs in as %s", got)
	}
}

// The owner signed in a while ago may use a setup code in place of confirming: it makes the one
// passkey, which signs them in afresh, and nothing else.
func TestSetupCodeStandsInForARecentSignIn(t *testing.T) {
	a := newApp(t)
	me := owner(t, a)
	me.signedIn(time.Hour)
	me.expect(http.MethodPost, "/api/v1/auth/setup", `{"code":"`+setupCode(t, a)+`"}`, http.StatusNoContent)
	notRecent(t, me.do(http.MethodPost, "/api/v1/setup-codes", ""))
	me.addPasskey()
	me.expect(http.MethodPost, "/api/v1/setup-codes", "", http.StatusOK)
	me.signedIn(time.Hour)
	notRecent(t, me.do(http.MethodPost, "/api/v1/passkeys/begin", ""))
}
