package audit

const (
	KindLubePressure   = "lube.pressure"
	KindGuideOpen      = "guide.open"
	KindGuideClose     = "guide.close"
	KindGuideUnload    = "guide.unload"
	KindGuideRelease   = "guide.release"
	KindGuideLock      = "guide.lock"
	KindSealGas        = "seal.gas"
	KindSealStop       = "seal.stop"
	KindTurningStart   = "turning.start"
	KindTurningStop    = "turning.stop"
	KindBreakerClose   = "breaker.close"
	KindBreakerOpen    = "breaker.open"
	KindTrip           = "trip"
	KindLoadShed       = "load.shed"
	KindBypassOpen     = "bypass.open"
	KindBypassClose    = "bypass.close"
	KindBypassLatch    = "bypass.latch"
	KindBypassClear    = "bypass.clear"
	KindDustAlarm      = "dust.alarm"
	KindDustBlowback   = "dust.blowback"
	KindDustClear      = "dust.clear"
	KindRecalibrate    = "governor.recalibrate"
	KindDispatch       = "dispatch.setpoint"
	KindAdjust         = "governor.adjust"
	KindStopComplete   = "stop.complete"
)

var kindLabels = map[string]string{
	KindLubePressure: "润滑油压",
	KindGuideOpen:    "导叶开启",
	KindGuideClose:   "导叶关闭",
	KindGuideUnload:  "导叶泄放",
	KindGuideRelease: "导叶释放",
	KindGuideLock:    "导叶锁止",
	KindSealGas:      "轴封供气",
	KindSealStop:     "轴封停气",
	KindTurningStart: "盘车投入",
	KindTurningStop:  "盘车停止",
	KindBreakerClose: "断路器合闸",
	KindBreakerOpen:  "断路器分闸",
	KindTrip:         "保护跳闸",
	KindLoadShed:     "甩负荷",
	KindBypassOpen:   "旁通阀打开",
	KindBypassClose:  "旁通阀关闭",
	KindBypassLatch:  "旁通闩锁",
	KindBypassClear:  "旁通解除",
	KindDustAlarm:    "除尘压差告警",
	KindDustBlowback: "除尘清灰",
	KindDustClear:    "除尘闩锁解除",
	KindRecalibrate:  "调速器标定",
	KindDispatch:     "负荷指令",
	KindAdjust:       "调速自动调节",
	KindStopComplete: "停运完成",
}

func KindLabel(kind string) string {
	if label, ok := kindLabels[kind]; ok {
		return label
	}
	return kind
}

func AllKinds() []string {
	kinds := make([]string, 0, len(kindLabels))
	for kind := range kindLabels {
		kinds = append(kinds, kind)
	}
	return kinds
}

func IsKnownKind(kind string) bool {
	_, ok := kindLabels[kind]
	return ok
}
