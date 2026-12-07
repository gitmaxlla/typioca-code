# Тесты

Модульные тесты лежат рядом с кодом в `src/cmd/...`: Go ищет `_test.go`
только в каталоге пакета, поэтому `go test ./...` запускается из `src/`.
В этом каталоге хранятся сводка и отчёт о покрытии.

| Файл | Проверки |
| --- | --- |
| `src/cmd/words/words_test.go` | `TestGeneratePicksRequestedAmountFromList` — 25 слов из списка на 100; `TestGenerateLimitsRequestToAvailableWords` — запрос больше доступного списка |
| `src/cmd/words/colors_test.go` | разбор строки и объекта в `words`, части строки по порядку, пропуск ненайденной части, битый hex, перемешивание без потери цветов, датасеты успеха и ошибки |
| `src/cmd/words/embedded_test.go` | размер и цвета встроенных наборов, `shuffle:false` у наборов кода, генерация текста для пяти языков |
| `src/cmd/results_io_test.go` | `TestPersistResultsAddsResultToExistingFile` — запись в существующий `results.json`; `TestPersistResultsCreatesFileForFirstResult` — создание файла для первого результата |
| `src/cmd/config_tui_test.go` | `TestToggleConfigDisablesWordList` — отключение набора в TUI сохраняется в конфигурации; `TestToggleConfigHandlesTenConsecutiveChanges` — десять переключений подряд |
| `src/cmd/colors_view_test.go` | приоритет ошибки, курсора и синтаксического цвета, перенос строк по ширине с закрытием цвета до перевода строки, позиция курсора, неизменность WPM и точности |
| `src/cmd/fr9_tui_test.go` | выбор `Go` в меню, подсветка, ввод фрагмента и экран результатов |
| `src/cmd/config_test.go` | регистрация пяти языковых наборов в конфигурации по умолчанию |
| `src/cmd/scenarios_test.go` | завершение теста на время и по словам, Backspace и `Ctrl+W`, свой TOML-набор, все метрики на экране результатов, загрузка и удаление набора, выбор раскладки |

## Покрытие

Обновляется командой `cd src && make test`.

<!-- coverage:start -->
Обновлено: 2026-12-07 23:51 MSK

Итоговое покрытие: **74.9%**.
Покрытие по функциям — в `coverage-func.txt`, сырой профиль — в
`coverage.out`.
<!-- coverage:end -->
