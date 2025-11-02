package checker

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

type Checker interface {
	Check(strct any) error
}

// WithCheck Добавляет функционал для проверки заполнения структуры юзкейса требуемыми хэндлерами.
type WithCheck struct{}

var ErrInitError = errors.New("initialization error")

// derefToStruct Разворачивает указатели и возвращает reflect.Value структуры.
// Возвращает ошибку с ErrInitError, если передан nil-указатель или неподдерживаемый тип.
func derefToStruct(arg any) (reflect.Value, error) {
	val := reflect.ValueOf(arg)
	for val.Kind() == reflect.Pointer {
		if val.IsNil() {
			return reflect.Value{}, fmt.Errorf("%T %w: nil", arg, ErrInitError)
		}

		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("%T %w: unsupported type, expected struct or *struct", arg, ErrInitError)
	}

	return val, nil
}

func isFieldOptional(tag reflect.StructTag) bool {
	return tag.Get("check") == "optional"
}

// isNilInterfaceOrTypedNil Определяет, является ли интерфейсное поле пустым.
// (либо сам интерфейс nil, либо внутри него типизированный nil для nilable-типов).
func isNilInterfaceOrTypedNil(v reflect.Value) bool {
	if v.Kind() != reflect.Interface {
		return false
	}

	if v.IsNil() {
		return true
	}

	u := v.Elem()
	k := u.Kind()

	if k == reflect.Pointer || k == reflect.Map || k == reflect.Slice || k == reflect.Func || k == reflect.Chan || k == reflect.Interface {
		return u.IsNil()
	}

	return false
}

// Check Инициирует проверку заполнения структуры юзкейса.
// Собирает перечень незаполненных хэндлеров и выдаёт их перечень в тексте ошибке.
func (ucc WithCheck) Check(checkingStruct any) error {
	emptyParams := make([]string, 0)

	val, err := derefToStruct(checkingStruct)
	if err != nil {
		return err
	}

	typ := val.Type()

	for i := range val.NumField() {
		sf := typ.Field(i)
		if isFieldOptional(sf.Tag) {
			continue
		}

		f := val.Field(i)
		if f.Kind() == reflect.Pointer {
			if f.IsNil() {
				emptyParams = append(emptyParams, sf.Name)
			}

			continue
		}

		if isNilInterfaceOrTypedNil(f) {
			emptyParams = append(emptyParams, sf.Name)
		}
	}

	if len(emptyParams) == 0 {
		return nil
	}

	return fmt.Errorf(
		"%s %w. Empty required fields: %s",
		val.Type().String(),
		ErrInitError,
		strings.Join(emptyParams, ", "),
	)
}
