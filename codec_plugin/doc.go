package codec_plugin

// 自定义协议解析插件， 通过golang的插件实现热插拔， 即不重启进程， 加载编解码器

//linux :
//go build -buildmode=plugin -o test_codec.so byte_codec_for_plugin.go
