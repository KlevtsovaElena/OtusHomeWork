// консольный менеджер задач
package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode/utf8"
)

// Статусы задач - строковые константы
const (
	StatusNew        = "новая"
	StatusInProgress = "в работе"
	StatusCompleted  = "завершена"
)

const taskCount = 11

// Задача состоит из трёх полей, и каждое поле лежит в своём массиве
// фиксированной длины.
// Задача с номером i - это ids[i], titles[i] и statuses[i] сразу.
var (
	ids    = [taskCount]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	titles = [taskCount]string{
		"Создать таблицу владельцев ЛК (persons)",                          // завершена
		"Создать таблицу ролей (roles)",                                    // завершена
		"Создать таблицу личных кабинетов (users)",                         // завершена
		"Создать crud-пойнт для таблицы persons",                           // завершена
		"Создать crud-пойнт для таблицы roles",                             // завершена
		"Создать crud-пойнт для таблицы users",                             // новая
		"Страница Пользователи в Админ-панели",                             // в работе
		"Форма регистрации в Личном кабинете",                              // в работе
		"Страница профиля в Личном кабинете",                               // новая
		"Реализовать функционал проверки пользователя и роли",              // новая
		"Реализовать функционал создания временного пароля для входа в ЛК", // завершена
	}
	statuses = [taskCount]string{
		StatusCompleted,
		StatusCompleted,
		StatusCompleted,
		StatusCompleted,
		StatusCompleted,
		StatusNew,
		StatusInProgress,
		StatusInProgress,
		StatusNew,
		StatusNew,
		StatusCompleted,
	}
)

func main() {

	// определим кол-во символов максимально длинного названия задачи для форматированного вывода
	maxLenTitle := maxLenTitleTask(titles) + 1

	// Задаём сканер для чтения ввода пользователя
	scanner := bufio.NewScanner(os.Stdin)

menu:
	for {
		fmt.Println()
		fmt.Println("Меню:")
		fmt.Println("  1 - показать все задачи")
		fmt.Println("  2 - сводка по статусам")
		fmt.Println("  3 - показать задачи с фильтрацией по статусу")
		fmt.Println("  4 - выйти")
		fmt.Print("Выберите пункт: ")

		if !scanner.Scan() {
			fmt.Println()
			fmt.Println("Ввод закончился, выходим.")
			break menu
		}

		command := scanner.Text()

		switch command {
		case "1":
			// вывод списка всех задач
			fmt.Println()
			fmt.Println("Все задачи:")

			fmt.Printf("  %-4s %-*s %s\n", "ID", maxLenTitle, "НАЗВАНИЕ", "СТАТУС")

			for i := range taskCount {
				fmt.Printf("  %-4d %-*s %s\n", ids[i], maxLenTitle, titles[i], statuses[i])
			}

		case "2":
			// статистика
			newCount := 0
			inProgressCount := 0
			completedCount := 0

			for i := range taskCount {
				switch statuses[i] {
				case StatusNew:
					newCount++
				case StatusInProgress:
					inProgressCount++
				case StatusCompleted:
					completedCount++
				}
			}

			fmt.Println()
			fmt.Println("Сводка по статусам:")
			fmt.Printf("  %-12s %d\n", StatusNew, newCount)
			fmt.Printf("  %-12s %d\n", StatusInProgress, inProgressCount)
			fmt.Printf("  %-12s %d\n", StatusCompleted, completedCount)

		case "3":
			// показать задачи, отфильтрованные по статусу
			// ввод пользователем статуса
			fmt.Println()
			fmt.Println("Доступные статусы:")
			fmt.Printf("  %s\n", StatusNew)
			fmt.Printf("  %s\n", StatusInProgress)
			fmt.Printf("  %s\n", StatusCompleted)
			fmt.Print("Выберите статус: ")

			if !scanner.Scan() {
				fmt.Println()
				fmt.Println("Ввод закончился, выходим.")
				break // выходим в основное меню
			}

			command := scanner.Text()

			switch command {
			case StatusNew, StatusInProgress, StatusCompleted:
				// вывод списка задач
				fmt.Println()
				fmt.Printf("Задачи со статусом «%s»:\n", command)

				fmt.Printf("  %-4s %-*s %s\n", "ID", maxLenTitle, "НАЗВАНИЕ", "СТАТУС")

				for i := range taskCount {
					if statuses[i] == command {
						fmt.Printf("  %-4d %-*s %s\n", ids[i], maxLenTitle, titles[i], statuses[i])
					}
				}

			default:
				// Неизвестная команда
				// выводим список доступных статусов
				fmt.Println()
				fmt.Printf("Неизвестная команда %q.\n", command)
				fmt.Println("Доступные статусы:")
				fmt.Printf("  %s\n", StatusNew)
				fmt.Printf("  %s\n", StatusInProgress)
				fmt.Printf("  %s\n", StatusCompleted)

			}
		case "4":
			// выход из программы
			fmt.Println("Выход.")
			break menu

		default:
			fmt.Println()
			fmt.Printf("Неизвестная команда %q. Введите 1, 2 или 3.\n", command)

		}

	}

}

// возвращает кол-во символов максимально длинной строки
func maxLenTitleTask(titles [taskCount]string) (maxLen int) {
	for i := 0; i < len(titles); i++ {
		lenStr := utf8.RuneCountInString(titles[i])
		if maxLen < lenStr {
			maxLen = lenStr
		}
	}
	return
}
