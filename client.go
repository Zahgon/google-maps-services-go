// Copyright 2015 Google Inc. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package maps

import (
	"context"
	"io"
	"net/http"
	"net/url"

	"golang.org/x/time/rate"
	"googlemaps.github.io/maps/metrics"
)

// Client may be used to make requests to the Google Maps WebService APIs
type Client struct {
	httpClient        *http.Client
	apiKey            string
	baseURL           string
	clientID          string
	signature         []byte
	requestsPerSecond int
	rateLimiter       *rate.Limiter
	channel           string
	experienceId      []string
	metricReporter    metrics.Reporter
}

// ClientOption is the type of constructor options for NewClient(...).
type ClientOption func(*Client) error

var defaultRequestsPerSecond = 50

type contextKey string

func (c contextKey) String() string { _ = "STUB: not implemented"; return "" }

const (
	ExperienceIdHeaderName = "X-GOOG-MAPS-EXPERIENCE-ID"
	contextExperienceId    = contextKey("EXP-IDS")
)

// NewClient constructs a new Client which can make requests to the Google Maps
// WebService APIs.
func NewClient(options ...ClientOption) (*Client, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// WithHTTPClient configures a Maps API client with a http.Client to make requests
// over.
func WithHTTPClient(c *http.Client) ClientOption {
	_ = "STUB: not implemented"
	return *new(ClientOption)
}

// WithAPIKey configures a Maps API client with an API Key
func WithAPIKey(apiKey string) ClientOption { _ = "STUB: not implemented"; return *new(ClientOption) }

// WithAPIKeyAndSignature configures a Maps API client with an API Key and
// signature. The signature is assumed to be URL modified Base64 encoded.
func WithAPIKeyAndSignature(apiKey, signature string) ClientOption {
	_ = "STUB: not implemented"
	return *new(ClientOption)
}

// ExperienceIdContext injects the experienceIds in the context, from where they will be pull out
// in the post/get handlers. Useful if a customer uses one client instance per different experiences calls
func ExperienceIdContext(ctx context.Context, experienceIds ...string) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// ExperienceIdFromContext returns experienceIds from context if presented
func ExperienceIdFromContext(ctx context.Context) []string { _ = "STUB: not implemented"; return nil }

// WithBaseURL configures a Maps API client with a custom base url
func WithBaseURL(baseURL string) ClientOption { _ = "STUB: not implemented"; return *new(ClientOption) }

// WithChannel configures a Maps API client with a Channel
func WithChannel(channel string) ClientOption { _ = "STUB: not implemented"; return *new(ClientOption) }

// WithClientIDAndSignature configures a Maps API client for a Maps for Work
// application. The signature is assumed to be URL modified Base64 encoded.
func WithClientIDAndSignature(clientID, signature string) ClientOption {
	_ = "STUB: not implemented"
	return *new(ClientOption)
}

// WithRateLimit configures the rate limit for back end requests. Default is to
// limit to 50 requests per second. A value of zero disables rate limiting.
func WithRateLimit(requestsPerSecond int) ClientOption {
	_ = "STUB: not implemented"
	return *new(ClientOption)
}

// WithExperienceId configures the client with an initial experience id that
// can be changed with the `setExperienceId` method.
func WithExperienceId(ids ...string) ClientOption {
	_ = "STUB: not implemented"
	return *new(ClientOption)
}

func WithMetricReporter(reporter metrics.Reporter) ClientOption {
	_ = "STUB: not implemented"
	return *new(ClientOption)
}

type apiConfig struct {
	host             string
	path             string
	acceptsClientID  bool
	acceptsSignature bool
}

type apiRequest interface {
	params() url.Values
}

func (c *Client) awaitRateLimiter(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (c *Client) get(ctx context.Context, config *apiConfig, apiReq apiRequest) (*http.Response, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Client) post(ctx context.Context, config *apiConfig, apiReq interface{}) (*http.Response, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Client) do(ctx context.Context, req *http.Request) (*http.Response, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Client) getJSON(ctx context.Context, config *apiConfig, apiReq apiRequest, resp interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Client) postJSON(ctx context.Context, config *apiConfig, apiReq interface{}, resp interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Client) setExperienceId(ids ...string) { _ = "STUB: not implemented"; return }

func (c *Client) getExperienceId() []string { _ = "STUB: not implemented"; return nil }

func (c *Client) clearExperienceId() { _ = "STUB: not implemented"; return }

func (c *Client) setExperienceIdHeader(ctx context.Context, req *http.Request) {
	_ = "STUB: not implemented"
	return
}

type binaryResponse struct {
	statusCode  int
	contentType string
	data        io.ReadCloser
}

func (c *Client) getBinary(ctx context.Context, config *apiConfig, apiReq apiRequest) (binaryResponse, error) {
	_ = "STUB: not implemented"
	return *new(binaryResponse), nil
}

func (c *Client) generateAuthQuery(path string, q url.Values, acceptClientID bool, acceptsSignature bool) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// commonResponse contains the common response fields to most API calls inside
// the Google Maps APIs. This is used internally.
type commonResponse struct {
	// Status contains the status of the request, and may contain debugging
	// information to help you track down why the call failed.
	Status string `json:"status"`

	// ErrorMessage is the explanatory field added when Status is an error.
	ErrorMessage string `json:"error_message"`
}

// StatusError returns an error if this object has a Status different
// from OK or ZERO_RESULTS.
func (c *commonResponse) StatusError() error { _ = "STUB: not implemented"; return nil }
