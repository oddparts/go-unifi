package unifi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestAPIErrorFields(t *testing.T) {
	for _, tc := range []struct {
		status              int
		body                string
		code, message, text string // text is APIError.Body
	}{
		{400, `{"meta":{"rc":"error","msg":"api.err.Bad"}}`, "api.err.Bad", "api.err.Bad", ""},
		{400, `{"code":"api.err.Bad","message":"no"}`, "api.err.Bad", "api.err.Bad: no", ""},
		{403, "<html>Forbidden</html>\n", "", "", "<html>Forbidden</html>"},
		{403, `{"x_password":"hunter22"}`, "", "", `{"x_password":"REDACTED"}`},
		{404, `{"meta":{"rc":"error","msg":"api.err.IdInvalid"}}`, "api.err.IdInvalid", "api.err.IdInvalid", ""},
		{401, loginRequiredBody, codeLoginRequired, codeLoginRequired, ""},
		{429, "", "", "", ""},
		{200, `{"meta":{"rc":"error","msg":"api.err.Bad"}}`, "api.err.Bad", "api.err.Bad", ""},
	} {
		c, _ := answering(t, tc.status, tc.body)
		err := c.Do(context.Background(), http.MethodPost, "api/a%2Fb/?q=1", nil, nil)
		var got *APIError
		if !errors.As(err, &got) {
			t.Errorf("%d: err = %v", tc.status, err)
			continue
		}
		if got.Status != tc.status || got.Method != http.MethodPost || got.Path != "/proxy/network/api/a%2Fb/" ||
			got.Code != tc.code || got.Message != tc.message || got.Body != tc.text {
			t.Errorf("%d: got %q %q %q %q %q, status %d", tc.status, got.Method, got.Path, got.Code, got.Message, got.Body, got.Status)
		}

		var notFound *NotFoundError
		var required *LoginRequiredError
		var limited *RateLimitError
		if want := tc.status == 404; errors.As(err, &notFound) != want || errors.Is(err, ErrNotFound) != want || errors.Is(got, ErrNotFound) != want {
			t.Errorf("%d: not found is not %t", tc.status, want)
		}
		if want := tc.status == 401; errors.As(err, &required) != want || errors.Is(err, ErrLoginRequired) != want || errors.Is(got, ErrLoginRequired) != want {
			t.Errorf("%d: login required is not %t", tc.status, want)
		}
		if want := tc.status == 429; errors.As(err, &limited) != want {
			t.Errorf("%d: rate limited is not %t", tc.status, want)
		}
	}
}

// The SDK also returns these without an HTTP answer behind them.
func TestTypedErrorsWithoutAnAnswer(t *testing.T) {
	var apiErr *APIError
	if err := error(&NotFoundError{}); !errors.Is(err, ErrNotFound) || errors.As(err, &apiErr) {
		t.Error("NotFoundError")
	}
	if err := error(&LoginRequiredError{}); !errors.Is(err, ErrLoginRequired) || errors.As(err, &apiErr) {
		t.Error("LoginRequiredError")
	}
	if errors.As(&RateLimitError{}, &apiErr) {
		t.Error("RateLimitError")
	}
}

func TestBodyOverTheLimitIsAnError(t *testing.T) {
	const body = `{"meta":{"rc":"ok"},"data":[]}`
	c, _ := answering(t, http.StatusOK, body)
	c.maxBody = int64(len(body))
	if _, err := c.ListWLAN(context.Background(), "s"); err != nil {
		t.Errorf("at the limit: %v", err)
	}
	c.maxBody--
	if _, err := c.ListWLAN(context.Background(), "s"); err == nil || !strings.Contains(err.Error(), "longer than") {
		t.Errorf("list over the limit: %v", err)
	}
	if err := c.DeleteWLAN(context.Background(), "s", "id"); err == nil {
		t.Error("delete over the limit: no error")
	}
}
