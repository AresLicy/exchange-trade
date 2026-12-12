package utils

import (
	"github.com/bwmarrin/snowflake"
)

var node *snowflake.Node

// Init 初始化 ID 生成器，需要在程序启动时调用一次
func SnowFlakeInit(nodeNumber int64) error {
	var err error
	// 创建一个节点，节点编号的范围是 0-1023 [citation:3]
	// 在分布式部署中，每个服务实例必须使用不同的 nodeNumber，否则可能生成重复 ID [citation:3][citation:11]
	node, err = snowflake.NewNode(nodeNumber)
	return err
}

// GenerateID 生成一个新的雪花 ID，返回 int64 类型
func GenerateID() int64 {
	if node == nil {
		panic("snowflake node not initialized, call SnowFlakeInit first")
	}
	return node.Generate().Int64()
}

// GenerateIDString 生成一个新的雪花 ID，返回字符串类型
func GenerateIDString() string {
	if node == nil {
		panic("snowflake node not initialized, call SnowFlakeInit first")
	}
	return node.Generate().String()
}
