package store

func LubeKey(unit string) string {
	return "lube/pressure/" + unit
}

func SealKey(unit string) string {
	return "seal/gas/" + unit
}

func GuideKey(unit string) string {
	return "guide/vane/" + unit
}

func GuideLockKey(unit string) string {
	return "guide/lock/" + unit
}

func SetpointKey(unit string) string {
	return "guide/setpoint/" + unit
}

func GovernorKey(unit string) string {
	return "governor/curve/" + unit
}

func SyncKey(unit string) string {
	return "sync/breaker/" + unit
}

func TurbineKey(unit string) string {
	return "turbine/state/" + unit
}

func BypassKey(unit string) string {
	return "bypass/valve/" + unit
}

func BypassLatchKey(unit string) string {
	return "bypass/latch/" + unit
}

func DustKey(unit string) string {
	return "dust/latch/" + unit
}

func AuditKey(unit string) string {
	return "audit/events/" + unit
}

func PlantKey() string {
	return "plant/info"
}

func UnitKey(id string) string {
	return "ns/units/" + id
}

func AuditPrefix() string {
	return "audit/events"
}
