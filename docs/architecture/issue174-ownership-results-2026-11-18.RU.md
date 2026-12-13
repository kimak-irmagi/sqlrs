# #174: контрольный замер ownership и публичного lifecycle

Утверждённая [программа](issue174-coverage-program-2026-11-18.RU.md) продолжается.
[Отчёт](issue174-ownership-evidence-2026-11-18.json) и
[архив](issue174-ownership-evidence-2026-11-18.zip) сохраняют точные 1139
Go/module inputs, 42 неизменённых вспомогательных файла модулей/workspace, исходные профили
и события, попытки разработки, команды и поблочный остаток. SHA-256 архива:
`6FCBB749FC93FB595E0FD64C8FBA918FA2D6E2CBBA3C5F6BD97F3D54359B41C4`.

| Полная команда prepare/queue | События pass / fail / skip | prepare | queue |
| --- | ---: | ---: | ---: |
| Windows | 3478 / 0 / 24 | 5265/5847 = 90.0462% | 3070/4136 = 74.2263% |
| Linux | 3483 / 0 / 22 | 5256/5833 = 90.1080% | 3070/4136 = 74.2263% |

На каждой ОС прошли 241 дополнительное тестовое событие после transaction-замера.
Повторяющиеся блоки нормализованы только внутри одной полной команды. Профили
разных команд/платформ/native/default/исходников не объединяются. Все замороженные
Go/module hashes проверены после начала выполнения обоих пакетов на обеих ОС.
Вспомогательные SQL/catalog/test fixtures не менялись относительно записанного
base; точные использованные байты сохранены отдельно.

Новые проверки подтверждают публичные Submit/Get/events/wait/dry-run/delete,
реальную асинхронную отмену, публичные plan/explanation views и managed psql
publication/cache reuse. Observers SQL/access подтверждают consumers; native
свидетельства отдельные. Отмена синхронизируется на настоящей границе child,
принимает два запроса с одной сохранённой записью и ждёт очистки worker без sleep.
Публичные events и status выдают одинаковый доступ; durable DSN в managed result
и events пуст, удаление job сохраняет его опубликованный instance.

Planning-матрица проверяет точные capture/quiescence, canonical plan save,
обычное completion и evidence lookup. Настоящий statement ABORT и недоступные
query/stream observations сохраняют полный инвентарь. Published и cancelled
истории дополнительно проверяют projection confirmation и terminal commit.
Publication pin/access остаются до нужного commit. Повреждённые/чужие owner
observations и scan errors не выдают полномочий failure cleanup; реальная история
SQLite под ними остаётся неизменной.

Первые остатки Windows: disposal journal 293 строки/143 statements, projection
owner 219/86, finalization 189/72, manager 184/71, planning read 184/56,
execution 164/72, common attempt 163/68, installer 147/49. До 95% prepare нужны
ещё 290 statements Windows / 286 Linux, queue — 860 на каждой ОС. Существующие
контроли `internal/managedstore/main_path_installation_test.go` уже проверяют
настоящую released history и два reopen по J03. Они повторно используются в
следующем whole-engine замере, без дублирования и генерации из текущей схемы;
покрытие их вызовов отсутствует в этой более узкой команде.

Более поздние T03 filesystem-owner tests и R01 CI tooling сохранены отдельными
development sources/logs и не получают здесь Go-покрытия. T03 прошёл 46 общих
и семь native Windows sharing-denial случаев. Reporter tests имеют 100% строк/
функций и 97,33% ветвей; YAML workflow и встроенные shell/Node syntax прошли
проверки. Изменённый remote CI не запускался. Эти проверки и замер ниже 95%
не квалифицируют #174 и не отмечают roadmap завершённым.
