// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveIndexTemplateName(t *testing.T) {
	cases := []struct {
		title     string
		name      string
		installed []string
		expected  string
		// lookups are the templates that are expected to be asked for, in order.
		lookups []string
	}{
		{
			title:     "suffixed template found",
			name:      "logs-nginx.access.otel",
			installed: []string{"logs-nginx.access.otel"},
			expected:  "logs-nginx.access.otel",
			lookups:   []string{"logs-nginx.access.otel"},
		},
		{
			title:     "suffixed template found next to the ECS one",
			name:      "logs-nginx.access.otel",
			installed: []string{"logs-nginx.access", "logs-nginx.access.otel"},
			expected:  "logs-nginx.access.otel",
			lookups:   []string{"logs-nginx.access.otel"},
		},
		{
			title:     "falls back to the name without suffix in stacks that don't add it",
			name:      "logs-nginx.access.otel",
			installed: []string{"logs-nginx.access"},
			expected:  "logs-nginx.access",
			lookups:   []string{"logs-nginx.access.otel", "logs-nginx.access"},
		},
		{
			title:     "keeps the suffixed name when none is found, so the error names the expected template",
			name:      "logs-nginx.access.otel",
			installed: nil,
			expected:  "logs-nginx.access.otel",
			lookups:   []string{"logs-nginx.access.otel", "logs-nginx.access"},
		},
		{
			title:     "does not fall back for names without the suffix",
			name:      "logs-nginx.access",
			installed: nil,
			expected:  "logs-nginx.access",
			lookups:   []string{"logs-nginx.access"},
		},
		{
			title:     "only strips one suffix",
			name:      "logs-nginx.otel.otel",
			installed: []string{"logs-nginx"},
			expected:  "logs-nginx.otel.otel",
			lookups:   []string{"logs-nginx.otel.otel", "logs-nginx.otel"},
		},
	}

	for _, c := range cases {
		t.Run(c.title, func(t *testing.T) {
			var lookups []string
			es := newTestElasticsearch(t, func(w http.ResponseWriter, r *http.Request) {
				name := strings.TrimPrefix(r.URL.Path, "/_index_template/")
				lookups = append(lookups, name)
				for _, installed := range c.installed {
					if installed == name {
						w.WriteHeader(http.StatusOK)
						return
					}
				}
				w.WriteHeader(http.StatusNotFound)
			})

			resolved, err := es.ResolveIndexTemplateName(c.name)
			require.NoError(t, err)
			assert.Equal(t, c.expected, resolved)
			assert.Equal(t, c.lookups, lookups)
		})
	}

	t.Run("unexpected status is an error", func(t *testing.T) {
		es := newTestElasticsearch(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})

		_, err := es.ResolveIndexTemplateName("logs-nginx.access.otel")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "500")
	})
}

func newTestElasticsearch(t *testing.T, handler http.HandlerFunc) *Elasticsearch {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The client checks that the server is Elasticsearch.
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		handler(w, r)
	}))
	t.Cleanup(server.Close)

	client, err := elasticsearch.New(elasticsearch.WithAddresses(server.URL))
	require.NoError(t, err)

	return &Elasticsearch{client: client}
}
