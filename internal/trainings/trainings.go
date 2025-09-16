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
	Steps                 int           // количество шагов, проделанных за тренировку
	TrainingType          string        // тип тренировки(бег или ходьба)
	Duration              time.Duration // длительность тренировки
	personaldata.Personal               // встроенная структура Personal из пакета personaldata

}

func (t *Training) Parse(datastring string) (err error) {

	parseData := strings.Split(datastring, ",")

	if len(parseData) != 3 {
		return errors.New("incorrect input data")
	}

	step, err := strconv.Atoi(parseData[0])
	if err != nil {
		return fmt.Errorf("invalid step format: %w", err)
	}
	if step <= 0 {
		return errors.New("the number of steps is less than zero")
	}
	t.Steps = step

	t.TrainingType = parseData[1]

	duration, err := time.ParseDuration(parseData[2])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w", err)
	}
	if duration <= time.Duration(0) {
		return errors.New("duration <= 0")
	}
	t.Duration = duration

	return nil

}

func (t Training) ActionInfo() (string, error) {
	var calor float64
	var err error

	dist := spentenergy.Distance(t.Steps, t.Personal.Height) // дистанция

	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration) // средняя скорость

	switch t.TrainingType {
	case "Бег":
		calor, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}

	case "Ходьба":
		calor, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}

	default:
		return "", errors.New("неизвестный тип тренировки")

	}

	str := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, speed, calor)

	return str, nil

}
