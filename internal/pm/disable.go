package pm

import (
	"fmt"
	"strings"

	"gonv/internal/config"
)

// Disable removes a package manager's binaries from the install
// directory identified by installName.
func Disable(installName, name string) error {
	nodeDir, err := config.InstallDir(installName)
	if err != nil {
		return err
	}
	switch strings.ToLower(name) {
	case "pnpm":
		return removePnpm(nodeDir)
	case "yarn":
		return removeYarn(nodeDir)
	default:
		return fmt.Errorf("unsupported package manager %q (supported: pnpm, yarn)", name)
	}
}
