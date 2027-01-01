package unifi

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const defaultUserAgent = "go-unifi"

// ControllerKind says which API layout and login a controller has.
type ControllerKind string

const (
	// ControllerAuto asks the controller. With an API key it means
	// ControllerUniFiOS.
	ControllerAuto ControllerKind = ""
	// ControllerUniFiOS is a UniFi OS console, or UniFi OS Server.
	ControllerUniFiOS ControllerKind = "unifi-os"
	// ControllerStandalone is the Network application without UniFi OS.
	ControllerStandalone ControllerKind = "standalone"
)

// Config holds all configuration for creating a new ApiClient. Printing or
// encoding one hides its credentials.
type Config struct {
	BaseURL string
	// ControllerKind skips asking the controller what it is.
	ControllerKind ControllerKind
	APIKey         string
	Username       string
	Password       string
	// HTTPClient is copied and used in place of the default client. Its Jar is
	// ignored, its CheckRedirect runs after the client's own, and its Timeout
	// holds unless TimeoutSeconds is set.
	HTTPClient *http.Client `json:"-"`
	// AllowInsecure skips certificate verification.
	AllowInsecure bool
	// CABundle is PEM roots that replace the system's for verification. With
	// CloudConnector the server they must cover is api.ui.com.
	CABundle       []byte
	CloudConnector bool
	HardwareID     string
	// UserAgent defaults to "go-unifi".
	UserAgent string
	// Logger receives request and retry logs from any *slog.Logger (or other
	// leveled logger with Error/Info/Debug/Warn) or *log.Logger (Printf).
	Logger         any
	TimeoutSeconds *int
	RetryMax       *int

	// IncludeRequestBodyInErrors appends the request body to the error
	// returned for a non-2xx response. It is off by default and should stay
	// off outside debugging.
	//
	// The body is redacted against the field names the controller marks
	// sensitive, but that list cannot cover a secret the controller never
	// declared, and the failure mode is silent: the value simply appears in
	// an error string, which callers put into logs, diagnostics and issue
	// reports. Defaulting to off makes leaking a deliberate choice by the
	// caller rather than the consequence of a name the redactor did not
	// anticipate.
	IncludeRequestBodyInErrors bool
}

// plainConfig is a Config without its methods.
type plainConfig Config

func (cfg Config) redacted() plainConfig {
	for _, secret := range []*string{&cfg.APIKey, &cfg.Password} {
		if *secret != "" {
			*secret = redactedText
		}
	}
	if u, err := url.Parse(cfg.BaseURL); err != nil {
		cfg.BaseURL = redactedText
	} else {
		cfg.BaseURL = location(u)
	}
	return plainConfig(cfg)
}

// Format implements fmt.Formatter, for every verb.
func (cfg Config) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), cfg.redacted())
}

// MarshalJSON hides the credentials from structured logs.
func (cfg Config) MarshalJSON() ([]byte, error) {
	return json.Marshal(cfg.redacted())
}

// newHTTPClient builds the client cfg asks for.
func newHTTPClient(cfg *Config) (*http.Client, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	if cfg.HTTPClient != nil {
		copied := *cfg.HTTPClient
		client = &copied
	}
	if cfg.TimeoutSeconds != nil {
		client.Timeout = time.Duration(*cfg.TimeoutSeconds) * time.Second
	}
	if client.Transport == nil {
		client.Transport = newTransport()
	}
	client.CheckRedirect = checkRedirect
	if cfg.HTTPClient != nil && cfg.HTTPClient.CheckRedirect != nil {
		own := cfg.HTTPClient.CheckRedirect
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if err := checkRedirect(req, via); err != nil {
				return err
			}
			return own(req, via)
		}
	}

	if !cfg.AllowInsecure && len(cfg.CABundle) == 0 {
		return client, nil
	}
	if cfg.AllowInsecure && len(cfg.CABundle) > 0 {
		return nil, errors.New("CABundle and AllowInsecure are mutually exclusive")
	}
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("CABundle and AllowInsecure need an *http.Transport, and HTTPClient has a %T", client.Transport)
	}
	if len(cfg.CABundle) > 0 && transport.TLSClientConfig != nil && transport.TLSClientConfig.InsecureSkipVerify {
		return nil, errors.New("CABundle has no effect with InsecureSkipVerify set on HTTPClient's transport")
	}
	if len(cfg.CABundle) > 0 && (transport.DialTLSContext != nil || transport.DialTLS != nil) { //nolint:staticcheck // still honored by net/http
		return nil, errors.New("CABundle has no effect with DialTLSContext or DialTLS set on HTTPClient's transport")
	}
	transport = transport.Clone()
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	if cfg.AllowInsecure {
		transport.TLSClientConfig.InsecureSkipVerify = true //nolint:gosec
	} else {
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(cfg.CABundle) {
			return nil, errors.New("no certificate found in CABundle")
		}
		transport.TLSClientConfig.RootCAs = roots
	}
	client.Transport = transport
	return client, nil
}
