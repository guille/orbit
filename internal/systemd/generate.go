package systemd

import (
	"strconv"
	"strings"
	"time"

	"go.guillerg.dev/orbit/internal/config"
)

// execBin returns the quoted command token for ExecStart.
// Empty defaults to bare "orbit".
func execBin(orbitBin string) string {
	if orbitBin == "" {
		orbitBin = "orbit"
	}
	return strconv.Quote(orbitBin)
}

// serviceUnit builds a oneshot service running execStart from the home directory.
func serviceUnit(unitName, description, execStart string) Unit {
	return Unit{Name: unitName, Content: `[Unit]
Description=` + description + `

[Service]
Type=oneshot
WorkingDirectory=%h
SyslogIdentifier=` + StreamIdentifier(unitName) + `
ExecStart=` + execStart + `
`}
}

// timerUnit builds a timer firing on the union of the given OnCalendar
// expressions. settings holds the remaining [Timer] lines, one per element.
func timerUnit(unitName, description string, schedule []string, settings ...string) Unit {
	lines := []string{"[Unit]", "Description=" + description, "", "[Timer]"}
	for _, expr := range schedule {
		lines = append(lines, "OnCalendar="+expr)
	}
	lines = append(lines, settings...)
	lines = append(lines, "", "[Install]", "WantedBy=timers.target", "")
	return Unit{Name: unitName, Content: strings.Join(lines, "\n")}
}

// GenerateTaskUnits generates units for a task.
// Without a schedule only a service unit is generated (no timer). Otherwise the
// timer fires on the union of the given OnCalendar expressions.
func GenerateTaskUnits(name string, schedule []string, onMissed config.OnMissedPolicy, orbitBin string) []Unit {
	units := []Unit{
		serviceUnit(TaskServiceName(name), "Orbit task "+name, execBin(orbitBin)+" _run "+name),
	}
	if len(schedule) == 0 {
		return units
	}

	persistent := "Persistent=true"
	if onMissed == config.OnMissedSkip {
		persistent = "Persistent=false"
	}
	return append(units, timerUnit(TaskTimerName(name), "Timer for orbit task "+name, schedule, persistent))
}

// GenerateReminderUnits generates service and timer units for a reminder.
// The timer fires on the union of the given OnCalendar expressions.
func GenerateReminderUnits(name string, schedule []string, orbitBin string) []Unit {
	return []Unit{
		serviceUnit(ReminderServiceName(name), "Orbit reminder "+name, execBin(orbitBin)+" _notify "+name),
		timerUnit(ReminderTimerName(name), "Timer for orbit reminder "+name, schedule, "Persistent=true"),
	}
}

// GenerateSnoozeTimer generates a persistent snooze timer for a reminder.
// The timer triggers the reminder's existing service unit at the specified time.
func GenerateSnoozeTimer(name string, until time.Time) Unit {
	return timerUnit(SnoozeTimerName(name), "Snooze timer for orbit reminder "+name,
		[]string{until.Format("2006-01-02 15:04:05")},
		"Persistent=true", "Unit="+ReminderServiceName(name))
}
