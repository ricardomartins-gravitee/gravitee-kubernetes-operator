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
	"strings"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	apimclient "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/client"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/service"
	ghttp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/http"
)

func newAim(base string) *service.Aim {
	urls, err := apimclient.NewURLs(base, "/management", "/automation", "DEFAULT", "DEFAULT")
	Expect(err).NotTo(HaveOccurred())
	httpClient, err := ghttp.NewNoAuthClient(context.Background())
	Expect(err).NotTo(HaveOccurred())
	return service.NewAim(&apimclient.Client{HTTP: httpClient, URLs: urls})
}

// aimServer records JSON writes and answers an empty page to every list.
func aimServer() (*httptest.Server, *sync.Mutex, *[]string, *map[string]map[string]any) {
	mu := &sync.Mutex{}
	calls := &[]string{}
	bodies := &map[string]map[string]any{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		*calls = append(*calls, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") != "" {
			_, _ = w.Write([]byte(`{"content":[]}`))
			return
		}
		switch r.Method {
		case http.MethodPost:
			if strings.HasSuffix(r.URL.Path, "/_deploy") || strings.HasSuffix(r.URL.Path, "/_undeploy") {
				w.WriteHeader(http.StatusOK)
				return
			}
			body := map[string]any{}
			if json.Valid(raw) {
				_ = json.Unmarshal(raw, &body)
			}
			if body["id"] == nil {
				body["id"] = "made"
			}
			body["version"] = float64(1)
			mu.Lock()
			(*bodies)[r.URL.Path] = body
			mu.Unlock()
			out, _ := json.Marshal(body)
			_, _ = w.Write(out)
		case http.MethodGet:
			mu.Lock()
			body := (*bodies)[strings.TrimSuffix(r.URL.Path, "/"+lastSegment(r.URL.Path))]
			mu.Unlock()
			if body == nil {
				http.NotFound(w, r)
				return
			}
			out, _ := json.Marshal(body)
			_, _ = w.Write(out)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	return server, mu, calls, bodies
}

func lastSegment(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

var _ = Describe("Agent Management resources", func() {
	It("creates a credential with a strategy and the default usage surfaces", func() {
		server, mu, _, bodies := aimServer()
		defer server.Close()

		item := &v1alpha1.CatalogCredential{
			ObjectMeta: metav1.ObjectMeta{Name: "ollama"},
			Spec: v1alpha1.CatalogCredentialSpec{
				Name: "ollama",
				Credentials: utils.ToGenericStringMap(map[string]interface{}{
					"type": "api-key", "apiKey": "secret",
				}),
			},
		}
		id, err := newAim(server.URL).SyncCatalogCredential(item)
		Expect(err).NotTo(HaveOccurred())
		Expect(id).To(Equal("made"))

		mu.Lock()
		defer mu.Unlock()
		var sent map[string]any
		for path, body := range *bodies {
			if strings.HasSuffix(path, "/auth-profiles") {
				sent = body
			}
		}
		Expect(sent["strategy"]).To(Equal("API_KEY"))
		Expect(sent["allowedUsageSurfaces"]).To(ConsistOf(
			"LLM_PROXY", "AI_WORKSPACE", "AGENT", "MCP_PROXY", "WORKFLOW_TOOL",
		))
	})

	It("stores a manual model under model.<slug>", func() {
		server, _, calls, bodies := aimServer()
		defer server.Close()

		item := &v1alpha1.CatalogModel{
			ObjectMeta: metav1.ObjectMeta{Name: "gemma"},
			Spec: v1alpha1.CatalogModelSpec{
				EntityID:     "gemma4-12b",
				ManualSource: new("desk"),
				Definition:   utils.ToGenericStringMap(map[string]interface{}{"name": "Gemma"}),
			},
		}
		id, err := newAim(server.URL).SyncCatalogModel(context.Background(), item)
		Expect(err).NotTo(HaveOccurred())
		Expect(id).To(Equal("made"))

		var model map[string]any
		for path, body := range *bodies {
			if strings.HasSuffix(path, "/catalog/models") {
				model = body
			}
		}
		Expect(model["entityId"]).To(Equal("gemma4-12b"))
		Expect(model["sourceId"]).To(Equal("made"))
		Expect(*calls).To(ContainElement(HavePrefix("POST ")))
	})

	It("creates a workspace budget in millionths of a dollar", func() {
		server, _, _, bodies := aimServer()
		defer server.Close()

		item := &v1alpha1.AiWorkspace{
			ObjectMeta: metav1.ObjectMeta{Name: "desk"},
			Spec: v1alpha1.AiWorkspaceSpec{
				Name:          "Front desk",
				DefaultBudget: v1alpha1.AiWorkspaceBudget{Name: "Default", Dollars: "5", Period: "MONTHLY"},
			},
		}
		_, err := newAim(server.URL).SyncAiWorkspace(item)
		Expect(err).NotTo(HaveOccurred())

		var sent map[string]any
		for path, body := range *bodies {
			if strings.HasSuffix(path, "/ai-workspaces") {
				sent = body
			}
		}
		budget := sent["defaultBudget"].(map[string]any)
		Expect(budget["costBudget"]).To(Equal(float64(5_000_000)))
	})

	It("writes a workspace component and its prices", func() {
		server, _, calls, _ := aimServer()
		defer server.Close()

		input, output := "200", "200"
		item := &v1alpha1.AiWorkspace{
			ObjectMeta: metav1.ObjectMeta{Name: "desk"},
			Spec: v1alpha1.AiWorkspaceSpec{
				Name:          "Front desk",
				DefaultBudget: v1alpha1.AiWorkspaceBudget{Name: "Default", Dollars: "5", Period: "DAY"},
				Components: []v1alpha1.AiWorkspaceComponent{{
					Name: "Ollama", Provider: "OPEN_AI_COMPATIBLE", Target: "http://ollama:11434/v1",
					Models: []v1alpha1.AiWorkspaceComponentModel{{
						Name: "gemma4:12b", InputPrice: &input, OutputPrice: &output,
					}},
				}},
			},
		}
		_, err := newAim(server.URL).SyncAiWorkspace(item)
		Expect(err).NotTo(HaveOccurred())
		Expect(*calls).To(ContainElement(ContainSubstring("/models/_bulk")))
	})

	It("deploys a guardrail after writing its policies", func() {
		server, _, calls, _ := aimServer()
		defer server.Close()

		item := &v1alpha1.Guardrail{
			ObjectMeta: metav1.ObjectMeta{Name: "redact"},
			Spec: v1alpha1.GuardrailSpec{
				Name:  "Redact",
				Phase: "REQUEST",
				Policies: []v1alpha1.GuardrailPolicy{{
					Name: "redact", Policy: "redact-secrets",
				}},
			},
		}
		id, err := newAim(server.URL).SyncGuardrail(context.Background(), item)
		Expect(err).NotTo(HaveOccurred())
		Expect(id).To(Equal("made"))
		Expect(*calls).To(ContainElement(HaveSuffix("/_deploy")))
	})

	It("uploads a skill as a zip", func() {
		server, _, calls, _ := aimServer()
		defer server.Close()

		item := &v1alpha1.CatalogSkill{
			ObjectMeta: metav1.ObjectMeta{Name: "book"},
			Spec: v1alpha1.CatalogSkillSpec{
				Name:  "book-a-room",
				Files: map[string]string{"SKILL.md": "---\nname: book-a-room\n---\n"},
			},
		}
		id, err := newAim(server.URL).SyncCatalogSkill(item)
		Expect(err).NotTo(HaveOccurred())
		Expect(id).To(Equal("made"))
		Expect(item.Status.Digest).NotTo(BeEmpty())
		Expect(*calls).To(ContainElement(HaveSuffix("/catalog/skills")))
	})
})

var _ = Describe("MCP proxy gamma fields", func() {
	It("writes protocol versions and human approval beside the automation payload", func() {
		var calls []string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls = append(calls, r.Method+" "+r.URL.Path)
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		urls, err := apimclient.NewURLs(server.URL, "/management", "/automation", "DEFAULT", "DEFAULT")
		Expect(err).NotTo(HaveOccurred())
		httpClient, err := ghttp.NewNoAuthClient(context.Background())
		Expect(err).NotTo(HaveOccurred())
		proxies := service.NewMcpProxies(&apimclient.Client{HTTP: httpClient, URLs: urls})

		enabled := true
		proxy := &v1alpha1.McpProxy{}
		proxy.Status.ID = "api-1"
		proxy.Spec.SupportedProtocolVersions = []string{"2025-11-25"}
		proxy.Spec.HumanApproval = &enabled
		Expect(proxies.ApplyGamma(proxy)).To(Succeed())
		Expect(calls).To(ContainElement(HaveSuffix("/mcp-proxies/api-1/protocol-versions")))
		Expect(calls).To(ContainElement(HaveSuffix("/mcp-proxies/api-1/human-approval")))
	})
})
