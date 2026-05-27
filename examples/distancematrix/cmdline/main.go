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

// Package main contains a simple command line tool for DistanceMatrix
// Directions docs: https://developers.google.com/maps/documentation/distancematrix/
package main

import (
	"context"
	"flag"
	"strings"

	"github.com/kr/pretty"
	"googlemaps.github.io/maps"
)

var (
	apiKey                   = flag.String("key", "", "API Key for using Google Maps API.")
	clientID                 = flag.String("client_id", "", "ClientID for Maps for Work API access.")
	signature                = flag.String("signature", "", "Signature for Maps for Work API access.")
	origins                  = flag.String("origins", "", "One or more addresses and/or textual latitude/longitude values, separated with the pipe (|) character, from which to calculate distance and time.")
	destinations             = flag.String("destinations", "", "One or more addresses and/or textual latitude/longitude values, separated with the pipe (|) character, to which to calculate distance and time.")
	mode                     = flag.String("mode", "", "Specifies the mode of transport to use when calculating distance.")
	language                 = flag.String("language", "", "The language in which to return results.")
	avoid                    = flag.String("avoid", "", "Introduces restrictions to the route.")
	units                    = flag.String("units", "", "Specifies the unit system to use when expressing distance as text.")
	departureTime            = flag.String("departure_time", "", "The desired time of departure.")
	arrivalTime              = flag.String("arrival_time", "", "Specifies the desired time of arrival.")
	transitMode              = flag.String("transit_mode", "", "Specifies one or more preferred modes of transit.")
	transitRoutingPreference = flag.String("transit_routing_preference", "", "Specifies preferences for transit requests.")
	trafficModel             = flag.String("traffic_model", "", "Specifies the assumptions to use when calculating time in traffic.")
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

	r := &maps.DistanceMatrixRequest{
		Language:      *language,
		DepartureTime: *departureTime,
		ArrivalTime:   *arrivalTime,
	}

	if *origins != "" {
		r.Origins = strings.Split(*origins, "|")
	}
	if *destinations != "" {
		r.Destinations = strings.Split(*destinations, "|")
	}

	lookupMode(*mode, r)
	lookupAvoid(*avoid, r)
	lookupUnits(*units, r)
	lookupTransitMode(*transitMode, r)
	lookupTransitRoutingPreference(*transitRoutingPreference, r)
	lookupTrafficModel(*trafficModel, r)

	resp, err := client.DistanceMatrix(context.Background(), r)
	check(err)

	pretty.Println(resp)
}

func lookupMode(mode string, r *maps.DistanceMatrixRequest) { _ = "STUB: not implemented"; return }

// ignore

func lookupAvoid(avoid string, r *maps.DistanceMatrixRequest) { _ = "STUB: not implemented"; return }

// ignore

func lookupUnits(units string, r *maps.DistanceMatrixRequest) { _ = "STUB: not implemented"; return }

// ignore

func lookupTransitMode(transitMode string, r *maps.DistanceMatrixRequest) {
	_ = "STUB: not implemented"
	return
}

func lookupTransitRoutingPreference(transitRoutingPreference string, r *maps.DistanceMatrixRequest) {
	_ = "STUB: not implemented"
	return
}

// ignore

func lookupTrafficModel(trafficModel string, r *maps.DistanceMatrixRequest) {
	_ = "STUB: not implemented"
	return
}

// ignore
