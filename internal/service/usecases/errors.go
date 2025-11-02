package usecases

import (
	"errors"
	"fmt"
)

var ErrRequiredParam = errors.New("required struct param")

func InitError(usecase, notInitiatedParam string) error {
	return fmt.Errorf("%w: %s for usecase %s is empty", ErrRequiredParam, usecase, notInitiatedParam)
}
