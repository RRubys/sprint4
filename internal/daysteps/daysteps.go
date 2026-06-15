package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

var (
	parseError              = errors.New("ошибка парсинга строки согласно требуемому формату")
	stepsConversionError    = errors.New("ошибка конвертирования переданного количества шагов в int")
	durationConversionError = errors.New("ошибка конвертации переданной длительности прогулки в time.Duration")
	wrongArgumentsError     = errors.New("некорректные входные параметры")
)

func parsePackage(data string) (int, time.Duration, error) {
	// Парсинг строки и проверка корректности результата
	dataParsed := strings.Split(data, ",")
	if len(dataParsed) != 2 {
		return 0, time.Duration(0), parseError
	}

	// Конвертация аргументов к требуемым типам
	steps, err := strconv.Atoi(dataParsed[0])
	if err != nil {
		return 0, time.Duration(0), stepsConversionError
	}
	duration, err := time.ParseDuration(dataParsed[1])
	if err != nil {
		return 0, time.Duration(0), durationConversionError
	}

	// Проверка неотрицательности числа шагов и длительности тренировки
	if (steps <= 0) || (duration <= 0) {
		return 0, time.Duration(0), wrongArgumentsError
	}

	// Возврат требуемых величин
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// Парсинг переданной строки с помощью parsePackage
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err.Error())
		return ""
	}

	// Вычисление дистанции и числа калорий
	distance := stepLength * float64(steps) / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println(err.Error())
		return ""
	}

	// Возврат строки в требуемом формате
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
}
