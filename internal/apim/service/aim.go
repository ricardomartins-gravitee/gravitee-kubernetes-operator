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

package service

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"mime/multipart"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/am"
	apimclient "github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim/client"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	ghttp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/http"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
	corev1 "k8s.io/api/core/v1"
	ktypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// usageSurfaces is what a credential may be used for when the spec does not name them.
// A platform that requires the field refuses a create without it.
var usageSurfaces = []string{"LLM_PROXY", "AI_WORKSPACE", "AGENT", "MCP_PROXY", "WORKFLOW_TOOL"}

// Aim reconciles Agent Management kinds the Automation API does not serve.
// Each one is found by a stable field, then stored by the id from the last sync.
type Aim struct {
	*apimclient.Client
}

func NewAim(client *apimclient.Client) *Aim {
	return &Aim{Client: client}
}

func (a *Aim) SyncCatalogModel(ctx context.Context, item *v1alpha1.CatalogModel) (string, error) {
	sourceID, err := a.catalogSource(ctx, item, item.Spec.SourceRef, item.Spec.ManualSource)
	if err != nil {
		return "", err
	}
	body := map[string]any{
		"sourceId":   sourceID,
		"entityId":   item.Spec.EntityID,
		"definition": object(item.Spec.Definition),
	}
	return a.upsert(a.GammaAimTarget, "catalog/models", item.Status.ID, func(row map[string]any) bool {
		return text(row["sourceId"]) == sourceID && modelEntity(text(row["entityId"]), item.Spec.EntityID)
	}, body)
}

func (a *Aim) DeleteCatalogModel(id string) error {
	return a.remove(a.GammaAimTarget, "catalog/models", id)
}

func (a *Aim) SyncCatalogCredential(item *v1alpha1.CatalogCredential) (string, error) {
	create, update, err := credentialBodies(item)
	if err != nil {
		return "", err
	}
	current, err := a.one(a.GammaAimTarget, "auth-profiles", item.Status.ID, func(row map[string]any) bool {
		return text(row["name"]) == item.Spec.Name
	})
	if err != nil {
		return "", err
	}
	if current != nil {
		return a.put(a.GammaAimTarget, "auth-profiles", idOf(current), update)
	}
	return a.post(a.GammaAimTarget, "auth-profiles", create)
}

func (a *Aim) DeleteCatalogCredential(id string) error {
	return a.remove(a.GammaAimTarget, "auth-profiles", id)
}

func (a *Aim) SyncAimProvider(ctx context.Context, item *v1alpha1.AimProvider) (string, error) {
	body := map[string]any{
		"name":       item.Spec.Name,
		"slug":       item.Spec.Slug,
		"visibility": "RESTRICTED",
		"connection": object(item.Spec.Connection),
		"models":     providerModels(item.Spec.Models),
	}
	if item.Spec.Visibility != nil && *item.Spec.Visibility != "" {
		body["visibility"] = *item.Spec.Visibility
	}
	if item.Spec.CredentialRef != nil {
		id, err := credentialID(ctx, item, item.Spec.CredentialRef)
		if err != nil {
			return "", err
		}
		body["authProfileId"] = id
	}
	return a.upsert(a.GammaAimTarget, "providers", item.Status.ID, func(row map[string]any) bool {
		return text(row["slug"]) == item.Spec.Slug
	}, body)
}

func (a *Aim) DeleteAimProvider(id string) error {
	return a.remove(a.GammaAimTarget, "providers", id)
}

func (a *Aim) SyncCatalogKnowledge(ctx context.Context, item *v1alpha1.CatalogKnowledge) (string, error) {
	sourceID, err := a.catalogSource(ctx, item, item.Spec.SourceRef, item.Spec.ManualSource)
	if err != nil {
		return "", err
	}
	definition := map[string]any{
		"name": item.Spec.Name, "type": "document.inline", "content": item.Spec.Content,
	}
	if item.Spec.Description != nil {
		definition["description"] = *item.Spec.Description
	}
	body := map[string]any{"sourceId": sourceID, "entityId": item.Spec.EntityID, "definition": definition}
	return a.upsert(a.GammaAimTarget, "catalog/knowledge", item.Status.ID, func(row map[string]any) bool {
		return text(row["entityId"]) == "knowledge."+item.Spec.EntityID || text(row["entityId"]) == item.Spec.EntityID
	}, body)
}

func (a *Aim) DeleteCatalogKnowledge(id string) error {
	return a.remove(a.GammaAimTarget, "catalog/knowledge", id)
}

func (a *Aim) SyncCatalogAgent(ctx context.Context, item *v1alpha1.CatalogAgent) (string, error) {
	sourceID, err := a.catalogSource(ctx, item, item.Spec.SourceRef, item.Spec.ManualSource)
	if err != nil {
		return "", err
	}
	definition := object(item.Spec.Definition)
	origin := "CUSTOM"
	if item.Spec.FromCard != nil && *item.Spec.FromCard {
		parsed, err := a.parseCard(definition)
		if err != nil {
			return "", err
		}
		definition, origin = parsed, "AGENT_CARD"
	}
	body := map[string]any{
		"sourceId":   sourceID,
		"entityId":   item.Spec.EntityID,
		"definition": definition,
		"origin":     origin,
	}
	if item.Spec.Origin != nil && *item.Spec.Origin != "" {
		body["origin"] = *item.Spec.Origin
	}
	if item.Spec.RiskClassification != nil && *item.Spec.RiskClassification != "" {
		body["riskClassification"] = strings.ToUpper(*item.Spec.RiskClassification)
	}
	if item.Spec.Metadata != nil && len(item.Spec.Metadata.Object) > 0 {
		body["metadata"] = item.Spec.Metadata.Object
	}
	id, err := a.upsert(a.GammaAimTarget, "catalog/agents", item.Status.ID, func(row map[string]any) bool {
		return text(row["entityId"]) == "agent."+item.Spec.EntityID || text(row["entityId"]) == item.Spec.EntityID
	}, body)
	if err != nil {
		return "", err
	}
	appID, err := a.linkAgent(ctx, item, id)
	if err != nil {
		return "", err
	}
	if err := a.grantAccess(ctx, item, appID); err != nil {
		return "", err
	}
	return id, nil
}

func (a *Aim) DeleteCatalogAgent(id string) error {
	return a.remove(a.GammaAimTarget, "catalog/agents", id)
}

func (a *Aim) SyncCatalogSkill(item *v1alpha1.CatalogSkill) (string, error) {
	digest := skillDigest(item.Spec.Files)
	if item.Status.ID != "" && item.Status.Digest == digest {
		if _, err := a.get(a.GammaAimTarget, "catalog/skills", item.Status.ID); err == nil {
			return item.Status.ID, nil
		} else if !gerrors.IsNotFound(err) {
			return "", err
		}
	}
	current, err := a.one(a.GammaAimTarget, "catalog/skills", "", func(row map[string]any) bool {
		return text(row["entityId"]) == "skill."+item.Spec.Name
	})
	if err != nil {
		return "", err
	}
	if current != nil {
		if err := a.remove(a.GammaAimTarget, "catalog/skills", idOf(current)); err != nil {
			return "", err
		}
	}
	pack, err := skillPackage(item.Spec.Name, item.Spec.Files)
	if err != nil {
		return "", err
	}
	body, contentType, err := skillMultipart(item.Spec.Name, pack)
	if err != nil {
		return "", err
	}
	created := map[string]any{}
	url := a.GammaAimTarget("catalog/skills").String()
	if err := a.HTTP.PostReader(url, body, contentType, &created); err != nil {
		return "", err
	}
	item.Status.Digest = digest
	id := idOf(created)
	if id == "" {
		return "", fmt.Errorf("Agent Management did not return an id for skill %s", item.Spec.Name)
	}
	return id, nil
}

func (a *Aim) DeleteCatalogSkill(id string) error {
	return a.remove(a.GammaAimTarget, "catalog/skills", id)
}

func (a *Aim) SyncAiWorkspace(item *v1alpha1.AiWorkspace) (string, error) {
	version := "1.0"
	if item.Spec.Version != nil && *item.Spec.Version != "" {
		version = *item.Spec.Version
	}
	budget, err := budgetBody(item.Spec.DefaultBudget)
	if err != nil {
		return "", err
	}
	current, err := a.one(a.GammaAimTarget, "ai-workspaces", item.Status.ID, func(row map[string]any) bool {
		return text(row["name"]) == item.Spec.Name
	})
	if err != nil {
		return "", err
	}
	if current == nil {
		body := map[string]any{"name": item.Spec.Name, "version": version, "defaultBudget": budget}
		if item.Spec.Description != nil {
			body["description"] = *item.Spec.Description
		}
		id, err := a.post(a.GammaAimTarget, "ai-workspaces", body)
		if err != nil {
			return "", err
		}
		if err := a.syncBudgets(id, item.Spec.Budgets); err != nil {
			return "", err
		}
		return id, a.syncWorkspaceRest(id, item)
	}
	id := idOf(current)
	body := map[string]any{"name": item.Spec.Name, "version": version, "tags": item.Spec.Tags}
	if item.Spec.Description != nil {
		body["description"] = *item.Spec.Description
	}
	if body["tags"] == nil {
		body["tags"] = []string{}
	}
	if _, err := a.put(a.GammaAimTarget, "ai-workspaces", id, body); err != nil {
		return "", err
	}
	if err := a.syncBudgets(id, item.Spec.Budgets); err != nil {
		return "", err
	}
	return id, a.syncWorkspaceRest(id, item)
}

func (a *Aim) syncBudgets(id string, budgets []v1alpha1.AiWorkspaceBudget) error {
	if len(budgets) == 0 {
		return nil
	}
	path := "ai-workspaces/" + id + "/budgets"
	rows, err := a.list(a.GammaAimTarget, path, nil)
	if err != nil {
		return err
	}
	held := map[string]string{}
	for _, row := range rows {
		held[text(row["name"])] = idOf(row)
	}
	for _, budget := range budgets {
		body, err := budgetBody(budget)
		if err != nil {
			return err
		}
		body["name"] = budget.Name
		if existing, ok := held[budget.Name]; ok {
			if _, err := a.put(a.GammaAimTarget, path, existing, body); err != nil {
				return err
			}
			continue
		}
		if _, err := a.post(a.GammaAimTarget, path, body); err != nil {
			return err
		}
	}
	return nil
}

func (a *Aim) syncWorkspaceRest(id string, item *v1alpha1.AiWorkspace) error {
	if err := a.syncComponents(id, item.Spec.Components); err != nil {
		return err
	}
	if item.Spec.Analytics != nil {
		url := a.GammaAimTarget("ai-workspaces").WithPath(id, "analytics").String()
		if err := a.HTTP.Put(url, map[string]any{"analytics": object(item.Spec.Analytics)}, nil); err != nil {
			return err
		}
	}
	return a.syncMembers(id, item)
}

func (a *Aim) syncComponents(id string, components []v1alpha1.AiWorkspaceComponent) error {
	if len(components) == 0 {
		return nil
	}
	path := "ai-workspaces/" + id + "/models"
	live, err := a.list(a.GammaAimTarget, path, nil)
	if err != nil {
		return err
	}
	for _, component := range components {
		wanted, err := componentBody(component)
		if err != nil {
			return err
		}
		var found map[string]any
		for _, row := range live {
			if text(row["name"]) == component.Name {
				found = row
				break
			}
		}
		if found != nil {
			continue
		}
		url := a.GammaAimTarget(path + "/_bulk").String()
		if err := a.HTTP.Post(url, []any{wanted}, nil); err != nil {
			return err
		}
	}
	return nil
}

func componentBody(component v1alpha1.AiWorkspaceComponent) (map[string]any, error) {
	policy := "PREFIXED_BOTH"
	if component.PrefixPolicy != nil && *component.PrefixPolicy != "" {
		policy = *component.PrefixPolicy
	}
	models := make([]any, 0, len(component.Models))
	for _, model := range component.Models {
		row := map[string]any{"name": model.Name, "aliases": model.Aliases}
		if row["aliases"] == nil {
			row["aliases"] = []string{}
		}
		if model.InputPrice != nil {
			price, err := strconv.ParseFloat(*model.InputPrice, 64)
			if err != nil {
				return nil, fmt.Errorf("component %s model %s inputPrice: %w", component.Name, model.Name, err)
			}
			row["inputPrice"] = price
		}
		if model.OutputPrice != nil {
			price, err := strconv.ParseFloat(*model.OutputPrice, 64)
			if err != nil {
				return nil, fmt.Errorf("component %s model %s outputPrice: %w", component.Name, model.Name, err)
			}
			row["outputPrice"] = price
		}
		models = append(models, row)
	}
	return map[string]any{
		"name": component.Name, "provider": component.Provider, "target": component.Target,
		"authentication": map[string]any{"type": "NONE"},
		"models":         models,
		"modelGovernance": map[string]any{
			"aliasOnly": false, "modelPattern": "",
			"prefixPolicy": map[string]any{"policy": policy},
		},
	}, nil
}

func (a *Aim) syncMembers(id string, item *v1alpha1.AiWorkspace) error {
	if len(item.Spec.Members) == 0 {
		return nil
	}
	budgets, err := a.list(a.GammaAimTarget, "ai-workspaces/"+id+"/budgets", nil)
	if err != nil {
		return err
	}
	budgetID := map[string]string{}
	for _, row := range budgets {
		budgetID[text(row["name"])] = idOf(row)
	}
	if item.Spec.DefaultBudget.Name != "" {
		if _, ok := budgetID[item.Spec.DefaultBudget.Name]; !ok && len(budgets) == 1 {
			budgetID[item.Spec.DefaultBudget.Name] = idOf(budgets[0])
		}
	}
	members, err := a.list(a.GammaAimTarget, "ai-workspaces/"+id+"/users", nil)
	if err != nil {
		return err
	}
	for _, member := range item.Spec.Members {
		budget := budgetID[member.Budget]
		if budget == "" {
			return fmt.Errorf("workspace %s has no budget %s", item.Spec.Name, member.Budget)
		}
		userID, err := a.platformUser(member)
		if err != nil {
			return err
		}
		if userID == "" {
			continue
		}
		var held map[string]any
		for _, row := range members {
			if text(row["userId"]) == userID {
				held = row
				break
			}
		}
		if held != nil && text(held["budgetId"]) == budget {
			continue
		}
		if held == nil {
			if _, err := a.post(a.GammaAimTarget, "ai-workspaces/"+id+"/users", map[string]any{
				"userId": userID, "budgetId": budget,
			}); err != nil {
				return err
			}
			continue
		}
		if _, err := a.put(a.GammaAimTarget, "ai-workspaces/"+id+"/users", text(held["subscriptionId"]), map[string]any{
			"budgetId": budget,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (a *Aim) platformUser(member v1alpha1.AiWorkspaceMember) (string, error) {
	source := "gravitee"
	if member.Source != nil && *member.Source != "" {
		source = *member.Source
	}
	rows, err := a.list(a.OrgTarget, "users", map[string]string{"q": member.SourceID})
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		if text(row["source"]) == source && text(row["sourceId"]) == member.SourceID {
			return idOf(row), nil
		}
	}
	if source != "gravitee" {
		if member.Optional != nil && *member.Optional {
			return "", nil
		}
		return "", fmt.Errorf("user %s (%s) is not known to the platform", member.SourceID, source)
	}
	body := map[string]any{
		"source": source, "sourceId": member.SourceID, "service": false,
		"firstname": textPtr(member.FirstName), "lastname": textPtr(member.LastName), "email": textPtr(member.Email),
	}
	return a.post(a.OrgTarget, "users", body)
}

func textPtr(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func (a *Aim) alignSecondary(api string, wanted map[string]bool) error {
	if len(wanted) == 0 {
		return nil
	}
	current := map[string]any{}
	url := a.EnvV2Target("apis").WithPath(api).String()
	if err := a.HTTP.Get(url, &current); err != nil {
		return err
	}
	changed := false
	groups, _ := current["endpointGroups"].([]any)
	for _, group := range groups {
		row, _ := group.(map[string]any)
		endpoints, _ := row["endpoints"].([]any)
		for _, endpoint := range endpoints {
			item, _ := endpoint.(map[string]any)
			flag, ok := wanted[text(item["name"])]
			if !ok {
				continue
			}
			set, _ := item["secondary"].(bool)
			if set == flag {
				continue
			}
			item["secondary"] = flag
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return a.HTTP.Put(url, current, nil)
}

func (a *Aim) DeleteAiWorkspace(id string) error {
	return a.remove(a.GammaAimTarget, "ai-workspaces", id)
}

func (a *Aim) SyncGuardrail(ctx context.Context, item *v1alpha1.Guardrail) (string, error) {
	body := guardrailBody(item)
	current, err := a.one(a.GammaEnvTarget, "guardrails", item.Status.ID, func(row map[string]any) bool {
		return text(row["name"]) == item.Spec.Name
	})
	if err != nil {
		return "", err
	}
	var id string
	if current == nil {
		create := map[string]any{}
		for key, value := range body {
			if key != "policies" {
				create[key] = value
			}
		}
		id, err = a.post(a.GammaEnvTarget, "guardrails", create)
		if err != nil {
			return "", err
		}
		current, err = a.get(a.GammaEnvTarget, "guardrails", id)
		if err != nil {
			return "", err
		}
	} else {
		id = idOf(current)
	}
	url := a.GammaEnvTarget("guardrails").WithPath(id)
	match := quotedVersion(current)
	if err := a.HTTP.Put(url.String(), body, nil, func(req *http.Request) {
		req.Header.Set("If-Match", match)
	}); err != nil {
		return "", err
	}
	if err := a.HTTP.Post(url.WithPath("_deploy").String(), map[string]any{}, nil); err != nil {
		return "", err
	}
	if err := a.attachGuardrail(ctx, item, id); err != nil {
		return "", err
	}
	return id, nil
}

func (a *Aim) attachGuardrail(ctx context.Context, item *v1alpha1.Guardrail, id string) error {
	phase := strings.ToLower(item.Spec.Phase)
	if phase == "" {
		phase = "request"
	}
	for i := range item.Spec.ProxyRefs {
		apiID, err := apiID(ctx, item, &item.Spec.ProxyRefs[i])
		if err != nil {
			return err
		}
		path := a.GammaAimTarget("llm-proxies").WithPath(apiID, "guardrails")
		current := map[string]any{}
		if err := a.HTTP.Get(path.String(), &current); err != nil {
			if gerrors.IsNotFound(err) {
				continue
			}
			return err
		}
		next := map[string]any{}
		for _, key := range []string{"request", "response"} {
			ids := stringList(current[key])
			kept := make([]string, 0, len(ids))
			for _, held := range ids {
				if held != id {
					kept = append(kept, held)
				}
			}
			if key == phase {
				kept = append(kept, id)
			}
			next[key] = kept
		}
		if err := a.HTTP.Put(path.String(), next, nil); err != nil {
			return err
		}
	}
	return nil
}

func (a *Aim) DeleteGuardrail(id string) error {
	if id == "" {
		return nil
	}
	url := a.GammaEnvTarget("guardrails").WithPath(id)
	if err := a.HTTP.Post(url.WithPath("_undeploy").String(), map[string]any{}, nil); err != nil && !gerrors.IsNotFound(err) {
		return err
	}
	current, err := a.get(a.GammaEnvTarget, "guardrails", id)
	if gerrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return a.HTTP.Delete(url.String(), nil, func(req *http.Request) {
		req.Header.Set("If-Match", quotedVersion(current))
	})
}

func (a *Aim) SyncApprovalRule(item *v1alpha1.ApprovalRule) (string, error) {
	body := map[string]any{}
	for key, value := range object(item.Spec.Rule) {
		body[key] = value
	}
	body["name"] = item.Spec.Name
	if item.Spec.Enabled != nil {
		body["enabled"] = *item.Spec.Enabled
	}
	return a.upsert(a.GammaAimTarget, "approval-rules", item.Status.ID, func(row map[string]any) bool {
		return text(row["name"]) == item.Spec.Name
	}, body)
}

func (a *Aim) DeleteApprovalRule(id string) error {
	return a.remove(a.GammaAimTarget, "approval-rules", id)
}

func (a *Aim) SyncAimDashboard(item *v1alpha1.AimDashboard) (string, error) {
	body := map[string]any{
		"id":        item.Spec.DashboardID,
		"title":     item.Spec.Title,
		"filters":   object(item.Spec.Filters),
		"timeRange": object(item.Spec.TimeRange),
		"widgets":   widgetList(item.Spec.Widgets),
		"module":    "aim",
	}
	if item.Spec.Description != nil {
		body["description"] = *item.Spec.Description
	}
	if item.Spec.Module != nil && *item.Spec.Module != "" {
		body["module"] = *item.Spec.Module
	}
	current, err := a.one(a.GammaObservabilityTarget, "dashboards", item.Status.ID, func(row map[string]any) bool {
		return text(row["id"]) == item.Spec.DashboardID
	})
	if err != nil {
		return "", err
	}
	if current == nil {
		return a.post(a.GammaObservabilityTarget, "dashboards", body)
	}
	id := idOf(current)
	if id == "" {
		id = item.Spec.DashboardID
	}
	url := a.GammaObservabilityTarget("dashboards").WithPath(id)
	if err := a.HTTP.Put(url.String(), body, nil, func(req *http.Request) {
		req.Header.Set("If-Match", "*")
	}); err != nil {
		return "", err
	}
	return id, nil
}

func (a *Aim) DeleteAimDashboard(id string) error {
	return a.remove(a.GammaObservabilityTarget, "dashboards", id)
}

func (a *Aim) SyncLlmProxyCatalog(ctx context.Context, item *v1alpha1.LlmProxyCatalog) (string, error) {
	api, err := apiID(ctx, item, &item.Spec.APIRef)
	if err != nil {
		return "", err
	}
	providers := make([]any, 0, len(item.Spec.Providers))
	secondary := map[string]bool{}
	for i := range item.Spec.Providers {
		provider := item.Spec.Providers[i]
		source, err := modelSourceID(ctx, item, &provider.SourceRef)
		if err != nil {
			return "", err
		}
		if provider.Secondary != nil {
			secondary[source] = *provider.Secondary
		}
		models := make([]any, 0, len(provider.Models))
		for j := range provider.Models {
			model, err := catalogModelID(ctx, item, &provider.Models[j].ModelRef)
			if err != nil {
				return "", err
			}
			entry := map[string]any{"catalogId": model, "aliases": provider.Models[j].Aliases}
			if entry["aliases"] == nil {
				entry["aliases"] = []string{}
			}
			if provider.Models[j].ParametersOverride != nil {
				entry["parametersOverride"] = *provider.Models[j].ParametersOverride
			}
			models = append(models, entry)
		}
		providers = append(providers, map[string]any{
			"kind":            "catalog",
			"catalogSourceId": source,
			"credentials":     object(provider.Credentials),
			"models":          models,
		})
	}
	url := a.GammaAimTarget("llm-proxies").WithPath(api, "providers")
	if err := a.HTTP.Put(url.String(), map[string]any{"providers": providers}, nil); err != nil {
		return "", err
	}
	if err := a.alignSecondary(api, secondary); err != nil {
		return "", err
	}
	if item.Spec.Deploy == nil || *item.Spec.Deploy {
		deploy := a.EnvV2Target("apis").WithPath(api, "deployments")
		if err := a.HTTP.Post(deploy.String(), map[string]any{"deploymentLabel": "gravitee-kubernetes-operator"}, nil); err != nil {
			return "", err
		}
	}
	return api, nil
}

func (a *Aim) DeleteLlmProxyCatalog(string) error {
	// The API itself is an ApiV4Definition. Clearing its catalog providers would drop a routing
	// someone else may have edited, so deleting this resource leaves the proxy as it is.
	return nil
}

func (a *Aim) SyncAimAccessLink(ctx context.Context, item *v1alpha1.AimAccessLink) (string, error) {
	domain, org, env, err := domainIdentity(ctx, item.Namespace, &item.Spec.DomainRef)
	if err != nil {
		return "", err
	}
	wanted := map[string]any{
		"baseUrl":           item.Spec.BaseURL,
		"amOrganizationId":  org,
		"environmentId":     env,
		"defaultDomainId":   domain.Status.Key,
		"defaultDomainHrid": domain.Spec.Name,
		"gatewayUrl":        item.Spec.GatewayURL,
	}
	if wanted["defaultDomainHrid"] == "" {
		wanted["defaultDomainHrid"] = domain.Name
	}
	current := map[string]any{}
	if err := a.HTTP.Get(a.GammaPlatformTarget("am/am-config").String(), &current); err != nil && !gerrors.IsNotFound(err) {
		return "", err
	}
	hasToken, _ := current["hasAccessToken"].(bool)
	body := wanted
	if !hasToken {
		var token string
		var err error
		switch {
		case item.Spec.TokenSecretRef != nil:
			token, err = secretKey(ctx, item, item.Spec.TokenSecretRef, "bearerToken")
		case item.Spec.ServiceAccount != nil && *item.Spec.ServiceAccount != "":
			token, err = am.ServiceAccountToken(ctx, item.Namespace, &item.Spec.DomainRef, *item.Spec.ServiceAccount)
		default:
			err = fmt.Errorf("aim access link %s: Gamma has no AM token, set tokenSecretRef or serviceAccount", item.Name)
		}
		if err != nil {
			return "", err
		}
		body = map[string]any{}
		for key, value := range wanted {
			body[key] = value
		}
		body["serviceAccountAccessToken"] = token
		result := map[string]any{}
		if err := a.HTTP.Post(a.GammaPlatformTarget("am/am-config/_test").String(), body, &result); err != nil {
			return "", err
		}
		if ok, _ := result["ok"].(bool); !ok {
			return "", fmt.Errorf("Gamma cannot reach Access Management: %v", result["message"])
		}
	}
	if err := a.HTTP.Put(a.GammaPlatformTarget("am/am-config").String(), body, nil); err != nil {
		return "", err
	}
	return domain.Status.Key, nil
}

func (a *Aim) DeleteAimAccessLink(string) error {
	// Gamma has no API that removes the link. Deleting the resource leaves the link in place.
	return nil
}

func (a *Aim) parseCard(definition map[string]any) (map[string]any, error) {
	raw, err := json.Marshal(definition)
	if err != nil {
		return nil, err
	}
	parsed := map[string]any{}
	url := a.GammaAimTarget("catalog/agents/_parseCard").String()
	if err := a.HTTP.Post(url, map[string]any{"card": string(raw)}, &parsed); err != nil {
		return nil, err
	}
	if name, _ := parsed["name"].(string); name == "" {
		return definition, nil
	}
	return parsed, nil
}

func (a *Aim) linkAgent(ctx context.Context, item *v1alpha1.CatalogAgent, id string) (string, error) {
	ident := item.Spec.Identity
	if ident == nil {
		return "", nil
	}
	url := a.GammaAimTarget("catalog/agents").WithPath(id, "identity")
	if ident.ProviderID != nil && ident.ClientID != nil {
		created := map[string]any{}
		err := a.HTTP.Post(url.String(), map[string]any{
			"providerId": *ident.ProviderID, "clientId": *ident.ClientID,
		}, &created)
		if err := ignoreStatus(err, http.StatusConflict); err != nil {
			return "", err
		}
		return applicationOf(created), nil
	}
	identityID := ""
	if ident.IdentityID != nil {
		identityID = *ident.IdentityID
	}
	if identityID == "" && ident.ClientID != nil && ident.DomainRef != nil {
		var err error
		identityID, err = am.ApplicationID(ctx, item.Namespace, ident.DomainRef, *ident.ClientID)
		if err != nil {
			return "", err
		}
	}
	if identityID == "" {
		return "", fmt.Errorf("agent %s identity needs identityId, clientId with domainRef, or providerId with clientId", item.Name)
	}
	current := map[string]any{}
	if err := a.HTTP.Get(url.String(), &current); err == nil && text(current["identityId"]) == identityID {
		return applicationOf(current), nil
	}
	created := map[string]any{}
	link := url.WithPath("access-management", "_link")
	err := a.HTTP.Post(link.String(), map[string]any{"identityId": identityID}, &created)
	if err := ignoreStatus(err, http.StatusConflict); err != nil {
		return "", err
	}
	if applicationOf(created) != "" {
		return applicationOf(created), nil
	}
	if err := a.HTTP.Get(url.String(), &current); err != nil {
		return "", err
	}
	return applicationOf(current), nil
}

func applicationOf(row map[string]any) string {
	app, _ := row["application"].(map[string]any)
	if id := text(app["id"]); id != "" {
		return id
	}
	return text(row["applicationId"])
}

func (a *Aim) grantAccess(ctx context.Context, item *v1alpha1.CatalogAgent, appID string) error {
	if len(item.Spec.Access) == 0 {
		return nil
	}
	if appID == "" {
		return fmt.Errorf("agent %s access needs the application its identity link creates", item.Name)
	}
	for i := range item.Spec.Access {
		access := &item.Spec.Access[i]
		api, err := apiID(ctx, item, &access.APIRef)
		if err != nil {
			return err
		}
		plan, err := a.publishedPlan(api, access.Plan)
		if err != nil {
			return err
		}
		sub, err := a.heldSubscription(api, appID, plan)
		if err != nil {
			return err
		}
		if sub == nil {
			created := map[string]any{}
			url := a.EnvV2Target("apis").WithPath(api, "subscriptions").String()
			if err := a.HTTP.Post(url, map[string]any{"applicationId": appID, "planId": plan}, &created); err != nil {
				return err
			}
			sub = created
		}
		subID := idOf(sub)
		if text(sub["status"]) == "PENDING" {
			accept := a.EnvV2Target("apis").WithPath(api, "subscriptions", subID, "_accept").String()
			if err := a.HTTP.Post(accept, map[string]any{}, nil); err != nil {
				return err
			}
			sub["status"] = "ACCEPTED"
		}
		if access.Paused == nil || subID == "" {
			continue
		}
		route, want := "_resume", "ACCEPTED"
		if *access.Paused {
			route, want = "_pause", "PAUSED"
		}
		if text(sub["status"]) == want {
			continue
		}
		url := a.EnvV2Target("apis").WithPath(api, "subscriptions", subID, route).String()
		if err := a.HTTP.Post(url, map[string]any{}, nil); err != nil {
			return err
		}
	}
	return nil
}

func (a *Aim) publishedPlan(api, name string) (string, error) {
	rows, err := a.list(a.EnvV2Target, "apis/"+api+"/plans", nil)
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		if text(row["name"]) == name && text(row["status"]) == "PUBLISHED" {
			return idOf(row), nil
		}
	}
	return "", fmt.Errorf("API %s has no published plan %s", api, name)
}

func (a *Aim) heldSubscription(api, appID, planID string) (map[string]any, error) {
	url := a.EnvV2Target("apis").WithPath(api, "subscriptions").
		WithQueryParam("applicationIds", appID).
		WithQueryParam("planIds", planID).
		WithQueryParam("statuses", "ACCEPTED,PENDING,PAUSED")
	var payload any
	if err := a.HTTP.Get(url.String(), &payload); err != nil {
		return nil, err
	}
	rows := rowsOf(payload)
	if len(rows) == 0 {
		return nil, nil
	}
	return rows[0], nil
}

func (a *Aim) catalogSource(ctx context.Context, obj client.Object, ref *refs.NamespacedName, manual *string) (string, error) {
	switch {
	case ref != nil && manual != nil:
		return "", fmt.Errorf("%s sets sourceRef and manualSource", obj.GetName())
	case ref != nil:
		return modelSourceID(ctx, obj, ref)
	case manual != nil && *manual != "":
		return a.manualSource(*manual)
	default:
		return "", fmt.Errorf("%s needs sourceRef or manualSource", obj.GetName())
	}
}

func (a *Aim) manualSource(name string) (string, error) {
	rows, err := a.list(a.GammaAimTarget, "catalog/sources", map[string]string{"sourceKind": "manual"})
	if err != nil {
		return "", err
	}
	if len(rows) > 0 {
		return idOf(rows[0]), nil
	}
	return a.post(a.GammaAimTarget, "catalog/sources", map[string]any{
		"sourceKind": "manual",
		"definition": map[string]any{"type": "manual", "name": name},
	})
}

func (a *Aim) upsert(target func(string) *ghttp.URL, path, id string, match func(map[string]any) bool, body any) (string, error) {
	current, err := a.one(target, path, id, match)
	if err != nil {
		return "", err
	}
	if current != nil {
		return a.put(target, path, idOf(current), body)
	}
	return a.post(target, path, body)
}

func (a *Aim) one(target func(string) *ghttp.URL, path, id string, match func(map[string]any) bool) (map[string]any, error) {
	if id != "" {
		row, err := a.get(target, path, id)
		if err == nil {
			return row, nil
		}
		if !gerrors.IsNotFound(err) {
			return nil, err
		}
	}
	rows, err := a.list(target, path, nil)
	if err != nil {
		return nil, err
	}
	var found map[string]any
	for _, row := range rows {
		if !match(row) {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("more than one %s matches this resource", path)
		}
		found = row
	}
	return found, nil
}

func (a *Aim) get(target func(string) *ghttp.URL, path, id string) (map[string]any, error) {
	row := map[string]any{}
	if err := a.HTTP.Get(target(path).WithPath(id).String(), &row); err != nil {
		return nil, err
	}
	return row, nil
}

func (a *Aim) post(target func(string) *ghttp.URL, path string, body any) (string, error) {
	created := map[string]any{}
	if err := a.HTTP.Post(target(path).String(), body, &created); err != nil {
		return "", err
	}
	id := idOf(created)
	if id == "" {
		return "", fmt.Errorf("Agent Management did not return an id for %s", path)
	}
	return id, nil
}

func (a *Aim) put(target func(string) *ghttp.URL, path, id string, body any) (string, error) {
	if err := a.HTTP.Put(target(path).WithPath(id).String(), body, nil); err != nil {
		return "", err
	}
	return id, nil
}

func (a *Aim) remove(target func(string) *ghttp.URL, path, id string) error {
	if id == "" {
		return nil
	}
	err := a.HTTP.Delete(target(path).WithPath(id).String(), nil)
	if gerrors.IsNotFound(err) {
		return nil
	}
	return err
}

func (a *Aim) list(target func(string) *ghttp.URL, path string, query map[string]string) ([]map[string]any, error) {
	rows, err := a.page(target, path, query, "1")
	if err != nil {
		if gerrors.IsBadRequest(err) {
			rows, err = a.page(target, path, query, "0")
			if gerrors.IsBadRequest(err) {
				return nil, nil
			}
		}
		if err != nil {
			return nil, err
		}
		return rows, nil
	}
	if len(rows) == 0 {
		zero, zeroErr := a.page(target, path, query, "0")
		if zeroErr == nil && len(zero) > 0 {
			return zero, nil
		}
	}
	return rows, nil
}

func (a *Aim) page(target func(string) *ghttp.URL, path string, query map[string]string, page string) ([]map[string]any, error) {
	params := map[string]string{"page": page, "perPage": "200", "size": "200"}
	for key, value := range query {
		params[key] = value
	}
	var payload any
	if err := a.HTTP.Get(target(path).WithQueryParams(params).String(), &payload); err != nil {
		return nil, err
	}
	return rowsOf(payload), nil
}

func credentialBodies(item *v1alpha1.CatalogCredential) (map[string]any, map[string]any, error) {
	creds := object(item.Spec.Credentials)
	kind, _ := creds["type"].(string)
	if kind == "" {
		return nil, nil, fmt.Errorf("credential %s needs credentials.type", item.Spec.Name)
	}
	update := map[string]any{"name": item.Spec.Name, "credentials": creds}
	if item.Spec.Service != nil && *item.Spec.Service != "" {
		update["serviceId"] = *item.Spec.Service
	}
	create := map[string]any{}
	for key, value := range update {
		create[key] = value
	}
	create["strategy"] = strings.ToUpper(strings.ReplaceAll(kind, "-", "_"))
	if len(item.Spec.AllowedUsageSurfaces) > 0 {
		create["allowedUsageSurfaces"] = item.Spec.AllowedUsageSurfaces
	} else {
		create["allowedUsageSurfaces"] = usageSurfaces
	}
	return create, update, nil
}

func providerModels(models []v1alpha1.AimProviderModel) []any {
	out := make([]any, 0, len(models))
	for _, model := range models {
		row := map[string]any{"name": model.Name}
		if model.TaskType != nil {
			row["taskType"] = *model.TaskType
		}
		if model.Summary != nil {
			row["summary"] = *model.Summary
		}
		if model.PricingOverride != nil {
			row["pricingOverride"] = model.PricingOverride.Object
		}
		if model.SourceModelID != nil {
			row["sourceModelId"] = *model.SourceModelID
		}
		if model.RegistryRef != nil {
			row["registryRef"] = model.RegistryRef.Object
		}
		out = append(out, row)
	}
	return out
}

func budgetBody(budget v1alpha1.AiWorkspaceBudget) (map[string]any, error) {
	dollars, err := strconv.ParseFloat(budget.Dollars, 64)
	if err != nil {
		return nil, fmt.Errorf("budget %q dollars: %w", budget.Name, err)
	}
	body := map[string]any{
		"costBudget": int64(math.Round(dollars * 1_000_000)),
		"period":     budget.Period,
	}
	if budget.Name != "" {
		body["name"] = budget.Name
	}
	if budget.RequestRate != nil {
		body["requestRate"] = *budget.RequestRate
	}
	return body, nil
}

func guardrailBody(item *v1alpha1.Guardrail) map[string]any {
	phase := item.Spec.Phase
	if phase == "" {
		phase = "REQUEST"
	}
	apiTypes := item.Spec.APITypes
	if len(apiTypes) == 0 {
		apiTypes = []string{"llm-proxy"}
	}
	policies := make([]any, 0, len(item.Spec.Policies))
	for _, policy := range item.Spec.Policies {
		enabled := true
		if policy.Enabled != nil {
			enabled = *policy.Enabled
		}
		policies = append(policies, map[string]any{
			"name": policy.Name, "policy": policy.Policy, "enabled": enabled,
			"configuration": object(policy.Configuration),
		})
	}
	body := map[string]any{"name": item.Spec.Name, "phase": phase, "apiTypes": apiTypes, "policies": policies}
	if item.Spec.Description != nil {
		body["description"] = *item.Spec.Description
	}
	return body
}

func widgetList(widgets []utils.GenericStringMap) []any {
	out := make([]any, 0, len(widgets))
	for i := range widgets {
		out = append(out, widgets[i].Object)
	}
	return out
}

func modelEntity(stored, slug string) bool {
	return stored == "model."+slug || stored == slug || strings.HasSuffix(stored, "."+slug)
}

func object(value *utils.GenericStringMap) map[string]any {
	if value == nil || value.Object == nil {
		return map[string]any{}
	}
	return value.Object
}

func rowsOf(payload any) []map[string]any {
	switch value := payload.(type) {
	case []any:
		return mapsOf(value)
	case map[string]any:
		for _, key := range []string{"content", "data", "items"} {
			if raw, ok := value[key].([]any); ok {
				return mapsOf(raw)
			}
		}
	}
	return nil
}

func mapsOf(raw []any) []map[string]any {
	rows := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows
}

func idOf(row map[string]any) string {
	return text(row["id"])
}

func text(value any) string {
	out, _ := value.(string)
	return out
}

func stringList(value any) []string {
	raw, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		switch held := item.(type) {
		case string:
			out = append(out, held)
		case map[string]any:
			if id := text(held["guardrailId"]); id != "" {
				out = append(out, id)
			}
		}
	}
	return out
}

func quotedVersion(row map[string]any) string {
	switch version := row["version"].(type) {
	case float64:
		return strconv.Quote(strconv.FormatInt(int64(version), 10))
	case string:
		if version == "" {
			return "*"
		}
		return strconv.Quote(version)
	default:
		return "*"
	}
}

func skillDigest(files map[string]string) string {
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	sum := sha256.New()
	for _, path := range paths {
		_, _ = sum.Write([]byte(path))
		_, _ = sum.Write([]byte{0})
		_, _ = sum.Write([]byte(files[path]))
		_, _ = sum.Write([]byte{0})
	}
	return hex.EncodeToString(sum.Sum(nil))
}

func skillPackage(name string, files map[string]string) ([]byte, error) {
	buf := &bytes.Buffer{}
	archive := zip.NewWriter(buf)
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		header := &zip.FileHeader{Name: name + "/" + path, Method: zip.Deflate}
		header.SetModTime(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
		header.SetMode(0o644)
		writer, err := archive.CreateHeader(header)
		if err != nil {
			return nil, err
		}
		if _, err := writer.Write([]byte(files[path])); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func skillMultipart(name string, pack []byte) (*bytes.Buffer, string, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", name+".zip")
	if err != nil {
		return nil, "", err
	}
	if _, err := part.Write(pack); err != nil {
		return nil, "", err
	}
	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return body, writer.FormDataContentType(), nil
}

func ignoreStatus(err error, codes ...int) error {
	if err == nil {
		return nil
	}
	var server gerrors.ServerError
	if !errors.As(err, &server) {
		return err
	}
	for _, code := range codes {
		if server.StatusCode == code {
			return nil
		}
	}
	return err
}

func namespaced(obj client.Object, ref *refs.NamespacedName) ktypes.NamespacedName {
	ns := obj.GetNamespace()
	if ref.Namespace != "" {
		ns = ref.Namespace
	}
	return ktypes.NamespacedName{Namespace: ns, Name: ref.Name}
}

func modelSourceID(ctx context.Context, obj client.Object, ref *refs.NamespacedName) (string, error) {
	source := &v1alpha1.CatalogModelSource{}
	if err := k8s.GetClient().Get(ctx, namespaced(obj, ref), source); err != nil {
		return "", err
	}
	if source.Status.ID == "" {
		return "", fmt.Errorf("catalog model source %s is not ready", ref.Name)
	}
	return source.Status.ID, nil
}

func credentialID(ctx context.Context, obj client.Object, ref *refs.NamespacedName) (string, error) {
	item := &v1alpha1.CatalogCredential{}
	if err := k8s.GetClient().Get(ctx, namespaced(obj, ref), item); err != nil {
		return "", err
	}
	if item.Status.ID == "" {
		return "", fmt.Errorf("catalog credential %s is not ready", ref.Name)
	}
	return item.Status.ID, nil
}

func catalogModelID(ctx context.Context, obj client.Object, ref *refs.NamespacedName) (string, error) {
	item := &v1alpha1.CatalogModel{}
	if err := k8s.GetClient().Get(ctx, namespaced(obj, ref), item); err != nil {
		return "", err
	}
	if item.Status.ID == "" {
		return "", fmt.Errorf("catalog model %s is not ready", ref.Name)
	}
	return item.Status.ID, nil
}

func apiID(ctx context.Context, obj client.Object, ref *refs.NamespacedName) (string, error) {
	api := &v1alpha1.ApiV4Definition{}
	if err := k8s.GetClient().Get(ctx, namespaced(obj, ref), api); err != nil {
		return "", err
	}
	if api.GetID() == "" {
		return "", fmt.Errorf("API %s is not ready", ref.Name)
	}
	return api.GetID(), nil
}

func domainIdentity(ctx context.Context, namespace string, ref *refs.NamespacedName) (*v1alpha1.AMSecurityDomain, string, string, error) {
	domain := &v1alpha1.AMSecurityDomain{}
	if err := k8s.GetClient().Get(ctx, namespacedName(namespace, ref), domain); err != nil {
		return nil, "", "", err
	}
	if domain.Status.Key == "" {
		return nil, "", "", fmt.Errorf("AMSecurityDomain %s is not ready", ref.Name)
	}
	if !domain.HasContext() {
		return nil, "", "", fmt.Errorf("AMSecurityDomain %s has no AM context", ref.Name)
	}
	resolved, err := dynamic.ResolveAMContext(ctx, domain.ContextRef(), domain.GetNamespace())
	if err != nil {
		return nil, "", "", err
	}
	amContext, ok := resolved.(*v1alpha1.AMContext)
	if !ok {
		return nil, "", "", fmt.Errorf("AMContext %s: unexpected type %T", domain.ContextRef().String(), resolved)
	}
	return domain, amContext.GetOrgID(), amContext.GetEnvID(), nil
}

func namespacedName(namespace string, ref *refs.NamespacedName) ktypes.NamespacedName {
	ns := namespace
	if ref.Namespace != "" {
		ns = ref.Namespace
	}
	return ktypes.NamespacedName{Namespace: ns, Name: ref.Name}
}

func secretKey(ctx context.Context, obj client.Object, ref *refs.NamespacedName, key string) (string, error) {
	secret := &corev1.Secret{}
	if err := k8s.GetClient().Get(ctx, namespaced(obj, ref), secret); err != nil {
		return "", err
	}
	value := string(secret.Data[key])
	if value == "" {
		return "", fmt.Errorf("secret %s has no key %s", ref.Name, key)
	}
	return value, nil
}
