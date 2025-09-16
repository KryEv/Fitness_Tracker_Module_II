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

type DaySteps struct {
	Steps    int           // количество шагов
	Duration time.Duration // длительность прогулки
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {

	parseData := strings.Split(datastring, ",")

	if len(parseData) != 2 {
		return errors.New("incorrect input data")
	}

	step, err := strconv.Atoi(parseData[0])
	if err != nil {
		return fmt.Errorf("invalid step format: %w", err)
	}
	if step <= 0 {
		return errors.New("the number of steps is less than zero")
	}
	ds.Steps = step

	duration, err := time.ParseDuration(parseData[1])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	if duration <= time.Duration(0) {
		return errors.New("duration <= 0")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	var calor float64
	var err error

	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height) // дистанция
	if dist <= 0 {
		return "", errors.New("incorrect Distance")
	}

	calor, err = spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	str := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calor)

	return str, nil
}
