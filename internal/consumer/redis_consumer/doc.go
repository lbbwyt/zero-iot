package redis_consumer

//由于redis series 的DataPoint的value字段是float64 类型的，只能存储数值类型的属性
//type DataPoint struct {
//	Timestamp int64
//	Value     float64
//}
//为更直观查询到设备上报的信息， 建议DataPoint 为
//
//type DataPoint struct {
//	Timestamp int64 //系统接受时间
//	Value     string//codec_plugin 解析的map[string] interface{}
//}
