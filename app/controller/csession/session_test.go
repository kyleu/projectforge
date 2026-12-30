package csession_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"

	"projectforge.dev/projectforge/app/controller/csession"
	"projectforge.dev/projectforge/app/lib/user"
	"projectforge.dev/projectforge/app/util"
)

const (
	testProfile = "profile"
	bobJSON     = "{\"name\":\"Bob\"}"
)

const testCookieValue = "value"

func TestNewCookie(t *testing.T) {
	t.Parallel()
	c := csession.NewCookie(testCookieValue, true)
	if !c.Secure {
		t.Fatal("cookie security must match the transport")
	}
	if c.Name != util.AppKey {
		t.Fatalf("cookie name was [%v]", c.Name)
	}
	if c.Value != testCookieValue {
		t.Fatalf("cookie value was [%v]", c.Value)
	}
	if c.Path != "/" {
		t.Fatalf("cookie path was [%v]", c.Path)
	}
	if c.MaxAge <= 0 {
		t.Fatalf("cookie MaxAge was [%v]", c.MaxAge)
	}
	if !c.HttpOnly {
		t.Fatalf("cookie HttpOnly was false")
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie SameSite was [%v]", c.SameSite)
	}
}

func TestGetFromSession(t *testing.T) {
	t.Parallel()
	sess := util.ValueMap{"ok": testCookieValue, "bad": 12}

	if got, err := csession.GetFromSession("ok", sess); err != nil || got != testCookieValue {
		t.Fatalf("GetFromSession returned [%v], err=[%v]", got, err)
	}

	if _, err := csession.GetFromSession("missing", sess); err == nil {
		t.Fatalf("expected error for missing key")
	}

	if _, err := csession.GetFromSession("bad", sess); err == nil {
		t.Fatalf("expected error for non-string value")
	}
}

func TestSaveProfileDefaultRemoves(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	sess := util.ValueMap{testProfile: bobJSON}

	if err := csession.SaveProfile(user.DefaultProfile.Clone(), rr, false, sess, zap.NewNop().Sugar()); err != nil {
		t.Fatalf("SaveProfile returned error: %v", err)
	}
	if _, ok := sess[testProfile]; ok {
		t.Fatalf("expected profile to be removed")
	}
	if cookies := rr.Result().Cookies(); len(cookies) == 0 || cookies[0].Secure {
		t.Fatalf("expected a local HTTP session cookie")
	}
}

func TestSaveProfileCustomStores(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	sess := util.ValueMap{}

	prof := &user.Profile{Name: "Alice", Mode: "dark"}
	if err := csession.SaveProfile(prof, rr, true, sess, zap.NewNop().Sugar()); err != nil {
		t.Fatalf("SaveProfile returned error: %v", err)
	}
	if got, ok := sess[testProfile]; !ok {
		t.Fatalf("expected profile to be stored")
	} else if got != util.ToJSON(prof) {
		t.Fatalf("profile stored as [%v]", got)
	}
	if cookies := rr.Result().Cookies(); len(cookies) == 0 || !cookies[0].Secure {
		t.Fatalf("expected a secure HTTPS session cookie")
	}
}

func TestSaveProfileNilRemoves(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	sess := util.ValueMap{testProfile: bobJSON}

	if err := csession.SaveProfile(nil, rr, false, sess, zap.NewNop().Sugar()); err != nil {
		t.Fatalf("SaveProfile returned error: %v", err)
	}
	if _, ok := sess[testProfile]; ok {
		t.Fatalf("expected profile to be removed")
	}
}
