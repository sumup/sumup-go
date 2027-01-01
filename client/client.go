package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"

	"github.com/sumup/sumup-go/internal"
)

const (
	// APIUrl is the URL of our API.
	APIUrl = "https://api.sumup.com"
)

var runtimeInfo = http.Header{
	"X-Sumup-Api-Version":     {internal.APIVersion},
	"X-Sumup-Lang":            {"go"},
	"X-Sumup-Package-Version": {internal.Version},
	"X-Sumup-Os":              {runtime.GOOS},
	"X-Sumup-Arch":            {runtimeArch()},
	"X-Sumup-Runtime":         {"go"},
	"X-Sumup-Runtime-Version": {runtime.Version()},
}

func runtimeArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x86_64"
	case "386":
		return "x86"
	case "arm64":
		return "arm64"
	case "arm":
		return "arm"
	default:
		return runtime.GOARCH
	}
}

type Client struct {
	// client is the HTTP client used to communicate with the API.
	client *http.Client
	// base is the base url of the API the requests will be sent to.
	base *url.URL
	// userAgent is the user-agent header that will be sent with
	// every request.
	userAgent string
	// key is the API key or access token used for authorization.
	key    string
	logger *slog.Logger
}

// ClientOption is an option for the API client.
type ClientOption func(c *Client) error

// New creates new HTTP API client.
// The client is by default configured with environment variables (e.g. `SUMUP_API_KEY`).
// To override the default configuration use [ClientOption]s.
func New(opts ...ClientOption) *Client {
	baseURL, _ := url.Parse(APIUrl)
	c := &Client{
		client:    http.DefaultClient,
		userAgent: fmt.Sprintf("sumup-go/%s", internal.Version),
		base:      baseURL,
		key:       os.Getenv("SUMUP_API_KEY"),
	}

	for _, o := range opts {
		// NOTE: we swallow the error because returning error from the Client constuctor wouldn't
		// make the API very nice to use.
		//nolint:errcheck // this needs refactoring to apply the options on per-request basis
		_ = o(c)
	}

	return c
}

// WithAPIKey returns a [ClientOption] that configures the client with an API key for authorization.
func WithAPIKey(key string) ClientOption {
	return func(c *Client) error {
		c.key = key
		return nil
	}
}

// WithClient returns a [ClientOption] that configures the client to use a specific http client
// for underlying requests.
func WithClient(client *http.Client) ClientOption {
	return func(c *Client) error {
		c.client = client
		return nil
	}
}

// WithLogger enables SDK logging using logger. Logging is disabled by default.
func WithLogger(logger *slog.Logger) ClientOption {
	return func(c *Client) error {
		c.logger = logger
		return nil
	}
}

// WithBaseURL returns a [ClientOption] that configures the client with a base URL that the
// individual API call paths will be resolved against.
func WithBaseURL(base string) ClientOption {
	return func(c *Client) error {
		baseURL, err := url.Parse(base)
		if err != nil {
			return err
		}
		c.base = baseURL
		return nil
	}
}

type request struct {
	httpClient  *http.Client
	req         *http.Request
	operationID string
}

// Call executes an API call. Use [RequestOption]s to configure the request.
func (c *Client) Call(
	ctx context.Context, method, path string, opts ...RequestOption,
) (*http.Response, error) {
	req, err := c.NewRequest(ctx, method, path, http.NoBody)
	if err != nil {
		return nil, err
	}

	r := &request{
		req:        req,
		httpClient: c.client,
	}

	for _, o := range opts {
		if err := o(r); err != nil {
			return nil, err
		}
	}

	resp, err := r.httpClient.Do(r.req)
	if err != nil {
		return nil, err
	}

	c.logDeprecation(ctx, r.operationID, resp.Header)
	return resp, nil
}

// WithOperationID identifies a generated operation without including request parameters.
func WithOperationID(id string) RequestOption {
	return func(r *request) error {
		r.operationID = id
		return nil
	}
}

// NewRequest returns a new [http.Request] given a method, URL, and
// optional body.
//
// NewRequest returns a Request suitable for use with
// [Client.Do].
func (c *Client) NewRequest(
	ctx context.Context, method, path string, body io.Reader,
) (*http.Request, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		c.base.JoinPath(path).String(),
		body,
	)
	if err != nil {
		return nil, fmt.Errorf("build request: %s", err.Error())
	}

	req.Header.Add("Authorization", "Bearer "+c.key)
	req.Header.Add("Accept", "application/problem+json, application/json")
	req.Header.Add("User-Agent", c.userAgent)

	maps.Copy(req.Header, runtimeInfo)

	return req, nil
}

// Do sends an HTTP request and returns an HTTP response, following
// policy (such as redirects, cookies, auth) as configured on the
// HTTP client.
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// RequestOption is an option for the request made by the [Client].
type RequestOption func(req *request) error

// WithHTTPClient returns a [RequestOption] that overrides the underlying [http.Client]
// of the service used to make the request.
func WithHTTPClient(client *http.Client) RequestOption {
	return func(r *request) error {
		r.httpClient = client
		return nil
	}
}

// WithoutRedirects prevents this request from following redirects.
// The configured client's transport, timeout, and cookie jar are preserved.
// Its redirect policy is unchanged for other requests.
func WithoutRedirects() RequestOption {
	return func(r *request) error {
		httpClient := *r.httpClient
		httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
		r.httpClient = &httpClient
		return nil
	}
}

// WithHeader returns a [RequestOption] that sets a header key-value pair.
// Any previously set value will be overwritten.
func WithHeader(key, value string) RequestOption {
	return func(r *request) error {
		r.req.Header.Set(key, value)
		return nil
	}
}

// WithHeaderValues returns a [RequestOption] that sets request headers.
func WithHeaderValues(headers http.Header) RequestOption {
	return func(r *request) error {
		maps.Copy(r.req.Header, headers)
		return nil
	}
}

// WithBody returns a [RequestOption] that sets the request body as a JSON of the value v.
func WithJSONBody(v any) RequestOption {
	return func(r *request) error {
		buf := new(bytes.Buffer)
		if err := json.NewEncoder(buf).Encode(v); err != nil {
			return fmt.Errorf("encode json request body: %v", err)
		}

		r.req.Body = io.NopCloser(buf)
		r.req.Header.Set("Content-Type", "application/json")
		return nil
	}
}

// WithQueryValues returns a [RequestOption] that sets the request query params.
func WithQueryValues(q url.Values) RequestOption {
	return func(r *request) error {
		r.req.URL.RawQuery = q.Encode()
		return nil
	}
}
