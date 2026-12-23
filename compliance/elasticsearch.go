// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/elastic/go-elasticsearch/v9"
)

// Elasticsearch is an elasticsearch client.
type Elasticsearch struct {
	client *elasticsearch.Client
}

// NewElasticsearchClient creates a new Elasticsearch client.
func NewElasticsearchClient() (*Elasticsearch, error) {
	opts := []elasticsearch.Option{
		elasticsearch.WithAddresses(elasticPackageGetEnv("ELASTICSEARCH_HOST")),
		elasticsearch.WithBasicAuth(elasticPackageGetEnv("ELASTICSEARCH_USERNAME"), elasticPackageGetEnv("ELASTICSEARCH_PASSWORD")),
	}

	if caCert := elasticPackageGetEnv("CA_CERT"); caCert != "" {
		// caCert is the path to the CA certificate file
		pem, err := os.ReadFile(caCert)
		if err != nil {
			return nil, fmt.Errorf("failed to read certificate \"%s\": %w", caCert, err)
		}

		opts = append(opts, elasticsearch.WithCACert(pem))
	}

	client, err := elasticsearch.New(opts...)
	if err != nil {
		return nil, err
	}

	return &Elasticsearch{
		client: client,
	}, nil
}

// otelIndexTemplateSuffix is the suffix that Fleet adds to the name of the index templates of
// data streams that use OTel naming, so they don't share templates with ECS data streams that have
// the same type and dataset.
const otelIndexTemplateSuffix = ".otel"

// ResolveIndexTemplateName returns the name to use to look up the index template with the given name.
//
// Stacks released before Fleet added the ".otel" suffix to the name of the index templates of OTel
// data streams install them without it. The suite runs against both kinds of stacks, so when a
// template whose name ends with ".otel" is not found, it falls back to the same name without the
// suffix. Other names are returned as they are, so the assertions on ECS templates stay strict.
//
// TODO: remove the fallback once every stack that the suite runs against installs the suffixed
// name, otherwise a regression to the old name would go unnoticed. Tracked in
// https://github.com/elastic/ingest-dev/issues/11110.
func (es *Elasticsearch) ResolveIndexTemplateName(name string) (string, error) {
	exists, err := es.indexTemplateExists(name)
	if err != nil {
		return "", err
	}
	if exists || !strings.HasSuffix(name, otelIndexTemplateSuffix) {
		return name, nil
	}

	legacyName := strings.TrimSuffix(name, otelIndexTemplateSuffix)
	legacyExists, err := es.indexTemplateExists(legacyName)
	if err != nil {
		return "", err
	}
	if !legacyExists {
		return name, nil
	}

	log.Printf("index template %q not found, using %q, as this stack doesn't suffix OTel index templates", name, legacyName)
	return legacyName, nil
}

func (es *Elasticsearch) indexTemplateExists(name string) (bool, error) {
	resp, err := es.client.Indices.ExistsIndexTemplate(
		name,
		es.client.Indices.ExistsIndexTemplate.WithContext(context.TODO()),
	)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("checking index template %q: HTTP status code %d", name, resp.StatusCode)
	}
}

// IndexTemplate looks for an index template.
func (es *Elasticsearch) IndexTemplate(name string) (*IndexTemplate, error) {
	resp, err := es.client.Indices.GetIndexTemplate(
		es.client.Indices.GetIndexTemplate.WithContext(context.TODO()),
		es.client.Indices.GetIndexTemplate.WithName(name),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP status code %d", resp.StatusCode)
	}

	var templatesResponse struct {
		IndexTemplates []struct {
			IndexTemplate *IndexTemplate `json:"index_template"`
		} `json:"index_templates"`
	}
	err = newJSONDecoder(resp.Body).Decode(&templatesResponse)
	if err != nil {
		return nil, err
	}

	if n := len(templatesResponse.IndexTemplates); n != 1 {
		return nil, fmt.Errorf("one index template expected, found %d", n)
	}

	return templatesResponse.IndexTemplates[0].IndexTemplate, nil
}

// SimulateIndexTemplate simulates the instantiation of an index template, resolving its
// component templates.
func (es *Elasticsearch) SimulateIndexTemplate(name string) (*SimulatedIndexTemplate, error) {
	resp, err := es.client.Indices.SimulateTemplate(
		es.client.Indices.SimulateTemplate.WithName(name),
		es.client.Indices.SimulateTemplate.WithContext(context.TODO()),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP status code %d", resp.StatusCode)
	}

	var simulateResponse struct {
		Template *SimulatedIndexTemplate `json:"template"`
	}
	err = newJSONDecoder(resp.Body).Decode(&simulateResponse)
	if err != nil {
		return nil, err
	}
	if simulateResponse.Template == nil {
		return nil, errors.New("empty template simulated, something is wrong")
	}

	return simulateResponse.Template, nil
}

// TransformHasAlias checks whether a transform has the given alias configured
// in its dest.aliases definition. This verifies the configuration stored in
// Elasticsearch, not whether the alias exists as an index alias (which only
// happens after the transform runs and creates its destination index).
func (es *Elasticsearch) TransformHasAlias(transformID, aliasName string) error {
	resp, err := es.client.TransformGetTransform(
		es.client.TransformGetTransform.WithContext(context.TODO()),
		es.client.TransformGetTransform.WithTransformID(transformID),
	)
	if err != nil {
		return fmt.Errorf("failed to get transform %q: %w", transformID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("transform %q not found", transformID)
	}

	var response struct {
		Transforms []struct {
			Dest struct {
				Aliases []struct {
					Alias string `json:"alias"`
				} `json:"aliases"`
			} `json:"dest"`
		} `json:"transforms"`
	}
	if err := newJSONDecoder(resp.Body).Decode(&response); err != nil {
		return fmt.Errorf("failed to decode transform response: %w", err)
	}

	for _, transform := range response.Transforms {
		for _, alias := range transform.Dest.Aliases {
			if alias.Alias == aliasName {
				return nil
			}
		}
	}

	return fmt.Errorf("alias %q not found in transform %q configuration", aliasName, transformID)
}

// EsqlView checks whether an ES|QL view with the given name exists.
//
// NOTE: this function has not been tested against a real Elasticsearch cluster yet,
// since the scenario using it is skipped until ES|QL views can be installed
// (https://github.com/elastic/kibana/issues/244655).
func (es *Elasticsearch) EsqlView(name string) error {
	resp, err := es.client.EsqlGetView(
		es.client.EsqlGetView.WithContext(context.TODO()),
		es.client.EsqlGetView.WithName(name),
	)
	if err != nil {
		return fmt.Errorf("failed to get ES|QL view %q: %w", name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("ES|QL view %q not found", name)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status %d when getting ES|QL view %q", resp.StatusCode, name)
	}

	var response struct {
		Views []struct {
			Name string `json:"name"`
		} `json:"views"`
	}
	if err := newJSONDecoder(resp.Body).Decode(&response); err != nil {
		return fmt.Errorf("failed to decode ES|QL view response: %w", err)
	}

	for _, v := range response.Views {
		if v.Name == name {
			return nil
		}
	}
	return fmt.Errorf("ES|QL view %q not found in response", name)
}

func newJSONDecoder(r io.Reader) *json.Decoder {
	dec := json.NewDecoder(r)
	dec.UseNumber()
	return dec
}
