package usecases

import (
	"fmt"

	"github.com/smgladkovskiy/tasks/jiraWorklog/pkg/checker"
)

// Configuration Функциональные опции для юзкейсов.
type Configuration[T any] func(uc T) error

//// WithNowFunc Конфигурирует генератор текущей метки времени, который может использоваться в юзкейсе.
//func WithNowFunc[T now.WithNowGeneratorable](nowFunc now.Generatorable) Configuration[T] {
//	return func(uc T) error {
//		uc.SetNowGen(nowFunc)
//
//		return nil
//	}
//}
//
//// WithUUIDFunc Конфигурирует генератор UUID, который может использоваться в юзкейсе.
//func WithUUIDFunc[T uuid.WithUUIDGeneratorable](uuidFunc uuid.Generatorable) Configuration[T] {
//	return func(uc T) error {
//		uc.SetUUIDGen(uuidFunc)
//
//		return nil
//	}
//}
//
//// WithLogger Конфигурирует логгер, который будет использоваться в юзкейсе.
//func WithLogger[T log.WithLoggerable](log log.Logger) Configuration[T] {
//	return func(uc T) error {
//		uc.SetLogger(log)
//
//		return nil
//	}
//}

// New Конструктор юзкейса с применением функциональных опций.
// Проверяет валидность всех опций и возвращает ошибку, если какая-либо из них некорректна.
// Также вызывает метод Check у юзкейса и возвращает ошибку, если проверка не пройдена.
//
// Пример использования:
//
//		uc, err := usecase.New[*myUberLogic.UseCase](
//	    	myUberLogic.WithSomeDependency(dep),
//			myUberLogic.WithAnotherConfig(value),
//			usecase.WithNowFunc(myNowFunc),
//			usecase.WithUUIDFunc(myUUIDFunc),
//			// другие конфигурации...
//		)
//		if err != nil {
//			// обработка ошибки
//		}
//
//		// использование uc...
func New[T checker.Checker](cfgs ...Configuration[*T]) (*T, error) {
	var uc T

	// Apply all Configurations passed in
	for _, cfg := range cfgs {
		if cfg == nil {
			return nil, checker.ErrInitError
		}

		err := cfg(&uc)
		if err != nil {
			return nil, err
		}
	}

	if err := uc.Check(uc); err != nil {
		return nil, fmt.Errorf("usecase %T check error: %w", uc, err)
	}

	return &uc, nil
}
