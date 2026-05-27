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

// Package main contains a simple command line tool for Geocoding API
// Documentation: https://developers.google.com/maps/documentation/geocoding/
package main

import (
	"context"
	"flag"

	"github.com/kr/pretty"
	"googlemaps.github.io/maps"
)

var (
	apiKey                  = flag.String("key", "", "API Key for using Google Maps API.")
	clientID                = flag.String("client_id", "", "ClientID for Maps for Work API access.")
	signature               = flag.String("signature", "", "Signature for Maps for Work API access.")
	address                 = flag.String("address", "", "The street address that you want to geocode, in the format used by the national postal service of the country concerned.")
	components              = flag.String("components", "", "A component filter for which you wish to obtain a geocode.")
	bounds                  = flag.String("bounds", "", "The bounding box of the viewport within which to bias geocode results more prominently.")
	language                = flag.String("language", "", "The language in which to return results.")
	region                  = flag.String("region", "", "The region code, specified as a ccTLD two-character value.")
	latlng                  = flag.String("latlng", "", "The textual latitude/longitude value for which you wish to obtain the closest, human-readable address.")
	resultType              = flag.String("result_type", "", "One or more address types, separated by a pipe (|).")
	locationType            = flag.String("location_type", "", "One or more location types, separated by a pipe (|).")
	enableAddressDescriptor = flag.String("enable_address_descriptor", "", "True or False.  Whether to return the Address Descriptors in the response.")
)

func usageAndExit(msg string) { _ = "STUB: not implemented"; return }

func check(err error) { _ = "STUB: not implemented"; return }

func main() {
	flag.Parse()

	var client *maps.Client
	var err error
	if *apiKey != "" {
		client, err = maps.NewClient(maps.WithAPIKey(*apiKey))
	} else if *clientID != "" || *signature != "" {
		client, err = maps.NewClient(maps.WithClientIDAndSignature(*clientID, *signature))
	} else {
		usageAndExit("Please specify an API Key, or Client ID and Signature.")
	}
	check(err)

	r := &maps.GeocodingRequest{
		Address:  *address,
		Language: *language,
		Region:   *region,
	}

	parseComponents(*components, r)
	parseBounds(*bounds, r)
	parseLatLng(*latlng, r)
	parseResultType(*resultType, r)
	parseLocationType(*locationType, r)
	parseEnableAddressDescriptor(*enableAddressDescriptor, r)

	resp, err := client.Geocode(context.Background(), r)
	check(err)

	pretty.Println(resp)
}

func parseComponents(components string, r *maps.GeocodingRequest) {
	_ = "STUB: not implemented"
	return
}

func parseBounds(bounds string, r *maps.GeocodingRequest) { _ = "STUB: not implemented"; return }

func parseLatLng(latlng string, r *maps.GeocodingRequest) { _ = "STUB: not implemented"; return }

func parseResultType(resultType string, r *maps.GeocodingRequest) {
	_ = "STUB: not implemented"
	return
}

func parseLocationType(locationType string, r *maps.GeocodingRequest) {
	_ = "STUB: not implemented"
	return
}

func parseEnableAddressDescriptor(enableAddressDescriptor string, r *maps.GeocodingRequest) {
	_ = "STUB: not implemented"
	return
}
