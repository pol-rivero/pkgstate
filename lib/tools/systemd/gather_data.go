package systemd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pol-rivero/pkgstate/lib/common"
	"github.com/pol-rivero/pkgstate/lib/common/config"
	"github.com/pol-rivero/pkgstate/lib/common/log"
)

func (l *SystemdTool) GatherData(config *config.Config) error {
	desiredUnits := systemdUnitCollectionFromMap(getDesiredUnits(config, l.SystemScope))
	if len(desiredUnits) == 0 {
		log.Info("Skipping systemd (%s): no desired units found", getScopeFlag(l.SystemScope))
		return nil
	}
	currentUnits, err := getCurrentUnits(l.SystemScope)
	if err != nil {
		return err
	}
	currentUnitsCollection := systemdUnitCollectionFromListUnitFilesOutput(currentUnits)
	if err := resolveInstances(currentUnitsCollection, desiredUnits, l.SystemScope); err != nil {
		return err
	}
	l.UnitMismatches = getUnitMismatches(currentUnitsCollection, desiredUnits)
	checkNonExistentUnits(currentUnitsCollection, desiredUnits, l.SystemScope)
	return nil
}

func getCurrentUnits(systemScope bool) ([]SystemdListUnitFilesOutput, error) {
	jsonOutput, err := common.RunCommandGetOutput("systemctl", getScopeFlag(systemScope), "list-unit-files", "--all", "--no-pager", "--output=json")
	if err != nil {
		return nil, err
	}
	output := []SystemdListUnitFilesOutput{}
	if err := json.Unmarshal([]byte(jsonOutput), &output); err != nil {
		return nil, fmt.Errorf("error parsing systemctl list-unit-files output: %w", err)
	}
	return output, nil
}

func checkNonExistentUnits(currentUnits, desiredUnits SystemdUnitCollection, systemScope bool) {
	for unitName := range desiredUnits {
		if _, exists := currentUnits[unitName]; !exists {
			log.Warning("Systemd [%s] unit '%s' doesn't exist!", getScopeFlag(systemScope), unitName)
		}
	}
}

func getScopeFlag(systemScope bool) string {
	if systemScope {
		return "--system"
	} else {
		return "--user"
	}
}

func getDesiredUnits(config *config.Config, systemScope bool) map[string]string {
	if systemScope {
		return config.SystemUnits
	} else {
		return config.UserUnits
	}
}

// list-unit-files may list only the template. Its state can differ from the instance's.
func resolveInstances(current, desired SystemdUnitCollection, systemScope bool) error {
	for name := range desired {
		if _, listed := current[name]; listed {
			continue
		}
		prefix, instance, ok := strings.Cut(string(name), "@")
		dot := strings.LastIndexByte(instance, '.')
		if !ok || dot <= 0 {
			continue
		}
		if _, exists := current[SystemdUnitName(prefix+"@"+instance[dot:])]; !exists {
			continue
		}

		state, err := common.RunCommandGetOutput("systemctl", getScopeFlag(systemScope), "is-enabled", "--", string(name))
		// is-enabled also exits nonzero for valid disabled and masked units.
		switch state {
		case "not-found":
			continue
		case "disabled", "masked", "masked-runtime", "linked", "linked-runtime":
		default:
			if err != nil {
				return err
			}
		}
		current[name] = SystemdUnitState(state)
	}
	return nil
}
