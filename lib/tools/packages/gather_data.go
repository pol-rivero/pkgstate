package packages

import (
	"fmt"

	"github.com/pol-rivero/pkgstate/lib/common"
	"github.com/pol-rivero/pkgstate/lib/common/config"
)

func (l *PackagesTool) GatherData(config *config.Config) error {
	l.DesiredPackages = config.Packages
	packageManager := l.getPackageManager()

	allPackages, err := packageManager.GetAllInstalledPackages()
	if err != nil {
		return fmt.Errorf("error getting all installed packages: %v", err)
	}
	l.AllInstalledPackages = common.SortAndDeduplicate(allPackages)

	explicitlyInstalled, err := packageManager.GetExplicitlyInstalledPackages()
	if err != nil {
		return fmt.Errorf("error getting explicitly installed packages: %v", err)
	}
	l.ExplicitlyInstalledPackages = common.SortAndDeduplicate(explicitlyInstalled)

	return nil
}
