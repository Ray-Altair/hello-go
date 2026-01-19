package main

import (
	"bufio"     // чтение строк (для Y/N)
	"fmt"       // вывод текста в консоль
	"math/rand" // случайные числа
	"os"        // доступ к stdin
	"strings"   // обработка строк (TrimSpace, ToLower)
	"time"      // время

	"golang.org/x/term" // чтение клавиш без Enter (raw mode)
)

func main() {
	// ✅ Инициализация генератора случайных чисел (иначе всегда будет одно и то же)
	rand.Seed(time.Now().UnixNano())

	// ✅ Создаём reader для чтения строк (Y/N)
	reader := bufio.NewReader(os.Stdin)

	for { // внешний цикл: играть снова / выйти
		playOneGame() // запускаем одну игру

		// ✅ После игры спрашиваем: играть ещё раз?
		fmt.Print("\nСыграть ещё раз? (Y/N): ")
		answer, _ := reader.ReadString('\n') // читаем строку до Enter
		answer = strings.TrimSpace(answer)   // убираем пробелы и перенос строки
		answer = strings.ToLower(answer)     // делаем буквы маленькими (Y и y станут одинаковыми)

		if answer == "y" || answer == "yes" || answer == "д" || answer == "да" {
			continue // начинаем новую игру
		}

		// ✅ Если не Y — выходим
		fmt.Println("Пока! 👋")
		break
	}
}

func playOneGame() {
	secret := rand.Intn(100) + 1 // загадываем число от 1 до 100
	tries := 0                   // счётчик попыток

	fmt.Println("\n🎯 Я загадал число от 1 до 100. Попробуй угадать!")
	fmt.Println("💡 В любой момент нажми ESC, чтобы выйти из игры.")

	for { // внутренний цикл: угадывание
		guess, ok := readNumberOrEsc()

		if !ok {
			// ok == false означает, что пользователь нажал ESC
			fmt.Println("\n⛔ Выход по ESC.")
			return // выходим из текущей игры
		}

		// ✅ Проверка диапазона
		if guess < 1 || guess > 100 {
			fmt.Println("⚠️ Введи число от 1 до 100!")
			continue // не считаем попытку
		}

		tries++ // увеличиваем попытку только при корректном вводе

		// ✅ Подсказки
		if guess < secret {
			fmt.Println("Больше 🙂")
		} else if guess > secret {
			fmt.Println("Меньше 🙂")
		} else {
			fmt.Println("✅ Угадал! Попыток:", tries)
			return // победа — выходим из игры
		}
	}
}

// readNumberOrEsc читает ввод так:
// - если пользователь вводит число + Enter -> возвращаем число и ok=true
// - если пользователь нажал ESC -> ok=false (выход)
func readNumberOrEsc() (int, bool) {
	fmt.Print("Твой вариант: ")

	// ✅ Переводим терминал в “сырой режим”, чтобы читать клавиши без Enter
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		// если не смогли включить raw mode, сообщаем и выходим
		fmt.Println("\nОшибка: не удалось включить raw режим терминала:", err)
		return 0, false
	}

	// ✅ Когда функция закончится — обязательно вернём обычный режим терминала
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	var input []byte // здесь будем собирать введённые символы (цифры)

	for {
		// читаем 1 байт (1 нажатую клавишу)
		buf := make([]byte, 1)
		_, err := os.Stdin.Read(buf)
		if err != nil {
			return 0, false
		}

		key := buf[0]

		// ✅ ESC — выйти
		if key == 27 {
			return 0, false
		}

		// ✅ Enter — заканчиваем ввод числа
		if key == '\r' || key == '\n' {
			fmt.Println() // перенос строки после ввода
			break
		}

		// ✅ Backspace — удалить последний символ
		if key == 127 || key == 8 {
			if len(input) > 0 {
				input = input[:len(input)-1] // убрали последний символ из массива
				fmt.Print("\b \b")           // визуально удаляем символ в консоли
			}
			continue
		}

		// ✅ Разрешаем вводить только цифры 0..9
		if key >= '0' && key <= '9' {
			input = append(input, key) // сохраняем цифру
			fmt.Printf("%c", key)      // показываем её в консоли
		}
	}

	// ✅ Если ничего не ввели — считаем это 0 (и дальше проверка диапазона отловит)
	if len(input) == 0 {
		return 0, true
	}

	// ✅ Преобразуем введённые цифры в число
	var number int
	for _, ch := range input {
		number = number*10 + int(ch-'0') // например "123" -> 123
	}

	return number, true
}
