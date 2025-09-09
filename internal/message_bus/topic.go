package message_bus

import (
	"fmt"
	"strings"
)

const (
	UpPubTopic    = "iot/%s/%s/up"
	UpSubAllTopic = "iot/+/+/up"

	OnlinePubTopic    = "iot/%s/%s/online"
	OnlineSubAllTopic = "iot/+/+/online"

	OfflineTopic = "iot/%s/%s/offline"
)

var (
	testUpTopic = fmt.Sprintf(UpPubTopic, "product001", "device001")
)

// iot/{productKey}/{deviceName}/up
// iot/{productKey}/{deviceName}/down
//
//iot/+/+/up   全部
//iot/ac001/+/down 下发给ac001产品下的所有设备

// 判断 publishTopic 是否匹配 subscribePattern
func TopicMatch(subPattern, pubTopic string) bool {
	subParts := strings.Split(subPattern, "/")
	pubParts := strings.Split(pubTopic, "/")
	si, pi := 0, 0
	for si < len(subParts) && pi < len(pubParts) {
		switch subParts[si] {
		case "+":
			pi++ // 任意一段
		case "#":
			return si == len(subParts)-1 // # 必须最后
		default:
			if subParts[si] != pubParts[pi] {
				return false
			}
			pi++
		}
		si++
	}
	// 尾部处理：# 可匹配 0 段；其余必须完全对齐
	return (si == len(subParts) && pi == len(pubParts)) ||
		(si == len(subParts)-1 && subParts[si] == "#")
}
