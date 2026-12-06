package schema

import (
	"bytes"
	"os"
	"strconv"
	"strings"
)

var (
	itoa  = strconv.Itoa
	atoi  = strconv.Atoi
	fint  = strconv.FormatInt
	puint = strconv.ParseUint
)

var (
	bLC  = bytes.ToLower
	bEQ  = bytes.Equal
	bEQF = bytes.EqualFold
)

var (
	sLC = strings.ToLower
)

var (
	getEnv = os.Getenv
)

type strBuilder = strings.Builder
