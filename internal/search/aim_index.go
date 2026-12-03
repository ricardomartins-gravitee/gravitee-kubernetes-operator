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
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
)

func indexCatalogModelContext(item *v1alpha1.CatalogModel, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexCatalogModelSource(item *v1alpha1.CatalogModel, fields *[]string) {
	if item.Spec.SourceRef == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.SourceRef))
}

func indexCatalogCredentialContext(item *v1alpha1.CatalogCredential, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexAimProviderContext(item *v1alpha1.AimProvider, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexAimProviderCredential(item *v1alpha1.AimProvider, fields *[]string) {
	if item.Spec.CredentialRef == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.CredentialRef))
}

func indexCatalogKnowledgeContext(item *v1alpha1.CatalogKnowledge, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexCatalogKnowledgeSource(item *v1alpha1.CatalogKnowledge, fields *[]string) {
	if item.Spec.SourceRef == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.SourceRef))
}

func indexCatalogAgentContext(item *v1alpha1.CatalogAgent, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexCatalogAgentSource(item *v1alpha1.CatalogAgent, fields *[]string) {
	if item.Spec.SourceRef == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.SourceRef))
}

func indexCatalogSkillContext(item *v1alpha1.CatalogSkill, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexAiWorkspaceContext(item *v1alpha1.AiWorkspace, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexGuardrailContext(item *v1alpha1.Guardrail, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexGuardrailProxy(item *v1alpha1.Guardrail, fields *[]string) {
	for i := range item.Spec.ProxyRefs {
		*fields = append(*fields, ensureNamespacedRef(item, &item.Spec.ProxyRefs[i]))
	}
}

func indexApprovalRuleContext(item *v1alpha1.ApprovalRule, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexAimDashboardContext(item *v1alpha1.AimDashboard, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexLlmProxyCatalogContext(item *v1alpha1.LlmProxyCatalog, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexLlmProxyCatalogAPI(item *v1alpha1.LlmProxyCatalog, fields *[]string) {
	*fields = append(*fields, ensureNamespacedRef(item, &item.Spec.APIRef))
}

func indexLlmProxyCatalogSource(item *v1alpha1.LlmProxyCatalog, fields *[]string) {
	for i := range item.Spec.Providers {
		*fields = append(*fields, ensureNamespacedRef(item, &item.Spec.Providers[i].SourceRef))
	}
}

func indexLlmProxyCatalogModel(item *v1alpha1.LlmProxyCatalog, fields *[]string) {
	for i := range item.Spec.Providers {
		for j := range item.Spec.Providers[i].Models {
			*fields = append(*fields, ensureNamespacedRef(item, &item.Spec.Providers[i].Models[j].ModelRef))
		}
	}
}

func indexAimAccessLinkContext(item *v1alpha1.AimAccessLink, fields *[]string) {
	if item.Spec.Context == nil {
		return
	}
	*fields = append(*fields, ensureNamespacedRef(item, item.Spec.Context))
}

func indexAimAccessLinkDomain(item *v1alpha1.AimAccessLink, fields *[]string) {
	domain := refs.NewNamespacedName(item.GetNamespace(), item.Spec.DomainRef.Name)
	if item.Spec.DomainRef.Namespace != "" {
		domain = refs.NewNamespacedName(item.Spec.DomainRef.Namespace, item.Spec.DomainRef.Name)
	}
	*fields = append(*fields, domain.String())
}

func indexAMDomainUserDomain(item *v1alpha1.AMDomainUser, fields *[]string) {
	domain := refs.NewNamespacedName(item.GetNamespace(), item.Spec.DomainRef.Name)
	*fields = append(*fields, domain.String())
}

func indexAMProtectedResourceDomain(item *v1alpha1.AMProtectedResource, fields *[]string) {
	domain := refs.NewNamespacedName(item.GetNamespace(), item.Spec.DomainRef.Name)
	*fields = append(*fields, domain.String())
}
