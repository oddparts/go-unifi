package capturelock

import (
	"fmt"
	"strings"
)

// ControllerFromLabels reads which build a UniFi OS Server image carries.
func ControllerFromLabels(labels map[string]string) (Controller, error) {
	c := Controller{
		Product:    labels["org.opencontainers.image.title"],
		UOSVersion: labels["org.opencontainers.image.version"],
	}
	if c.Product != "unifi-os-server" {
		return Controller{}, fmt.Errorf("image is %q; only a unifi-os-server image can be measured", c.Product)
	}
	// 11.1.61-38169-1: version, application build, package revision.
	parts := strings.Split(labels["org.unifi-containers.network-version"], "-")
	if len(parts) < 2 || c.UOSVersion == "" {
		return Controller{}, fmt.Errorf("image labels name no Network build and UniFi OS version: %v", labels)
	}
	c.NetworkVersion = parts[0]
	c.Build = fmt.Sprintf("v%s+atag-%s-%s", parts[0], parts[0], parts[1])
	return c, nil
}

// CarriedBy fails unless an image with these labels holds the captured build.
func (l Lock) CarriedBy(labels map[string]string) error {
	c, err := ControllerFromLabels(labels)
	if err != nil {
		return err
	}
	if c.Build != l.Controller.Build || c.UOSVersion != l.Controller.UOSVersion {
		return fmt.Errorf("the image carries Network %s on UniFi OS %s, but the capture is %s on %s",
			c.Build, c.UOSVersion, l.Controller.Build, l.Controller.UOSVersion)
	}
	return nil
}
