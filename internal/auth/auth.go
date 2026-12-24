// Package auth signs the owner in with passkeys and keeps the session. The site answers on
// more than one name, and a passkey belongs to the name it was made on, so every ceremony
// takes its relying party from the name the request came on.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/danielgtaylor/huma/v2"

	"homelibrary/internal/catalog"
	"homelibrary/internal/db"
)

const (
	sessionUser    = "user_id"
	sessionPasskey = "passkey"    // the credential the owner signed in with: removing it signs them out
	sessionSetup   = "setup_user" // a setup code was redeemed: the next passkey made signs in
	// sessionSetupUntil is when a redeemed code's leave to make a passkey ends, in Unix
	// seconds: the session's own deadline moves with every sign-in begun, so it can't be that.
	sessionSetupUntil = "setup_until"
	// sessionSignedIn is when the owner signed in, in Unix seconds: how long the sign-in has
	// left and whether it is recent are both told from it.
	sessionSignedIn = "signed_in"

	// devPasskey stands for a passkey in a dev-session's sign-in, honored only while every
	// origin the server answers on is this machine.
	devPasskey = "development"

	// unfinished is how long a session lasts that is only part way into signing in: a sign-in
	// begun, or a setup code taken. Signing in gives it the whole lifetime.
	unfinished = 10 * time.Minute

	// lifetime is how long a sign-in lasts, however much it is used.
	lifetime = 30 * 24 * time.Hour

	// lifetimeBefore is how long one lasted while sessions didn't yet say when they were signed
	// in: such a session's own end is that long after its sign-in. None is left half a year
	// after the release that brought sessionSignedIn, and this can go then.
	lifetimeBefore = 180 * 24 * time.Hour

	// recent is how long after signing in the owner may make another way in, a passkey or a
	// setup code, without confirming with their passkey again.
	recent = 10 * time.Minute
)

// NewSessionManager keeps sessions in the database (sessionStore; RunSessionPruner lets the
// ended ones go). A sign-in lasts 30 days, used or not: signing in again is a fingerprint, and
// a session someone else got hold of is worth no more than that. Tokens are kept hashed, so a
// copy of the database (a backup) signs no one in.
func NewSessionManager(write, read *sql.DB, secure bool) *scs.SessionManager {
	sm := scs.New()
	sm.Store = sessionStore{read: read, write: write}
	sm.HashTokenInStore = true
	sm.Lifetime = lifetime
	// Over HTTPS the cookie takes the __Host- name, which a browser keeps from any other
	// site's setting it, as another app on the same parent domain could otherwise.
	sm.Cookie.Name = "hl_session"
	if secure {
		sm.Cookie.Name = "__Host-hl_session"
	}
	sm.Cookie.HttpOnly = true
	sm.Cookie.Secure = secure
	sm.Cookie.SameSite = http.SameSiteLaxMode
	sm.Cookie.Persist = true
	return sm
}

// Principal is who a request is from: the owner, or a visitor who came by a share link.
type Principal struct {
	UserID  int64          // the owner; 0 for a visitor
	ShareID int64          // the link a visitor came by; 0 for the owner
	Name    string         // the owner's name, whoever is asking
	Scope   *catalog.Scope // what a visitor's link shows; nil for the owner, who sees everything
}

// Owner reports whether the request is the owner's own.
func (p Principal) Owner() bool { return p.UserID > 0 }

type principalKey struct{}

// FromContext returns who the request is from, if anyone.
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// Resolve puts who the request is from in its context: the signed-in owner, while the
// sign-in lasts and the passkey they signed in with is still theirs, or a visitor whose share
// link is still running. A sign-in over, a passkey removed, or a link removed or ended is
// forgotten by the session. local says every origin is this machine, where a dev-session's
// sign-in counts.
func Resolve(sm *scs.SessionManager, read *sql.DB, local bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		q := db.New(read)
		if sm.GetInt64(ctx, sessionUser) > 0 {
			u, err := signedIn(ctx, q, sm, local)
			switch {
			case err == nil:
				r = r.WithContext(context.WithValue(ctx, principalKey{}, Principal{UserID: u.ID, Name: u.Name}))
			case errors.Is(err, errSignedOut):
				sm.Remove(ctx, sessionUser)
				sm.Remove(ctx, sessionPasskey)
				sm.Remove(ctx, sessionSignedIn)
				w.Header().Set("Clear-Site-Data", ClearCache)
			}
			// Any other error is a read that failed (the request given up by the browser, the
			// database busy): it proves nothing, so the session stays as it is, and only this
			// request goes unanswered as the owner's.
		} else if h := sm.GetString(ctx, sessionShare); h != "" {
			// The link is known by its token's hash, which no later link can share; a link's
			// number is used again once the newest is removed. What it shows is read with it,
			// so a change holds from the visitor's next request; a link whose choices cannot
			// be read lets no one in.
			share, err := q.ShareByToken(ctx, db.ShareByTokenParams{TokenHash: h, Now: stamp(time.Now())})
			if errors.Is(err, sql.ErrNoRows) {
				sm.Remove(ctx, sessionShare)
				w.Header().Set("Clear-Site-Data", ClearCache)
			} else if err == nil {
				if scope, err := scopeOf(ctx, q, share); err == nil {
					name := ""
					if u, err := q.GetFirstUser(ctx); err == nil {
						name = u.Name
					}
					r = r.WithContext(context.WithValue(ctx, principalKey{}, Principal{ShareID: share.ID, Name: name, Scope: &scope}))
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// ClearCache is the Clear-Site-Data a browser is sent when its sign-in ends (signed out, its
// passkey removed, its share link ended or gone): the lists it kept go with it.
const ClearCache = `"cache"`

// RequireOwner is operation middleware for everything a visitor may not do, which is all but
// reading the catalog.
func RequireOwner(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		p, ok := FromContext(ctx.Context())
		switch {
		case !ok:
			huma.WriteErr(api, ctx, http.StatusUnauthorized, "sign in to continue")
		case !p.Owner():
			huma.WriteErr(api, ctx, http.StatusForbidden, "a shared view is read-only")
		default:
			next(ctx)
		}
	}
}

// RequireReader is operation middleware for reading the catalog: the owner, or a visitor.
func RequireReader(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if _, ok := FromContext(ctx.Context()); !ok {
			huma.WriteErr(api, ctx, http.StatusUnauthorized, "sign in, or open the link you were given")
			return
		}
		next(ctx)
	}
}

// signedInAt is when the session's owner signed in. A session from before that was kept says
// it by its own end, which is lifetimeBefore after it.
func signedInAt(ctx context.Context, sm *scs.SessionManager) time.Time {
	if at := sm.GetInt64(ctx, sessionSignedIn); at > 0 {
		return time.Unix(at, 0)
	}
	return sm.Deadline(ctx).Add(-lifetimeBefore)
}

// signedInRecently reports whether the request is the owner's and they signed in within the
// last ten minutes, as the session keeps it: one that doesn't say when is not recent.
func signedInRecently(ctx context.Context, sm *scs.SessionManager) bool {
	p, ok := FromContext(ctx)
	at := sm.GetInt64(ctx, sessionSignedIn)
	return ok && p.Owner() && at > 0 && time.Since(time.Unix(at, 0)) < recent
}

// NotRecent is the type of the problem that refuses the owner a new way in, a passkey or a
// setup code, because their sign-in isn't from the last ten minutes. A page that knows it asks
// for the passkey and tries again.
const NotRecent = "tag:books.jamescwill.com,2026:sign-in-not-recent"

// refuseNotRecent answers a [NotRecent] problem, which huma.WriteErr can't name.
func refuseNotRecent(api huma.API, ctx huma.Context) {
	ctx.SetHeader("Content-Type", "application/problem+json")
	ctx.SetStatus(http.StatusForbidden)
	// The status is sent, so all a failure to write means is a caller who has gone.
	_ = api.Marshal(ctx.BodyWriter(), "application/json", &huma.ErrorModel{
		Type:   NotRecent,
		Title:  "Sign-in not recent",
		Status: http.StatusForbidden,
		Detail: "You signed in more than ten minutes ago. Confirm it's you with your passkey, then try again.",
	})
}

// RequireRecentSignIn is operation middleware for what gives someone a way in, after
// RequireOwner: a session taken from the owner must not be able to add its own.
func RequireRecentSignIn(api huma.API, sm *scs.SessionManager) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if !signedInRecently(ctx.Context(), sm) {
			refuseNotRecent(api, ctx)
			return
		}
		next(ctx)
	}
}

// Registrant is who may make a passkey now: the owner, signed in within the last ten minutes,
// or a device that redeemed a setup code in them; 0 for anyone else.
func Registrant(ctx context.Context, sm *scs.SessionManager) int64 {
	if signedInRecently(ctx, sm) {
		p, _ := FromContext(ctx)
		return p.UserID
	}
	if sm.GetInt64(ctx, sessionSetupUntil) < time.Now().Unix() {
		return 0
	}
	return sm.GetInt64(ctx, sessionSetup)
}

// RequireRegistrant is operation middleware for making a passkey, which only a [Registrant]
// may do. The owner signed in longer ago is asked to confirm it's them, and a visitor by a
// share link without a code is refused as read-only, so the page either is on is not taken
// for signed out.
func RequireRegistrant(api huma.API, sm *scs.SessionManager) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if Registrant(ctx.Context(), sm) > 0 {
			next(ctx)
			return
		}
		p, ok := FromContext(ctx.Context())
		switch {
		case !ok:
			huma.WriteErr(api, ctx, http.StatusUnauthorized, "sign in, or take a setup code, first")
		case p.Owner():
			refuseNotRecent(api, ctx)
		default:
			huma.WriteErr(api, ctx, http.StatusForbidden, "a shared view is read-only")
		}
	}
}

// SignIn starts a session for the user, on a fresh token so a token from before the sign-in
// is worth nothing after it, and the whole lifetime. A visitor's link is set aside: the owner
// is the owner. The passkey used is kept, so removing it signs this device out, and the time,
// which says how long the sign-in lasts and whether it is recent.
func SignIn(ctx context.Context, sm *scs.SessionManager, userID int64, credentialID string) error {
	if err := sm.RenewToken(ctx); err != nil {
		return err
	}
	sm.Remove(ctx, sessionSetup)
	sm.Remove(ctx, sessionSetupUntil)
	sm.Remove(ctx, sessionShare)
	sm.Put(ctx, sessionUser, userID)
	sm.Put(ctx, sessionPasskey, credentialID)
	sm.Put(ctx, sessionSignedIn, time.Now().Unix())
	return nil
}

// errSignedOut is a session's sign-in that no longer holds: it is over, or its user, or the
// passkey they signed in with, is gone.
var errSignedOut = errors.New("signed out")

// signedIn is the session's user, while their sign-in lasts and the passkey they signed in with
// is still theirs: errSignedOut when it is over or either is gone, any other error when that
// cannot be read now. A dev-session's sign-in holds only while every origin is this machine.
func signedIn(ctx context.Context, q *db.Queries, sm *scs.SessionManager, local bool) (*db.User, error) {
	id, cred := sm.GetInt64(ctx, sessionUser), sm.GetString(ctx, sessionPasskey)
	switch {
	case time.Since(signedInAt(ctx, sm)) >= lifetime:
		return nil, errSignedOut
	case cred == devPasskey && local:
	case cred == "" || cred == devPasskey:
		return nil, errSignedOut
	default:
		n, err := q.CountUserPasskey(ctx, db.CountUserPasskeyParams{UserID: id, CredentialID: cred})
		if err != nil {
			return nil, fmt.Errorf("passkey: %w", err)
		}
		if n == 0 {
			return nil, errSignedOut
		}
	}
	u, err := q.GetUser(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errSignedOut
	}
	return u, err
}

// NewSessionToken signs the user in without a browser and returns the cookie's value. The
// command that uses it refuses to run anywhere but a development machine.
func NewSessionToken(ctx context.Context, sm *scs.SessionManager, userID int64) (string, error) {
	ctx, err := sm.Load(ctx, "")
	if err != nil {
		return "", err
	}
	sm.Put(ctx, sessionUser, userID)
	sm.Put(ctx, sessionPasskey, devPasskey)
	sm.Put(ctx, sessionSignedIn, time.Now().Unix())
	token, _, err := sm.Commit(ctx)
	return token, err
}

// EnsureOwner returns the library's one user, creating it on first use.
func EnsureOwner(ctx context.Context, q *db.Queries, name string) (*db.User, error) {
	u, err := q.GetFirstUser(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return q.CreateUser(ctx, name)
	}
	return u, err
}

// Setup codes are eight letters and digits that cannot be misread for one another.
const codeAlphabet = "ABCDEFGHJKMNPQRSTVWXYZ23456789"

// NewSetupCode makes a one-time code that lets a device make a passkey for the user on
// whichever name it is opened. Only its hash is kept.
func NewSetupCode(ctx context.Context, q *db.Queries, userID int64, ttl time.Duration) (string, time.Time, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", time.Time{}, err
	}
	code := make([]byte, 0, 9)
	for i, v := range b {
		if i == 4 {
			code = append(code, '-')
		}
		code = append(code, codeAlphabet[int(v)%len(codeAlphabet)])
	}
	expires := time.Now().UTC().Add(ttl)
	if err := q.DeleteExpiredSetupCodes(ctx, stamp(time.Now())); err != nil {
		return "", time.Time{}, err
	}
	if err := q.CreateSetupCode(ctx, db.CreateSetupCodeParams{CodeHash: hashCode(string(code)), UserID: userID, ExpiresAt: stamp(expires)}); err != nil {
		return "", time.Time{}, err
	}
	return string(code), expires, nil
}

func hashCode(code string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(code) {
		if strings.ContainsRune(codeAlphabet, r) {
			b.WriteRune(r)
		}
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

func stamp(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05Z")
}
