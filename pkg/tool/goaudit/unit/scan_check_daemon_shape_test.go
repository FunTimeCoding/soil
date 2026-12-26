package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/unit/scan_tester"
	"testing"
	"testing/fstest"
)

func TestMissingDaemonFlagged(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	delete(v, "pkg/tool/gotestd/daemon/daemon.go")
	scan_tester.New(t).Concern(
		constant.MissingDaemonKey,
		scan_tester.New(t).One(v),
	)
}

func TestMissingDaemonQuietWithDaemon(t *testing.T) {
	s := scan_tester.New(t).One(scan_tester.Daemon(constant.FixtureClosedRun))
	scan_tester.New(t).NoConcern(constant.MissingDaemonKey, s)
}

func TestMissingServiceBesideDaemon(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	delete(v, "pkg/tool/gotestd/service/service.go")
	scan_tester.New(t).Concern(
		constant.MissingServiceKey,
		scan_tester.New(t).One(v),
	)
}

func TestServiceBesideDaemonClean(t *testing.T) {
	s := scan_tester.New(t).One(scan_tester.Daemon(constant.FixtureClosedRun))
	scan_tester.New(t).NoConcern(constant.MissingServiceKey, s)
}

func TestMixedServiceFlagged(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	v["pkg/tool/gotestd/service/book/service.go"] = &fstest.MapFile{
		Data: []byte("package book\n\ntype Service struct{}\n"),
	}
	scan_tester.New(t).Concern(
		constant.MixedServiceKey,
		scan_tester.New(t).One(v),
	)
}

func TestResultPackageBesideServiceClean(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	v["pkg/tool/gotestd/service/sync_result/result.go"] = &fstest.MapFile{
		Data: []byte("package sync_result\n\ntype Result struct{}\n"),
	}
	scan_tester.New(t).NoConcern(
		constant.MixedServiceKey,
		scan_tester.New(t).One(v),
	)
}

func TestSeveralServicesWithoutCodeClean(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	delete(v, "pkg/tool/gotestd/service/service.go")
	v["pkg/tool/gotestd/service/book/service.go"] = &fstest.MapFile{
		Data: []byte("package book\n\ntype Service struct{}\n"),
	}
	v["pkg/tool/gotestd/service/loan/service.go"] = &fstest.MapFile{
		Data: []byte("package loan\n\ntype Service struct{}\n"),
	}
	s := scan_tester.New(t).One(v)
	scan_tester.New(t).NoConcern(constant.MixedServiceKey, s)
	scan_tester.New(t).NoConcern(constant.MissingServiceKey, s)
}

func TestServiceImportingMapperFlagged(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	delete(v, "pkg/tool/gotestd/service/service.go")
	v["pkg/tool/gotestd/service/book/service.go"] = &fstest.MapFile{
		Data: []byte(constant.FixtureMapperService),
	}
	scan_tester.New(t).Concern(
		constant.ServiceImportsMapperKey,
		scan_tester.New(t).One(v),
	)
}

func TestDaemonImportingMapperClean(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	v["pkg/tool/gotestd/daemon/new.go"] = &fstest.MapFile{
		Data: []byte(
			"package daemon\n\nimport \"gorm.io/gorm\"\n\nfunc New(m *gorm.DB) {}\n",
		),
	}
	scan_tester.New(t).NoConcern(
		constant.ServiceImportsMapperKey,
		scan_tester.New(t).One(v),
	)
}

func TestRunBuildingClockFlagged(t *testing.T) {
	s := scan_tester.New(t).One(scan_tester.Daemon(constant.FixtureClockRun))
	scan_tester.New(t).Concern(constant.RunBuildsClockKey, s)
	scan_tester.New(t).NoConcern(constant.RunBuildsClientKey, s)
}

func TestRunBuildingClockQuietBeforeDaemon(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClockRun)
	delete(v, "pkg/tool/gotestd/daemon/daemon.go")
	scan_tester.New(t).NoConcern(
		constant.RunBuildsClockKey,
		scan_tester.New(t).One(v),
	)
}

func TestRunBuildingClientFlagged(t *testing.T) {
	s := scan_tester.New(t).One(scan_tester.Daemon(constant.FixtureClientRun))
	scan_tester.New(t).Concern(constant.RunBuildsClientKey, s)
}

func TestRunBuildingOnlyDaemonClean(t *testing.T) {
	s := scan_tester.New(t).One(scan_tester.Daemon(constant.FixtureClosedRun))
	scan_tester.New(t).NoConcern(constant.RunBuildsClientKey, s)
	scan_tester.New(t).NoConcern(constant.RunBuildsClockKey, s)
}

func TestRunCallingLocalsOpenOrNewClean(t *testing.T) {
	scan_tester.New(t).NoConcern(
		constant.RunBuildsClientKey,
		scan_tester.New(t).One(
			scan_tester.Daemon(constant.FixtureLocalOpenRun),
		),
	)
}

func TestRegistryWithoutPeersFlagged(t *testing.T) {
	s := scan_tester.New(t).One(scan_tester.Daemon(constant.FixtureMeteredRun))
	scan_tester.New(t).Concern(constant.UnmeasuredPeersKey, s)
}

func TestRegistryWithoutWorkersNeedsNoPeers(t *testing.T) {
	s := scan_tester.New(t).One(
		scan_tester.Daemon(constant.FixtureWorkerlessRun),
	)
	scan_tester.New(t).NoConcern(constant.UnmeasuredPeersKey, s)
}

func TestRegistryWithPeersClean(t *testing.T) {
	s := scan_tester.New(t).One(scan_tester.Daemon(constant.FixtureMeasuredRun))
	scan_tester.New(t).NoConcern(constant.UnmeasuredPeersKey, s)
}

func TestNoRegistryNoPeersClean(t *testing.T) {
	s := scan_tester.New(t).One(scan_tester.Daemon(constant.FixtureClosedRun))
	scan_tester.New(t).NoConcern(constant.UnmeasuredPeersKey, s)
}

func TestDaemonNotClosedFlagged(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureUnclosedRun)
	v["pkg/tool/gotestd/daemon/close.go"] = &fstest.MapFile{
		Data: []byte("package daemon\n"),
	}
	scan_tester.New(t).Concern(
		constant.DaemonNotClosedKey,
		scan_tester.New(t).One(v),
	)
}

func TestDaemonClosedClean(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	v["pkg/tool/gotestd/daemon/close.go"] = &fstest.MapFile{
		Data: []byte("package daemon\n"),
	}
	scan_tester.New(t).NoConcern(
		constant.DaemonNotClosedKey,
		scan_tester.New(t).One(v),
	)
}

func TestSurfaceHoldingDaemonFlagged(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	v["pkg/tool/gotestd/model_context/new.go"] = &fstest.MapFile{
		Data: []byte(
			"package model_context\n\nimport \"example.org/pkg/tool/gotestd/daemon\"\n",
		),
	}
	scan_tester.New(t).Concern(
		constant.SurfaceHoldsDaemonKey,
		scan_tester.New(t).One(v),
	)
}

func TestSurfaceHoldingServiceClean(t *testing.T) {
	v := scan_tester.Daemon(constant.FixtureClosedRun)
	v["pkg/tool/gotestd/model_context/new.go"] = &fstest.MapFile{
		Data: []byte(
			"package model_context\n\nimport \"example.org/pkg/tool/gotestd/service\"\n",
		),
	}
	scan_tester.New(t).NoConcern(
		constant.SurfaceHoldsDaemonKey,
		scan_tester.New(t).One(v),
	)
}

func TestMountOutsideDaemonFlagged(t *testing.T) {
	v := scan_tester.GuardedDaemon()
	v["pkg/tool/gotestd/mount.go"] = &fstest.MapFile{
		Data: []byte("package gotestd\n"),
	}
	scan_tester.New(t).Concern(
		constant.MissingServiceMountKey,
		scan_tester.New(t).One(v),
	)
}

func TestMountInDaemonClean(t *testing.T) {
	v := scan_tester.GuardedDaemon()
	v["pkg/tool/gotestd/daemon/mount.go"] = &fstest.MapFile{
		Data: []byte("package daemon\n"),
	}
	scan_tester.New(t).NoConcern(
		constant.MissingServiceMountKey,
		scan_tester.New(t).One(v),
	)
}
