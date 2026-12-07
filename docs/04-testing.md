# Тестирование

Версия: 1.0. Дата: 07.12.2026.

Документ фиксирует, чем проверено каждое обязательное требование и что показал
последний прогон. Тесты запускаются в контейнере, поэтому результат не зависит
от установленных на машине цепочек сборки.

## 1. Команды

| Что проверить | Команда |
| --- | --- |
| Все тесты, как в CI | `docker compose run --build --rm -T tests` |
| Все тесты без Docker | `cd src && go test ./...` |
| Тесты с обновлением покрытия | `cd src && make test` |
| Статический анализ | `cd src && go vet ./...` |

`scripts/test` внутри образа печатает итоговые строки `PASSED: N` и возвращает
код возврата `go test`, поэтому провал теста валит и CI.

## 2. Результат последнего прогона

Прогон 07.12.2026, Docker 29.3.0, Compose v5.6.1, Linux amd64:

```text
$ docker compose run --build --rm -T tests
...
ok  	github.com/bloznelis/typioca/cmd	0.68s
ok  	github.com/bloznelis/typioca/cmd/words	0.06s
PASSED: 47
```

Все 47 тестов верхнего уровня прошли. `go vet ./...` завершился без замечаний.
Покрытие после `make test`: `cmd` — 73.3 %, `cmd/words` — 72.9 %, суммарно
74.9 %; отчёт лежит в `tests/`.

## 3. Покрытие требований

| Требование | Проверка | Что подтверждено | Результат |
| --- | --- | --- | --- |
| FR-1. Тест на время | `TestTimerBasedTestCompletes` | Тик таймера на последней секунде открывает экран результатов | PASS |
| FR-2. Тест по словам | `TestWordCountBasedTestCompletes` | Ввод последнего символа открывает экран результатов | PASS |
| FR-3. Тест по предложениям | `TestFR9ScenarioThroughTUI` | Выбор `Sentence count run` → `5` → `Go`, ввод фрагмента и открытие результатов | PASS |
| FR-4. Выбор набора и раскладки | `TestConfigSelectsLayout`, `TestToggleConfigDisablesWordList`, `TestToggleConfigHandlesTenConsecutiveChanges`, `TestLocalTOMLListAppearsInMenu` | Раскладка применяется и сохраняется; включение набора переживает запись конфигурации | PASS |
| FR-5. Ввод и исправление | `TestBackspaceRemovesRuneAndMistake`, `TestCtrlWRemovesLastWord`, `TestMistakeKeepsMistakeStyle` | Backspace удаляет символ и ошибку, `Ctrl+W` — слово, ошибка подсвечивается | PASS |
| FR-6. Просмотр результатов | `TestResultsScreenShowsAllMetrics`, `TestPersistResultsAddsResultToExistingFile`, `TestPersistResultsCreatesFileForFirstResult` | На экране есть WPM, CPM, точность, raw WPM, прирост, время и график; результат пишется в `results.json` | PASS |
| FR-7. Управление наборами | `TestWordListDownloadAndDelete`, `TestWordListDownloadErrorKeepsExistingFile` | Загрузка создаёт файл, повторное `s` удаляет его; ошибка 404 не трогает существующий файл | PASS |
| FR-8. Тест через SSH | Ручная проверка в контейнере (раздел 4) | Сервер отвечает по SSH, клиент видит меню typioca | PASS (вручную) |
| FR-9. Практика на коде | `TestFR9ScenarioThroughTUI`, `TestEmbeddedSetsValid`, `TestColorsDoNotAffectResults`, `TestErrorDataset` | Пять наборов с подсветкой: до ввода цвета приглушены, после ввода — полные; ввод без ошибок, битый цвет не ломает текст, WPM и точность не зависят от цвета | PASS |
| FR-10. Свой набор через TOML | `TestLocalTOMLListAppearsInMenu` | Блок `[[words]]` подхватывается, набор синхронизирован и доступен в меню | PASS |

Дополнительно формат данных и перенос строк проверяют
`src/cmd/words/colors_test.go`, `src/cmd/words/embedded_test.go` и
`src/cmd/colors_view_test.go`: разбор строки и объекта, порядок частей,
пропуск ненайденной части, битый hex, `shuffle:false`, ширина строки, позиция
курсора и закрытие цвета до переноса, чтобы подсветка курсора и ошибки не
переходила на следующую строку.

## 4. SSH-проверка

Контейнер `app` поднят командой `docker compose up -d app`. В этой песочнице
публикация порта на хост недоступна, поэтому клиент запускался в сетевом
пространстве имён контейнера:

```bash
docker run --rm -i --network container:typioca-code-app-1 alpine:3.20 \
  sh -c 'apk add --no-cache openssh-client >/dev/null; \
         ssh -tt -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null \
             -p 2229 root@127.0.0.1'
```

Наблюдаемый результат: сервер отвечает баннером `SSH-2.0-Go`, после подключения
открывается меню:

```text
  typioca

> Timer run [30s] [Common words] <
  Word count run [25] [Common words]
  Sentence count run [5] [Frankenstein sentences]
  Config
```

Это подтверждает FR-8: сервер принимает SSH-соединение с PTY, TUI рисуется,
навигация работает. Ключ хоста создаётся в томе `/data` при первом запуске.

## 5. Что не покрыто автоматически

- FR-8: тест поднимал бы SSH-сервер и PTY внутри `go test`; это интеграционная
  проверка, она выполнялась вручную по шагам выше.
- Синхронизация с GitHub Raw: в тестах FR-7 используется локальный HTTP-сервер,
  чтобы прогон не зависел от сети.
- NFR-2: кросс-сборка проверяется отдельным workflow `build.yml`
  (`make build-all`), а не тестами.
