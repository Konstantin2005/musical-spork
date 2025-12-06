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
	if ok := validate(steps, weight, height, duration); ok != nil {
		return 0, ok
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	if calories <= 0 {
		return 0, errors.New("incorrect calculations")
	}

	return calories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if err := validate(steps, weight, height, duration); err != nil {
		return 0, err
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	calories := (weight * meanSpeed * durationInMinutes) / minInH

	if calories <= 0 {
		return 0, errors.New("incorrect calculations")
	}
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration.Seconds() <= 0 {
		return 0
	}
	if steps <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	if distance < 0 {
		return 0
	}

	sped := distance / duration.Hours()
	return sped
}

func Distance(steps int, height float64) float64 {

	longStep := height * stepLengthCoefficient
	distance := float64(steps) * longStep

	return distance / mInKm
}
func validate(steps int, weight, height float64, duration time.Duration) error {
	switch {
	case steps <= 0:
		return errors.New("steps must be greater than zero")
	case weight <= 0:
		return errors.New("weight must be greater than zero")
	case height <= 0:
		return errors.New("height must be greater than zero")
	case duration.Seconds() <= 0:
		return errors.New("invalid parameters")
	}
	return nil
}
