package utils

import (
	"fibonacci/core/config"
	"fibonacci/core/domainerrors"
	"strconv"
)

func CheckMax(n string) (bool, error) {
	index, err := strconv.Atoi(n)
	if err != nil {
		return false, domainerrors.InvalidIndex
	}

	if index > config.MAX_INDEX {
		return true, nil
	}

	return false, nil
}
