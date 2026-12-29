package livetest

import (
	"os"

	"oddparts.dev/unifi-containers/testkit"
)

// Images from github.com/oddparts/unifi-containers, pinned by digest because the
// tags are rebuilt in place. Renovate reads the trailing markers.
const (
	// defaultImage is the standalone simulation image of the floor release.
	// Bump it when schemas/FLOOR_VERSION bumps.
	defaultImage = "ghcr.io/oddparts/unifi-network:10.6.109-sim@sha256:2541173df68864539443189108a3ec067aa1e7444045beff77ff505e1fbaf009" // renovate: datasource=docker

	// uosDefaultImage is the UniFi OS Server simulation image of the floor
	// release; TestIntegrationControllerBoots fails when the two part company.
	uosDefaultImage = "ghcr.io/oddparts/unifi-os-server:10.6.109-uos6.0.24-sim@sha256:aea618f67fdf27aa16be13d7b1c2b420d40ad54ead7c8e8336101aed7004cf55" // renovate: datasource=docker

	// uosSeededImage is UniFi OS Server in real mode with an owner seeded,
	// carrying the captured release.
	uosSeededImage = "ghcr.io/oddparts/unifi-os-server:11.1.61-uos6.0.24-seeded@sha256:56199c44b76d9f2139602271b013cfd17fdb5cc1b7698e3632a53dc942f0fa50" // renovate: datasource=docker
)

func imageFromEnv() string {
	if img := os.Getenv("UNIFI_TEST_IMAGE"); img != "" {
		return img
	}
	return defaultImage
}

func uosImageFromEnv() string {
	if img := os.Getenv("UNIFI_UOS_IMAGE"); img != "" {
		return img
	}
	return uosDefaultImage
}

func uosSeededImageFromEnv() string {
	if img := os.Getenv("UNIFI_UOS_SEEDED_IMAGE"); img != "" {
		return img
	}
	return uosSeededImage
}

func standaloneOptions() testkit.Options {
	return testkit.Options{Image: imageFromEnv(), Env: map[string]string{
		// The controller's own log is the only evidence of a failed boot.
		"UNIFI_STDOUT": "true",
		"TZ":           "Etc/UTC",
		// Simulation mode fabricates a demo fleet of devices that never
		// inform; its gateway would take the site's only gateway slot.
		"DEMO_NUM_UAP": "0",
		"DEMO_NUM_UGW": "0",
		"DEMO_NUM_USW": "0",
	}}
}

// uosEnv tells systemd it runs in a container; without it a restarted console
// comes up read-only. Older images do not set it themselves.
var uosEnv = map[string]string{"container": "docker"}

func uosOptions() testkit.Options {
	return testkit.Options{Image: uosImageFromEnv(), Env: uosEnv}
}

func seededOptions() testkit.Options {
	return testkit.Options{Image: uosSeededImageFromEnv(), Env: uosEnv}
}
