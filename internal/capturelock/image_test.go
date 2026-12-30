package capturelock

import "testing"

func TestCarriedByWantsTheCapturedBuild(t *testing.T) {
	lock := Lock{Controller: Controller{Build: "v12.0.1+atag-12.0.1-40000", NetworkVersion: "12.0.1", UOSVersion: "6.1.0-2"}}
	for _, tc := range []struct {
		title, uos, network string
		ok                  bool
	}{
		{"unifi-os-server", "6.1.0-2", "12.0.1-40000-1", true},
		{"unifi-os-server", "6.1.0-2", "12.0.1-40001-1", false},
		{"unifi-os-server", "6.1.0-3", "12.0.1-40000-1", false},
		{"unifi-os-server", "6.1.0-2", "", false},
		{"unifi-network", "6.1.0-2", "12.0.1-40000-1", false},
	} {
		err := lock.CarriedBy(map[string]string{
			"org.opencontainers.image.title": tc.title, "org.opencontainers.image.version": tc.uos,
			"org.unifi-containers.network-version": tc.network,
		})
		if (err == nil) != tc.ok {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}
