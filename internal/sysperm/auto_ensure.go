package sysperm

import (
	"strings"
	"sync"
	"time"

	"opensidervscode/internal/log"
)

const autoEnsureWindow = 45 * time.Second

var (
	autoEnsureMu   sync.Mutex
	autoEnsureLast map[Capability]time.Time
)

// AutoEnsureUpdate checks a live tool_call update and opens permission
// onboarding when a needed capability is missing. Callers are responsible for
// excluding replayed, idle, utility, title and unattended updates.
func AutoEnsureUpdate(update map[string]any) {
	capabilities := CapabilitiesForUpdate(update)
	if len(capabilities) == 0 {
		return
	}
	now := time.Now()
	var fresh []Capability
	autoEnsureMu.Lock()
	if autoEnsureLast == nil {
		autoEnsureLast = map[Capability]time.Time{}
	}
	for _, capability := range capabilities {
		if last, ok := autoEnsureLast[capability]; ok && now.Sub(last) < autoEnsureWindow {
			continue
		}
		autoEnsureLast[capability] = now
		fresh = append(fresh, capability)
	}
	autoEnsureMu.Unlock()
	if len(fresh) == 0 {
		return
	}
	go func() {
		report, opened, err := Ensure(fresh, "")
		if err != nil {
			log.Log("permission ensure failed: " + err.Error())
			return
		}
		if opened {
			names := make([]string, 0, len(fresh))
			for _, capability := range fresh {
				names = append(names, string(capability))
			}
			log.Log("permission onboarding opened for " + strings.Join(names, ",") + " (" + report.Platform + ")")
		}
	}()
}
