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
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	parametrs := strings.Split(datastring, ",")
	if len(parametrs) != 3 {
		return errors.New("Некорректные входные данные")
	}
	steps, err := strconv.Atoi(parametrs[0])
	if err != nil {
		return errors.New("Некорректные входные данные")
	}

	trainingTime, err := time.ParseDuration(parametrs[2])
	if err != nil {
		return errors.New("Некорректные входные данные")
	}
	if steps <= 0 || trainingTime <= 0 {
		return errors.New("Некорректное параметров")
	}
	t.Steps = steps
	t.Duration = trainingTime
	t.TrainingType = parametrs[1]
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	var calories float64
	var err error
	switch t.TrainingType {
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", errors.New("ошибка в функции подсчета калорий ")
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil

}
