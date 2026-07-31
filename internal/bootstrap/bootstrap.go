package bootstrap

import (
	"context"
	"time"

	"github.com/go-logr/logr"
	ctrl "sigs.k8s.io/controller-runtime"
)

func RunBootstrap(
	ctx context.Context,
	mgr ctrl.Manager,
	log logr.Logger,
) error {

	log.Info("Starting cluster bootstrap sequence...")

	if err := SaveManagementClusterSecret(
		ctx,
		mgr.GetClient(),
	); err != nil {
		return err
	}

	go func() {

		<-ctx.Done()

		log.Info("Operator shutting down")

		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := CleanupOperatorResources(
			cleanupCtx,
			mgr.GetClient(),
		); err != nil {
			log.Error(err, "cleanup failed")
		}

	}()

	return nil
}
