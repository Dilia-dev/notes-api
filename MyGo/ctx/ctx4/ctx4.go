/*
Задание: симуляция обработки запроса с ручной отменой и ID

Напиши программу, которая имитирует обработку запроса на сервере:

В main():
Создай контекст с таймаутом 3 секунды от context.Background().
Добавь в этот контекст значение — requestID (строку вида "req-001") через context.WithValue,
используя собственный тип ключа (не просто "requestID" строкой — как я показывал:
type ctxKey string, const requestIDKey ctxKey = "requestID").
Запусти функцию processRequest(ctx) в отдельной горутине.
В main() через time.Sleep подожди 5 секунд, чтобы дать горутине время отработать полностью
(включая отмену по таймауту).
Функция processRequest(ctx context.Context):
Достань requestID из ctx через ctx.Value(requestIDKey) и сразу залогируй что-то вроде "[req-001]
обработка запроса началась".
Запусти for { select { ... } }, который каждые 500мс печатает "[req-001] обработка идёт...",
а при срабатывании ctx.Done() — печатает "[req-001] остановлено: <причина>" и завершается.

Дополнительное усложнение, чтобы закрепить именно "ручную" отмену, а не только таймаут:
вместо того чтобы просто ждать 5 секунд в main, попробуй сделать так, чтобы контекст вручную
отменился раньше таймаута — через cancel(), вызванный, скажем, через time.Sleep(1 * time.Second)
в отдельном месте main, до истечения 3-секундного таймаута. Тогда в выводе ты должен увидеть
причину отмены context.Canceled, а не context.DeadlineExceeded — и это будет живое доказательство
разницы между этими двумя типами ошибок
*/
package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

type ctxKey string

const requestIDKey ctxKey = "requestID"

func processRequest(ctx context.Context) {
	requestID := ctx.Value(requestIDKey)
	log.Printf("[%v] обработка запроса началась...\n", requestID)
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("[%v] остановлено: <%v>\n", requestID, ctx.Err())
			return
		default:
			fmt.Printf("[%v] обработка идёт...\n", requestID)
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	ctx = context.WithValue(ctx, requestIDKey, "req-001")

	go processRequest(ctx)

	//time.Sleep(1 * time.Second)
	//cancel()
	time.Sleep(5 * time.Second)

}
