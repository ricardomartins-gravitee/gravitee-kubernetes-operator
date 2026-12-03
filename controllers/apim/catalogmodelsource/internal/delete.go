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

package internal

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	util "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

func Delete(ctx context.Context, src *v1alpha1.CatalogModelSource) error {
	if !util.ContainsFinalizer(src, core.CatalogModelSourceFinalizer) {
		return nil
	}

	// Nothing was synced, or the context is already gone: the finalizer can be removed.
	if !src.HasContext() || src.Status.ID == "" {
		return nil
	}

	apimClient, err := apim.FromContextRef(ctx, src.ContextRef(), src.GetNamespace())
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}

	if err := gerrors.IgnoreNotFound(apimClient.CatalogModelSources.Delete(src.Status.ID)); err != nil {
		return gerrors.NewControlPlaneError(err)
	}
	return nil
}
