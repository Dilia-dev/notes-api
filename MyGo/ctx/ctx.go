/*Небольшая практическая задачка на разогрев, прежде чем пойдём глубже в отмену цепочек:
Напиши маленькую функцию (не в рамках TCP-сервера, отдельно, для тренировки), которая:

Создаёт ctx через context.WithTimeout на 3 секунды.
Запускает горутину, которая в цикле select слушает ctx.Done() и, если контекст отменился,
печатает ctx.Err() и выходит.
Основная функция просто ждёт 5 секунд (через time.Sleep) и завершается.*/

package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	go func() {
		select {
		case <-ctx.Done():
			fmt.Println(ctx.Err())
			return
		}
	}()

	time.Sleep(5 * time.Second)
}
