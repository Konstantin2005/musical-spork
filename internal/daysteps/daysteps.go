package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	array := strings.Split(datastring, ",")

	if len(array) != 2 {
		return errors.New("invalid data")
	}

	//array[0] = количествно шагов string"123"
	val, err := strconv.Atoi(array[0])
	if err != nil {
		return err
	}
	if val <= 0 {
		return errors.New("steps must be positive")
	}
	ds.Steps = val

	// array[1]=время прогулки string"3h50m"
	duration, err := time.ParseDuration(array[1])
	if err != nil {
		return err
	}
	if duration.Seconds() <= 0 {
		return errors.New("duration must be positive")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	distanse := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distanse, calories)

	return result, nil
}
