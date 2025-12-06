package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	array := strings.Split(datastring, ",") //array[0] = Steps , array[1] = вид активности , array[2] = придолжительность аквтиыности

	if len(array) != 3 {
		return errors.New("not enough arguments")
	}

	//array[0] = Steps string"123"
	Steps, err := strconv.Atoi(array[0])
	if err != nil {
		return errors.New("error parsing training data")
	}
	if Steps <= 0 {
		return errors.New("steps is negative")
	}
	t.Steps = Steps

	//array[1] = вид активности
	if array[1] == "" {
		return errors.New("there is a kind of acticity")
	}
	t.TrainingType = array[1]

	//array[2] = придолжительность аквтивности string"1h39min"
	duration, err := time.ParseDuration(array[2])
	if err != nil {
		return errors.New("error parsing training data")
	}
	if duration.Seconds() <= 0 {
		return errors.New("duration is negative")
	}
	t.Duration = duration

	return nil

}

func (t Training) ActionInfo() (string, error) {
	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
	default:
		err := errors.New("неизвестный тип тренировки")
		return "", err
	}

	distans := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distans, speed, calories)

	return result, nil
}
