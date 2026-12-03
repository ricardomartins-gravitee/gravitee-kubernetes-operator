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

package catalogmodelsource

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	ctrl "sigs.k8s.io/controller-runtime"
)

var _ admission.Validator[*v1alpha1.CatalogModelSource] = AdmissionCtrl{}
var _ admission.Defaulter[*v1alpha1.CatalogModelSource] = AdmissionCtrl{}

func (a AdmissionCtrl) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.CatalogModelSource{}).
		WithValidator(a).
		WithDefaulter(a).
		Complete()
}

type AdmissionCtrl struct{}

func (a AdmissionCtrl) Default(_ context.Context, _ *v1alpha1.CatalogModelSource) error {
	return nil
}

func (a AdmissionCtrl) ValidateCreate(
	context.Context, *v1alpha1.CatalogModelSource,
) (admission.Warnings, error) {
	return nil, nil
}

func (a AdmissionCtrl) ValidateDelete(
	context.Context, *v1alpha1.CatalogModelSource,
) (admission.Warnings, error) {
	return nil, nil
}

func (a AdmissionCtrl) ValidateUpdate(
	_ context.Context, _, newObj *v1alpha1.CatalogModelSource,
) (admission.Warnings, error) {
	if newObj.IsBeingDeleted() {
		return nil, nil
	}
	return nil, nil
}
