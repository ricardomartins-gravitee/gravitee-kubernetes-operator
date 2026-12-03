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

package am

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	ghttp "github.com/gravitee-io/gravitee-kubernetes-operator/internal/http"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	ktypes "k8s.io/apimachinery/pkg/types"
)

// domainAPI is the AM management API of one security domain. Users and protected resources
// are not on the Automation API the rest of the operator uses.
type domainAPI struct {
	HTTP    *ghttp.Client
	Base    string
	OrgBase string
	OrgID   string
	EnvID   string
	Domain  *v1alpha1.AMSecurityDomain
}

func openDomain(ctx context.Context, namespace string, domainRef *refs.NamespacedName) (*domainAPI, error) {
	if domainRef == nil || domainRef.Name == "" {
		return nil, fmt.Errorf("domainRef is required")
	}
	nn := ktypes.NamespacedName{Namespace: namespace, Name: domainRef.Name}
	if domainRef.Namespace != "" {
		nn.Namespace = domainRef.Namespace
	}
	domain := &v1alpha1.AMSecurityDomain{}
	if err := k8s.GetClient().Get(ctx, nn, domain); err != nil {
		return nil, err
	}
	if domain.Status.Key == "" {
		return nil, fmt.Errorf("AMSecurityDomain [%s] is not ready", domain.Name)
	}
	if !domain.HasContext() {
		return nil, fmt.Errorf("AMSecurityDomain [%s] has no AM context", domain.Name)
	}
	resolved, err := dynamic.ResolveAMContext(ctx, domain.ContextRef(), domain.GetNamespace())
	if err != nil {
		return nil, err
	}
	amContext, ok := resolved.(*v1alpha1.AMContext)
	if !ok {
		return nil, fmt.Errorf("AMContext [%s]: unexpected type %T", domain.ContextRef().String(), resolved)
	}
	if _, err = dynamic.InjectSecretIfAny(ctx, amContext); err != nil {
		return nil, err
	}
	if amContext.GetOrgID() == "" || amContext.GetEnvID() == "" {
		return nil, fmt.Errorf("AMContext [%s] needs an organization and an environment", amContext.Name)
	}
	httpClient, err := ghttp.NewClient(ctx, bearerAuth(amContext.GetAuth()))
	if err != nil {
		return nil, err
	}
	orgBase := strings.TrimRight(amContext.GetURL(), "/") + "/management/organizations/" +
		url.PathEscape(amContext.GetOrgID())
	base := orgBase + "/environments/" + url.PathEscape(amContext.GetEnvID()) +
		"/domains/" + url.PathEscape(domain.Status.Key)
	return &domainAPI{
		HTTP: httpClient, Base: base, OrgBase: orgBase,
		OrgID: amContext.GetOrgID(), EnvID: amContext.GetEnvID(), Domain: domain,
	}, nil
}

// ServiceAccountToken creates the organization service account when it is missing, gives it the
// organization owner role, and returns a new personal access token. Gamma has no token of its own
// yet, so any token this account already holds is replaced.
func ServiceAccountToken(ctx context.Context, namespace string, domainRef *refs.NamespacedName, name string) (string, error) {
	api, err := openDomain(ctx, namespace, domainRef)
	if err != nil {
		return "", err
	}
	rows, err := api.listAt(api.OrgBase+"/users", map[string]string{"q": name, "size": "50"})
	if err != nil {
		return "", err
	}
	var user map[string]any
	for _, row := range rows {
		if text(row["username"]) == name && row["serviceAccount"] == true {
			user = row
			break
		}
	}
	if user == nil {
		created := map[string]any{}
		body := map[string]any{
			"username": name, "serviceAccount": true, "firstName": "Gamma", "lastName": "Service account",
		}
		if err := api.HTTP.Post(api.OrgBase+"/users", body, &created); err != nil {
			return "", err
		}
		user = created
	}
	userID := text(user["id"])
	if userID == "" {
		return "", fmt.Errorf("AM did not return an id for service account %s", name)
	}
	roles, err := api.listAt(api.OrgBase+"/roles", nil)
	if err != nil {
		return "", err
	}
	roleID := ""
	for _, role := range roles {
		if text(role["name"]) == "ORGANIZATION_OWNER" && text(role["assignableType"]) == "organization" {
			roleID = text(role["id"])
		}
	}
	if roleID == "" {
		return "", fmt.Errorf("AM has no organization role ORGANIZATION_OWNER")
	}
	members := map[string]any{}
	if err := api.HTTP.Get(api.OrgBase+"/members", &members); err != nil {
		return "", err
	}
	held, _ := members["memberships"].([]any)
	assigned := false
	for _, item := range held {
		row, _ := item.(map[string]any)
		if text(row["memberId"]) == userID && text(row["roleId"]) == roleID {
			assigned = true
		}
	}
	if !assigned {
		body := map[string]any{"memberId": userID, "memberType": "USER", "role": roleID}
		if err := api.HTTP.Post(api.OrgBase+"/members", body, nil); err != nil {
			return "", err
		}
	}
	tokensURL := api.OrgBase + "/users/" + url.PathEscape(userID) + "/tokens"
	var tokens []any
	if err := api.HTTP.Get(tokensURL, &tokens); err != nil && !gerrors.IsNotFound(err) {
		return "", err
	}
	for _, item := range tokens {
		row, _ := item.(map[string]any)
		if text(row["tokenId"]) == "" {
			continue
		}
		if err := api.HTTP.Delete(tokensURL+"/"+url.PathEscape(text(row["tokenId"])), nil); err != nil && !gerrors.IsNotFound(err) {
			return "", err
		}
	}
	created := map[string]any{}
	if err := api.HTTP.Post(tokensURL, map[string]any{"name": "gamma"}, &created); err != nil {
		return "", err
	}
	token := text(created["token"])
	if token == "" {
		return "", fmt.Errorf("AM did not return a token for service account %s", name)
	}
	return token, nil
}

func bearerAuth(auth interface{ GetBearerToken() string }) *ghttp.Auth {
	if auth == nil || auth.GetBearerToken() == "" {
		return nil
	}
	return &ghttp.Auth{Token: ghttp.BearerToken(auth.GetBearerToken())}
}

// ApplicationID is the id of the AM application whose OAuth client id is clientID.
func ApplicationID(ctx context.Context, namespace string, domainRef *refs.NamespacedName, clientID string) (string, error) {
	api, err := openDomain(ctx, namespace, domainRef)
	if err != nil {
		return "", err
	}
	rows, err := api.list("/applications", map[string]string{"q": clientID, "size": "200"})
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		id := text(row["id"])
		if id == "" {
			continue
		}
		detail := map[string]any{}
		if err := api.HTTP.Get(api.Base+"/applications/"+url.PathEscape(id), &detail); err != nil {
			return "", err
		}
		if oauthClientID(detail) == clientID {
			return id, nil
		}
	}
	return "", fmt.Errorf("no application in domain %s has client id %s", api.Domain.Name, clientID)
}

func oauthClientID(detail map[string]any) string {
	settings, _ := detail["settings"].(map[string]any)
	oauth, _ := settings["oauth"].(map[string]any)
	return text(oauth["clientId"])
}

// SyncDomainUser creates the domain user, or updates the profile when it already exists.
// A password is sent only when the user is created. AM keeps the fields it adds at the first sign-in.
func SyncDomainUser(ctx context.Context, user *v1alpha1.AMDomainUser) (string, error) {
	api, err := openDomain(ctx, user.Namespace, &user.Spec.DomainRef)
	if err != nil {
		return "", err
	}
	user.Status.OrgID = api.OrgID
	user.Status.EnvID = api.EnvID

	current, err := api.findUser(user.Spec.Username)
	if err != nil {
		return "", err
	}
	if current == nil {
		body := map[string]any{
			"username":           user.Spec.Username,
			"email":              user.Spec.Email,
			"firstName":          user.Spec.FirstName,
			"lastName":           user.Spec.LastName,
			"forceResetPassword": false,
			"preRegistration":    false,
		}
		if user.Spec.Password != "" {
			body["password"] = user.Spec.Password
		}
		created := map[string]any{}
		if err := api.HTTP.Post(api.Base+"/users", body, &created); err != nil {
			return "", err
		}
		current = created
	}
	id := text(current["id"])
	if id == "" {
		return "", fmt.Errorf("AM did not return an id for user %s", user.Spec.Username)
	}
	if user.Spec.AdditionalInformation != nil {
		if err := api.writeProfile(id, user); err != nil {
			return "", err
		}
	}
	return id, nil
}

func (api *domainAPI) findUser(username string) (map[string]any, error) {
	rows, err := api.list("/users", map[string]string{"q": username, "size": "50"})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if text(row["username"]) == username {
			return row, nil
		}
	}
	return nil, nil
}

func (api *domainAPI) writeProfile(id string, user *v1alpha1.AMDomainUser) error {
	current := map[string]any{}
	if err := api.HTTP.Get(api.Base+"/users/"+url.PathEscape(id), &current); err != nil {
		return err
	}
	held, _ := current["additionalInformation"].(map[string]any)
	if held == nil {
		held = map[string]any{}
	}
	for key, value := range user.Spec.AdditionalInformation.Object {
		held[key] = value
	}
	body := map[string]any{
		"email":                 user.Spec.Email,
		"firstName":             user.Spec.FirstName,
		"lastName":              user.Spec.LastName,
		"additionalInformation": held,
	}
	return api.HTTP.Put(api.Base+"/users/"+url.PathEscape(id), body, nil)
}

// DeleteDomainUser deletes the user this resource synced. A missing domain releases the caller to drop the finalizer.
func DeleteDomainUser(ctx context.Context, user *v1alpha1.AMDomainUser) error {
	if user.Status.ID == "" {
		return nil
	}
	api, err := openDomain(ctx, user.Namespace, &user.Spec.DomainRef)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	return ignoreNotFound(api.HTTP.Delete(api.Base+"/users/"+url.PathEscape(user.Status.ID), nil))
}

// SyncProtectedResource registers the MCP server on the domain, found by its client id.
func SyncProtectedResource(ctx context.Context, item *v1alpha1.AMProtectedResource) (string, error) {
	api, err := openDomain(ctx, item.Namespace, &item.Spec.DomainRef)
	if err != nil {
		return "", err
	}
	item.Status.OrgID = api.OrgID
	item.Status.EnvID = api.EnvID
	kind := "MCP_SERVER"
	if item.Spec.Type != nil && *item.Spec.Type != "" {
		kind = *item.Spec.Type
	}
	rows, err := api.list("/protected-resources", map[string]string{"type": kind, "size": "200"})
	if err != nil {
		return "", err
	}
	body := protectedResourceBody(item, kind)
	for _, row := range rows {
		if text(row["clientId"]) == item.Spec.ClientID || text(row["id"]) == item.Status.ID {
			id := text(row["id"])
			if err := api.HTTP.Put(api.Base+"/protected-resources/"+url.PathEscape(id), body, nil); err != nil {
				return "", err
			}
			return id, nil
		}
	}
	created := map[string]any{}
	if err := api.HTTP.Post(api.Base+"/protected-resources", body, &created); err != nil {
		return "", err
	}
	id := text(created["id"])
	if id == "" {
		return "", fmt.Errorf("AM did not return an id for protected resource %s", item.Spec.Name)
	}
	return id, nil
}

func protectedResourceBody(item *v1alpha1.AMProtectedResource, kind string) map[string]any {
	tools := make([]any, 0, len(item.Spec.Tools))
	for _, tool := range item.Spec.Tools {
		toolType := "MCP_TOOL"
		if tool.Type != nil && *tool.Type != "" {
			toolType = *tool.Type
		}
		entry := map[string]any{"key": tool.Key, "type": toolType, "scopes": tool.Scopes}
		if tool.Description != nil {
			entry["description"] = *tool.Description
		}
		if tool.Scopes == nil {
			entry["scopes"] = []string{}
		}
		tools = append(tools, entry)
	}
	body := map[string]any{
		"name":                item.Spec.Name,
		"type":                kind,
		"resourceIdentifiers": item.Spec.ResourceIdentifiers,
		"clientId":            item.Spec.ClientID,
		"features":            tools,
	}
	if item.Spec.Description != nil {
		body["description"] = *item.Spec.Description
	}
	if item.Spec.ClientSecret != "" {
		body["clientSecret"] = item.Spec.ClientSecret
	}
	if body["resourceIdentifiers"] == nil {
		body["resourceIdentifiers"] = []string{}
	}
	return body
}

// DeleteProtectedResource deletes the resource. AM 4.12 requires the type on the delete.
func DeleteProtectedResource(ctx context.Context, item *v1alpha1.AMProtectedResource) error {
	if item.Status.ID == "" {
		return nil
	}
	api, err := openDomain(ctx, item.Namespace, &item.Spec.DomainRef)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	kind := "MCP_SERVER"
	if item.Spec.Type != nil && *item.Spec.Type != "" {
		kind = *item.Spec.Type
	}
	target := api.Base + "/protected-resources/" + url.PathEscape(item.Status.ID) + "?type=" + url.QueryEscape(kind)
	return ignoreNotFound(api.HTTP.Delete(target, nil))
}

func (api *domainAPI) list(path string, query map[string]string) ([]map[string]any, error) {
	return api.listAt(api.Base+path, query)
}

func (api *domainAPI) listAt(target string, query map[string]string) ([]map[string]any, error) {
	values := url.Values{}
	for key, value := range query {
		values.Set(key, value)
	}
	if len(values) > 0 {
		target += "?" + values.Encode()
	}
	var payload any
	if err := api.HTTP.Get(target, &payload); err != nil {
		return nil, err
	}
	return rowsOf(payload), nil
}

func rowsOf(payload any) []map[string]any {
	switch value := payload.(type) {
	case []any:
		return mapsOf(value)
	case map[string]any:
		for _, key := range []string{"data", "content", "items"} {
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

func text(value any) string {
	text, _ := value.(string)
	return text
}

func ignoreNotFound(err error) error {
	if err == nil || gerrors.IsNotFound(err) {
		return nil
	}
	return err
}
