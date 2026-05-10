package logger

import "fmt"

// Хелперы для конфигурации типовых сообщений

func FailedToGetMsg(entity string) string {
	return fmt.Sprintf("failed to get %s", entity)
}

func FailedToCreateMsg(entity string) string {
	return fmt.Sprintf("failed to create %s", entity)
}

func NotFoundMsg(entity string) string {
	return fmt.Sprintf("%s not found", entity)
}

func SuccessCreateMsg(entity string) string {
	return fmt.Sprintf("%s successfully created", entity)
}
