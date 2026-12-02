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
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
)

func CreateOrUpdate(ctx context.Context, src *v1alpha1.CatalogModelSource) error {
	if !src.HasContext() {
		return gerrors.NewIllegalStateError(
			fmt.Errorf("catalog model source [%s] has no management context", src.GetName()),
		)
	}

	apimClient, err := apim.FromContextRef(ctx, src.ContextRef(), src.GetNamespace())
	if err != nil {
		return err
	}

	state, err := apimClient.CatalogModelSources.CreateOrUpdate(src)
	if err != nil {
		return gerrors.NewControlPlaneError(err)
	}

	src.Status.ID = state.ID
	src.Status.SourceKind = state.SourceKind
	src.Status.OrgID = apimClient.OrgID()
	src.Status.EnvID = apimClient.EnvID()
	return nil
}
