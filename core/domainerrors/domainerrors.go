package domainerrors

import "fmt"

var (
	InvalidIndex error = fmt.Errorf("invalid index")
)
