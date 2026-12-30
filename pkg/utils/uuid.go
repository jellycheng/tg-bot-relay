package utils

import (
	"fmt"
	"sync"

	"github.com/bwmarrin/snowflake"
)

const uuidNodeID int64 = 1

var (
	uuidOnce sync.Once
	uuidNode *snowflake.Node
	uuidErr  error
)

// UUID 使用 snowflake 生成唯一 ID，并以十进制字符串返回。
func UUID() (string, error) {
	uuidOnce.Do(func() {
		uuidNode, uuidErr = snowflake.NewNode(uuidNodeID)
		if uuidErr != nil {
			uuidErr = fmt.Errorf("init snowflake node: %w", uuidErr)
		}
	})
	if uuidErr != nil {
		return "", uuidErr
	}
	return uuidNode.Generate().String(), nil
}
