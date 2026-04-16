package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	var (
		ErrNegativeSteps   = errors.New("количество шагов отрицательное")
		ErrInvalidHeight   = errors.New("рост должен быть положительным")
		ErrInvalidWeight   = errors.New("вес должен быть положительным")
		ErrInvalidduration = errors.New("длительность должна быть положительной")
	)

	switch {
	case steps < 0:
		return 0, ErrNegativeSteps

	case weight < 0:
		return 0, ErrInvalidWeight

	case height < 0:
		return 0, ErrInvalidHeight

	case duration < 0:
		return 0, ErrInvalidduration
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	spentCalories := (weight * meanSpeed * durationInMinutes) / minInH

	walkingSpentCalories := spentCalories * walkingCaloriesCoefficient

	return walkingSpentCalories, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	var (
		ErrNegativeSteps   = errors.New("количество шагов отрицательное")
		ErrInvalidHeight   = errors.New("рост должен быть положительным")
		ErrInvalidWeight   = errors.New("вес должен быть положительным")
		ErrInvalidduration = errors.New("длительность должна быть положительной")
	)

	switch {
	case steps < 0:
		return 0, ErrNegativeSteps

	case weight < 0:
		return 0, ErrInvalidWeight

	case height < 0:
		return 0, ErrInvalidHeight

	case duration < 0:
		return 0, ErrInvalidduration
	}

	meanSpeed := MeanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	spentCalories := (weight * meanSpeed * durationInMinutes) / minInH

	return spentCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if steps < 0 {
		return 0
	}

	if duration < 0 {
		return 0
	}

	var distance float64

	distance = Distance(steps, height)
	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	var length float64
	length = height * stepLengthCoefficient
	return length * float64(steps) / mInKm
}
