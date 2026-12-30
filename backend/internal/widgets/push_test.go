package widgets

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"golang.org/x/oauth2"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestFCMOnlySendsInvalidation(t *testing.T) {
	sender := PushSender{FCMProject: "synthetic-project", FCMTokens: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "synthetic"}), Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Host != "fcm.googleapis.com" || !strings.Contains(string(body), `"type":"widget_refresh"`) || strings.Contains(string(body), "amount") || !strings.Contains(string(body), `"priority":"normal"`) {
			t.Fatalf("unexpected request %s", body)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{}`))}, nil
	})}}
	if err := sender.Send(context.Background(), Device{Platform: "android", PushToken: "synthetic"}); err != nil {
		t.Fatal(err)
	}
}
func TestUnavailablePushDoesNotPretendSuccess(t *testing.T) {
	if err := (&PushSender{}).Send(context.Background(), Device{Platform: "android"}); err != ErrPushUnavailable {
		t.Fatal(err)
	}
}
func TestInvalidFCMTokenIsRemovedOnlyWhenProviderConfirms(t *testing.T) {
	for _, tc := range []struct {
		body    string
		invalid bool
	}{{`{"error":{"details":[{"errorCode":"UNREGISTERED"}]}}`, true}, {`{"error":{"status":"PERMISSION_DENIED"}}`, false}} {
		sender := PushSender{FCMProject: "synthetic", FCMTokens: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "synthetic"}), Client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}}
		err := sender.Send(context.Background(), Device{Platform: "android", PushToken: "synthetic"})
		if (err == ErrPushTokenInvalid) != tc.invalid {
			t.Fatalf("unexpected classification %v", err)
		}
	}
}
func TestRegistrationValidation(t *testing.T) {
	valid := registration{InstallationID: "synthetic-installation-1234", Platform: "android", PushEnvironment: "production"}
	if !validRegistration(valid) {
		t.Fatal("valid registration rejected")
	}
	for _, mutate := range []func(*registration){func(r *registration) { r.InstallationID = "short" }, func(r *registration) { r.Platform = "web" }, func(r *registration) { r.PushToken = "a\nb" }, func(r *registration) { r.PushEnvironment = "other" }} {
		r := valid
		mutate(&r)
		if validRegistration(r) {
			t.Fatal("invalid registration accepted")
		}
	}
}
func TestWidgetTokensAreRandomAndStoredAsDigests(t *testing.T) {
	a, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := newToken()
	if err != nil || a == b || len(a) != 64 || digest(a) == a {
		t.Fatal("invalid widget token generation")
	}
}
func TestPushRetriesAreBounded(t *testing.T) {
	if retryDelay(-1) != time.Minute || retryDelay(99) > 5*time.Hour {
		t.Fatal("retry bound")
	}
}

func TestAPNsWidgetAndLegacyPayloads(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, platform := range []string{"ios", "ios_widget"} {
		sender := PushSender{APNsKey: key, APNsKeyID: "synthetic", APNsTeam: "synthetic", APNsTopic: "br.example.widgets",
			Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				data, _ := io.ReadAll(r.Body)
				kind := "background"
				marker := `"content-available":1`
				topic := "br.example.widgets"
				if platform == "ios_widget" {
					kind = "widgets"
					marker = `"content-changed":true`
					topic += ".push-type.widgets"
				}
				if r.Header.Get("apns-push-type") != kind || r.Header.Get("apns-topic") != topic || !strings.Contains(string(data), marker) || r.URL.Host != "api.sandbox.push.apple.com" {
					t.Fatal("invalid APNs invalidation")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{}`))}, nil
			})}}
		if err := sender.Send(context.Background(), Device{Platform: platform, PushEnvironment: "sandbox", PushToken: strings.Repeat("ab", 32)}); err != nil {
			t.Fatal(err)
		}
	}
}
