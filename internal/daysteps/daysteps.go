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
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parametrs := strings.Split(datastring, ",")
	if len(parametrs) != 2 {
		return errors.New("Некорректное количество параметров")
	}
	steps, err := strconv.Atoi(parametrs[0])
	if err != nil {
		return errors.New("Некорректное количество шагов")
	}

	timeDur, err := time.ParseDuration(parametrs[1])
	if err != nil {
		return errors.New("Некорректная продолжительность")
	}
	if steps <= 0 || timeDur <= 0 {
		return errors.New("Некорректное параметров")
	}
	ds.Steps = steps
	ds.Duration = timeDur
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return result, nil
}
