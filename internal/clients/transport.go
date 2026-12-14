// SPDX-FileCopyrightText: 2026 The provider-iriusrisk authors
//
// SPDX-License-Identifier: Apache-2.0

package clients

import "net/http"

type apiTokenTransport struct {
	token string
}

func (t apiTokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	r.Header.Set("api-token", t.token)
	return http.DefaultTransport.RoundTrip(r)
}
