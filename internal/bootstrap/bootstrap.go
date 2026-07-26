package bootstrap

import (
	"context"

	"github.com/go-logr/logr"
	"github.com/kluster-sigs/kluster/internal/util"
	ctrl "sigs.k8s.io/controller-runtime"
)

func RunBootstrap(mgr ctrl.Manager, log logr.Logger) error {
	ctx := context.Background()

	log.Info("Starting cluster bootstrap sequence...")

	// 1. 구동 시 시크릿 생성
	if err := util.SaveManagementClusterSecret(ctx, mgr.GetClient()); err != nil {
		log.Error(err, "failed to save management cluster secret")
		return err
	}

	if err := util.EnsureOperatorRBAC(ctx, mgr.GetClient(), log); err != nil {
		log.Error(err, "")
		return err
	}

	log.Info("Management cluster secret successfully created/updated.")

	// 2. 종료(Ctrl+C)될 때 시크릿 삭제 예약
	defer func() {
		cleanupCtx := context.Background()
		log.Info("Cleaning up management cluster secret...")
		if err := util.CleanupBootstrapResources(cleanupCtx, mgr.GetClient()); err != nil {
			log.Error(err, "failed to delete management cluster secret during cleanup")
		} else {
			log.Info("Management cluster secret successfully deleted.")
		}
	}()

	// 3. 오퍼레이터 실행
	return mgr.Start(ctrl.SetupSignalHandler())
}
