/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	infrastructurev1 "github.com/kluster-sigs/kluster/api/v1"
	"github.com/kluster-sigs/kluster/internal/machine"
)

// WorkerNodeReconciler reconciles a WorkerNode object
type WorkerNodeReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=infrastructure.kluster.io,resources=workernodes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=infrastructure.kluster.io,resources=workernodes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=infrastructure.kluster.io,resources=workernodes/finalizers,verbs=update
func (r *WorkerNodeReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	workerNode := &infrastructurev1.WorkerNode{}
	if err := r.Get(ctx, req.NamespacedName, workerNode); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !workerNode.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, nil
	}

	bootstrapRef := infrastructurev1.BootstrapRef{
		APIVersion: infrastructurev1.GroupVersion.String(),
		Kind:       "WorkerNode",
		Name:       workerNode.Name,
	}

	if err := machine.EnsureMachinesExist(ctx, r.Client, r.Scheme, workerNode, bootstrapRef, int(workerNode.Spec.Replicas)); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *WorkerNodeReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&infrastructurev1.WorkerNode{}).
		Named("workernode").
		Complete(r)
}
