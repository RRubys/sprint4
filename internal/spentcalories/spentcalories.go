package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65     // средняя длина шага.
	mInKm                      = 1000     // количество метров в километре.
	minInH                     = 60       // количество минут в часе.
	stepLengthCoefficient      = 0.45     // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5      // коэффициент для расчета калорий при ходьбе
	walkingActivityName        = "Ходьба" // Название активности, обозначающее ходьбу
	runningActivityName        = "Бег"    // Название активности, обозначающее бег
)

var (
	parseError                = errors.New("ошибка парсинга строки согласно требуемому формату")
	stepsConversionError      = errors.New("ошибка конвертирования переданного количества шагов в int")
	durationConversionError   = errors.New("ошибка конвертации переданной длительности прогулки в time.Duration")
	unrecognizedActivityError = errors.New("неизвестный тип тренировки")
	wrongArgumentsError       = errors.New("некорректные входные параметры")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// Парсинг строки и проверка корректности результата
	dataParsed := strings.Split(data, ",")
	if len(dataParsed) != 3 {
		return 0, "", time.Duration(0), parseError
	}

	// Конвертация аргументов к требуемым типам
	steps, err := strconv.Atoi(dataParsed[0])
	if err != nil {
		return 0, "", time.Duration(0), stepsConversionError
	}
	duration, err := time.ParseDuration(dataParsed[2])
	if err != nil {
		return 0, "", time.Duration(0), durationConversionError
	}

	// Проверка неотрицательности числа шагов и длительности тренировки
	if (steps <= 0) || (duration <= 0) {
		return 0, "", time.Duration(0), wrongArgumentsError
	}

	// Возврат требуемых величин (dataParsed[1] - вид активности)
	return steps, dataParsed[1], duration, nil
}

func distance(steps int, height float64) float64 {
	return height * stepLengthCoefficient * float64(steps) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверка, что duration > 0
	if duration <= 0 {
		return 0
	}

	// Вычисление и возврат средней скорости
	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// Получение информации из data с помощью ParseTraning
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err.Error())
		return "", err
	}

	// Проверка вида тренировки и вычисление дистанции, средней скорости и калорий
	var (
		activityCalories float64
	)
	switch activity {
	case walkingActivityName:
		activityCalories, err = WalkingSpentCalories(steps, weight, height, duration)
	case runningActivityName:
		activityCalories, err = RunningSpentCalories(steps, weight, height, duration)
	default:
		return "", unrecognizedActivityError
	}
	if err != nil {
		return "", err
	}
	activityDistance := distance(steps, height)
	activityMeanSpeed := meanSpeed(steps, height, duration)

	// Возврат строки в требуемом формате
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), activityDistance, activityMeanSpeed, activityCalories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверка аргументов
	if (steps <= 0) || (duration <= 0) || (weight <= 0) || (height <= 0) {
		return 0, wrongArgumentsError
	}
	// Вычисление и возврат значения
	return (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверка аргументов
	if (steps <= 0) || (duration <= 0) || (weight <= 0) || (height <= 0) {
		return 0, wrongArgumentsError
	}
	// Вычисление и возврат значения
	return walkingCaloriesCoefficient * (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}
