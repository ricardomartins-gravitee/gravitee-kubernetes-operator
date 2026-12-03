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

package search

import (
	"context"
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
)

func assertNoCatalogModels(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.CatalogModelList{}
	if err := FindByFieldReferencing(ctx, CatalogModelContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d catalog models are relying on this context. "+
				reviewMessage+
				"kubectl get catalogmodels.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoCatalogCredentials(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.CatalogCredentialList{}
	if err := FindByFieldReferencing(ctx, CatalogCredentialContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d catalog credentials are relying on this context. "+
				reviewMessage+
				"kubectl get catalogcredentials.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoAimProviders(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.AimProviderList{}
	if err := FindByFieldReferencing(ctx, AimProviderContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d AI providers are relying on this context. "+
				reviewMessage+
				"kubectl get aimproviders.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoCatalogKnowledges(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.CatalogKnowledgeList{}
	if err := FindByFieldReferencing(ctx, CatalogKnowledgeContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d knowledge documents are relying on this context. "+
				reviewMessage+
				"kubectl get catalogknowledges.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoCatalogAgents(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.CatalogAgentList{}
	if err := FindByFieldReferencing(ctx, CatalogAgentContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d catalog agents are relying on this context. "+
				reviewMessage+
				"kubectl get catalogagents.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoCatalogSkills(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.CatalogSkillList{}
	if err := FindByFieldReferencing(ctx, CatalogSkillContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d catalog skills are relying on this context. "+
				reviewMessage+
				"kubectl get catalogskills.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoAiWorkspaces(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.AiWorkspaceList{}
	if err := FindByFieldReferencing(ctx, AiWorkspaceContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d AI workspaces are relying on this context. "+
				reviewMessage+
				"kubectl get aiworkspaces.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoGuardrails(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.GuardrailList{}
	if err := FindByFieldReferencing(ctx, GuardrailContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d guardrails are relying on this context. "+
				reviewMessage+
				"kubectl get guardrails.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoApprovalRules(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.ApprovalRuleList{}
	if err := FindByFieldReferencing(ctx, ApprovalRuleContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d approval rules are relying on this context. "+
				reviewMessage+
				"kubectl get approvalrules.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoAimDashboards(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.AimDashboardList{}
	if err := FindByFieldReferencing(ctx, AimDashboardContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d AI dashboards are relying on this context. "+
				reviewMessage+
				"kubectl get aimdashboards.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoLlmProxyCatalogs(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.LlmProxyCatalogList{}
	if err := FindByFieldReferencing(ctx, LlmProxyCatalogContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d LLM proxy catalogs are relying on this context. "+
				reviewMessage+
				"kubectl get llmproxycatalogs.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}

func assertNoAimAccessLinks(ctx context.Context, ctxRef refs.NamespacedName, contextName string) error {
	items := &v1alpha1.AimAccessLinkList{}
	if err := FindByFieldReferencing(ctx, AimAccessLinkContextField, ctxRef, items); err != nil {
		return err
	}
	if len(items.Items) > 0 {
		return fmt.Errorf(
			"[%s] cannot be deleted because %d AM access links are relying on this context. "+
				reviewMessage+
				"kubectl get aimaccesslinks.gravitee.io "+
				kubectlCommand,
			contextName, len(items.Items), contextName,
		)
	}
	return nil
}
