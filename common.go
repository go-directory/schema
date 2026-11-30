package schema

import (
	"github.com/go-directory/common"
)

type counter = common.Counter

func init() {
	common.LogLevel = LogLevel
}
