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
	"net/http"
)

const userAgent = "GoogleGeoApiClientGo/0.1"

// transport is an http.RoundTripper that replaces or appends userAgent the request's
// User-Agent header.
type transport struct {
	Base http.RoundTripper
}

// RoundTrip appends userAgent existing User-Agent header and performs the request
// via t.Base.
func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// cloneRequest returns a clone of the provided *http.Request.
// The clone is a shallow copy of the struct and its Header map.
func cloneRequest(r *http.Request) *http.Request {
	_ = "STUB: not implemented"
	// shallow copy of the struct
	return nil
}

// deep copy of the Header
