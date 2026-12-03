// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package apim_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/catalogmodelsource"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimclient "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/client"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/model"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/service"
	ghttp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/http"
)

func syncModelSource(base string, src *v1alpha1.CatalogModelSource) (*model.CatalogModelSourceState, error) {
	urls, err := apimclient.NewURLs(base, "/management", "/automation", "DEFAULT", "DEFAULT")
	if err != nil {
		return nil, err
	}
	httpClient, err := ghttp.NewNoAuthClient(context.Background())
	if err != nil {
		return nil, err
	}
	return service.NewCatalogModelSources(&apimclient.Client{HTTP: httpClient, URLs: urls}).CreateOrUpdate(src)
}

func newCatalogModelSource() *v1alpha1.CatalogModelSource {
	header := "x-api-key"
	return &v1alpha1.CatalogModelSource{
		ObjectMeta: metav1.ObjectMeta{Name: "anthropic", Namespace: "default"},
		Spec: v1alpha1.CatalogModelSourceSpec{
			Context: &refs.NamespacedName{Name: "dev-ctx"},
			Type: catalogmodelsource.Type{
				Name:    "Anthropic",
				Kind:    "anthropic",
				BaseURL: "https://api.anthropic.com",
				Format:  catalogmodelsource.FormatAnthropic,
				Auth: catalogmodelsource.Auth{
					Type:       catalogmodelsource.AuthTypeAPIKey,
					HeaderName: &header,
				},
			},
		},
	}
}

var _ = Describe("Catalog model source", func() {
	It("names the source llm.provider.<kind> and keeps the key out of the payload", func() {
		body := model.ToCatalogModelSourceBody(newCatalogModelSource())

		Expect(body.SourceKind).To(Equal("llm.provider.anthropic"))
		Expect(body.Definition.Type).To(Equal("llm-provider"))
		Expect(body.Definition.Name).To(Equal("Anthropic"))
		Expect(body.Definition.BaseURL).To(Equal("https://api.anthropic.com"))
		Expect(body.Definition.Format).To(Equal("ANTHROPIC"))
		Expect(body.Definition.AuthMethod.Type).To(Equal("API_KEY"))
		Expect(body.Definition.AuthMethod.HeaderName).To(Equal(new("x-api-key")))
	})

	It("creates the source when the catalog has none of that kind", func() {
		var mu sync.Mutex
		var calls []string
		var created map[string]any
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			calls = append(calls, r.Method+" "+r.URL.Path)
			body, _ := io.ReadAll(r.Body)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodGet && r.URL.Query().Get("sourceKind") != "":
				_, _ = w.Write([]byte(`{"data":[],"pagination":{"totalCount":0}}`))
			case r.Method == http.MethodPost:
				_ = json.Unmarshal(body, &created)
				created["id"] = "src-1"
				raw, _ := json.Marshal(created)
				_, _ = w.Write(raw)
			default:
				http.NotFound(w, r)
			}
		}))
		defer server.Close()

		state, err := syncModelSource(server.URL, newCatalogModelSource())
		Expect(err).NotTo(HaveOccurred())
		Expect(state.ID).To(Equal("src-1"))
		Expect(state.SourceKind).To(Equal("llm.provider.anthropic"))

		mu.Lock()
		defer mu.Unlock()
		Expect(calls).To(ContainElement(HavePrefix("POST ")))
		Expect(created["sourceKind"]).To(Equal("llm.provider.anthropic"))
	})

	It("updates the source the catalog already has for that kind", func() {
		const oldSource = `{"id":"src-9","sourceKind":"llm.provider.anthropic","definition":{"type":"llm-provider","name":"Old","baseUrl":"https://old.example","format":"ANTHROPIC","authMethod":{"type":"NONE"}}}`
		const newSource = `{"id":"src-9","sourceKind":"llm.provider.anthropic","definition":{"type":"llm-provider","name":"Anthropic","baseUrl":"https://api.anthropic.com","format":"ANTHROPIC","authMethod":{"type":"API_KEY","headerName":"x-api-key"}}}`
		var put bool
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodGet && r.URL.Query().Get("sourceKind") == "llm.provider.anthropic":
				_, _ = w.Write([]byte(`{"data":[` + oldSource + `]}`))
			case r.Method == http.MethodPut:
				put = true
				w.WriteHeader(http.StatusOK)
			case r.Method == http.MethodGet:
				if put {
					_, _ = w.Write([]byte(newSource))
					return
				}
				_, _ = w.Write([]byte(oldSource))
			default:
				http.NotFound(w, r)
			}
		}))
		defer server.Close()

		state, err := syncModelSource(server.URL, newCatalogModelSource())
		Expect(err).NotTo(HaveOccurred())
		Expect(put).To(BeTrue())
		Expect(state.ID).To(Equal("src-9"))
		Expect(state.Definition.Name).To(Equal("Anthropic"))
	})
})
