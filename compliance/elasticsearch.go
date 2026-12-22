// Copyright Elasticsearch B.V. and/or licensed to Elasticsearch B.V. under one
// or more contributor license agreements. Licensed under the Elastic License;
// you may not use this file except in compliance with the Elastic License.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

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

// IndexSampleLogEvent indexes one minimal log document into dataStream with refresh=true,
// triggering any pending lazy rollover before checking the active write index.
func (es *Elasticsearch) IndexSampleLogEvent(dataStream string) error {
	doc, err := json.Marshal(map[string]any{
		"@timestamp": time.Now().UTC().Format(time.RFC3339Nano),
		"message":    "compliance probe",
	})
	if err != nil {
		return err
	}

	resp, err := es.client.Index(
		dataStream,
		bytes.NewReader(doc),
		es.client.Index.WithContext(context.TODO()),
		es.client.Index.WithOpType("create"),
		es.client.Index.WithRefresh("true"),
	)
	if err != nil {
		return fmt.Errorf("failed to index event into %q: %w", dataStream, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected HTTP status %d indexing into %q: %s", resp.StatusCode, dataStream, string(body))
	}
	return nil
}

// ActiveWriteIndexMode returns the index_mode of the last (active write) backing index of dataStream.
func (es *Elasticsearch) ActiveWriteIndexMode(dataStream string) (string, error) {
	resp, err := es.client.Indices.GetDataStream(
		es.client.Indices.GetDataStream.WithContext(context.TODO()),
		es.client.Indices.GetDataStream.WithName(dataStream),
	)
	if err != nil {
		return "", fmt.Errorf("failed to get data stream %q: %w", dataStream, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("unexpected HTTP status %d getting data stream %q: %s", resp.StatusCode, dataStream, string(body))
	}

	var payload struct {
		DataStreams []struct {
			Name            string `json:"name"`
			RolloverOnWrite bool   `json:"rollover_on_write"`
			Indices         []struct {
				IndexName string `json:"index_name"`
				IndexMode string `json:"index_mode"`
			} `json:"indices"`
		} `json:"data_streams"`
	}
	if err := newJSONDecoder(resp.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("failed to decode data stream %q response: %w", dataStream, err)
	}

	for _, ds := range payload.DataStreams {
		if ds.Name == dataStream {
			if ds.RolloverOnWrite {
				return "", fmt.Errorf("data stream %q still has a pending lazy rollover", dataStream)
			}
			if len(ds.Indices) == 0 || ds.Indices[len(ds.Indices)-1].IndexName == "" {
				return "", fmt.Errorf("data stream %q has no backing write index", dataStream)
			}
			return ds.Indices[len(ds.Indices)-1].IndexMode, nil
		}
	}
	return "", fmt.Errorf("data stream %q not found in response", dataStream)
}

// DeleteDataStream deletes dataStream if it exists.
func (es *Elasticsearch) DeleteDataStream(dataStream string) error {
	resp, err := es.client.Indices.DeleteDataStream(
		[]string{dataStream},
		es.client.Indices.DeleteDataStream.WithContext(context.TODO()),
	)
	if err != nil {
		return fmt.Errorf("failed to delete data stream %q: %w", dataStream, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusOK {
		return nil
	}
	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("unexpected HTTP status %d deleting data stream %q: %s", resp.StatusCode, dataStream, string(body))
}
