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

func CreateOrUpdate(ctx context.Context, item *v1alpha1.CatalogKnowledge) error {
	if !item.HasContext() {
		return gerrors.NewIllegalStateError(fmt.Errorf("knowledge document [%s] has no management context", item.GetName()))
	}

	apimClient, err := apim.FromContextRef(ctx, item.ContextRef(), item.GetNamespace())
	if err != nil {
		return err
	}

	id, err := apimClient.Aim.SyncCatalogKnowledge(ctx, item)
	if err != nil {
		return gerrors.NewControlPlaneError(err)
	}
	item.Status.ID = id
	item.Status.OrgID = apimClient.OrgID()
	item.Status.EnvID = apimClient.EnvID()
	return nil
}
