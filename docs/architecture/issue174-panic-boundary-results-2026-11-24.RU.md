# #174: реализация и квалификация границы panic

Статус: контрольная точка реализации, 2026-11-24, Asia/Bangkok. Утверждённый
[план BP01–BP20](issue174-sqlite-driver-panic-tests-2026-11-20.RU.md) реализован;
платформенные проверки совпадающего снимка завершены. Это не приёмка #174.
Минимум полного обязательного набора остаётся 95%.

## Реализованный контракт

В `internal/sqliteconn` находятся connector adapter, запись fault физического
соединения, эксклюзивный fault lease и защищённые connection/transaction/statement/
rows/result. Общая фабрика, standalone store и private expected-schema factory
используют эту границу. Переданный готовый незащищённый пул остаётся caller-owned.

Finalization очереди получает независимый lease до configuration/work, сохраняет
его при редактировании ошибок, запрещает settlement на interrupted owner,
завершает cleanup и retirement до отложенного rethrow. Здоровый release отсоединяет
lease после завершения callbacks до публикации соединения в пул. Успешный Commit
и неизвестный ответ Commit сохраняют разные результаты.

Native metadata читается внутри границ с возвратом ошибки; metadata строки
обновляется после Next. Panic values не разрешают retry ErrBadConn или fallback
ErrSkip. Обычные возвращённые retry signals сохраняют контракт SQL. Generic legacy
fallback Prepare/Begin выполняет cleanup при cancellation после acquisition,
затем возвращает context error.

## Соответствие требований тестам

Пути относительно `backend/local-engine-go/internal`.

| Семейства | Файлы тестов |
| --- | --- |
| BP01–BP03, BP09, BP16 | `sqliteconn/issue174_panic_ownership_test.go`, `issue174_optional_compatibility_test.go`, `issue174_panic_metadata_test.go` |
| BP02–BP06, BP08, BP18 | `sqliteconn/issue174_panic_requirements_test.go`, `issue174_boundary_completeness_test.go`, `issue174_reached_cancellation_test.go` |
| BP07–BP09 | `sqliteconn/issue174_panic_metadata_test.go` |
| BP10–BP11, BP17–BP18 | `sqliteconn/issue174_boundary_completeness_test.go`, `issue174_panic_ownership_test.go`, `issue174_secondary_retry_test.go` |
| BP12–BP15, BP17 | `prepare/queue/issue174_panic_boundary_internal_test.go` |
| BP19 | `store/sqlite/issue174_protected_factories_test.go`, `sqliteconn/issue174_optional_compatibility_test.go` |
| BP20 | Прежний `prepare/queue/issue174_finalization_panic_test.go`; изменены только import и подключение connector |

Общая фикстура делегирует настоящему закреплённому SQLite. Синтетические дочерние
объекты ограничены optional interfaces и partial-handle contracts, которых нет
у этого драйвера. Если намеренно прерванный Close не подтверждает native cleanup,
проверяются карантин и одна попытка, а не отсутствие native resources. Cleanup
самой фикстуры выполняется после продуктовых проверок.

## Сохранённые доказательства и завершённые замеры

Все пути ниже относительно репозитория; это локальные доказательства. Прежние
профили и архивы сохранены. Проценты взяты из отдельных завершённых команд;
профили разных ОС, native, неуспешных и focused runs для приёмки не объединяются.

- Итоговый снимок: `coverage/bp-2026-11-24-ctx-complete-build-sources.json` и
  каталог `-build-inputs/`: 726 файлов Go/modules и 45 supporting files.
  `coverage/bp-ctx-complete-workspace-graph/manifest.json` дополняет снимок точными
  bytes workspace/CLI dependencies, отдельно проверенными на неизменность
  относительно базового коммита. Дополнение доказательств не меняло build inputs.
- Доказательство сохранности T04: `coverage/bp20-fixture-preservation.json`.
  Точное сравнение с прежней замороженной фикстурой допускает только утверждённые
  import и connector wiring. Все исходные scenarios/assertions сохранены.
- Наблюдаемые digests toolchain binaries/archive, JDBC jar и Docker images:
  `coverage/bp-ctx-complete-prerequisites.json`. Native-логи остаются отдельным
  доказательством выполнения; наличие image не означает успешного workflow.
- Полный focused Windows sqliteconn: 205 прошедших cases, ноль failures/skips;
  505/519 statements, **97,3025%**. Префикс:
  `backend/local-engine-go/coverage/issue174-bp-ctx-complete-windows`.
- Прежний полный Windows engine checkpoint: 6675 pass, ноль failures, 57 skips;
  15982/17557 statements, **91,0292%**. Прежний полный Linux engine checkpoint:
  6707 pass, ноль failures, 53 skips; 16137/17708 statements, **91,1283%**.
  Оба используют `-coverpkg ./...`, снимок `boundary-complete` и префиксы логов
  `issue174-bp-2026-11-24-{windows,linux}-engine-boundary-complete` в `coverage/`
  движка. Они предшествуют последнему исправлению legacy cancellation и не
  квалифицируют новый снимок исходников.
- Сохранены содержательные red/green для утечки secondary retry, передачи lease,
  nil child results и reached legacy cancellation с префиксами
  `issue174-bp-{secondary-retry,lease-handover,boundary-completeness,reached-cancellation}-*`.
  При создании API также сохранён compile-red; он не выдаётся за runtime failure.
  Исходные доказательства зависания незащищённого T04 сохранены.

Текущая квалификация `ctx-complete`:

| Команда | Статус | Cases / покрытие |
| --- | --- | --- |
| Windows полный engine | Пройдена | 6679 pass, ноль failures, 57 skips; 15993/17567 statements, 91,0400% |
| Linux полный engine | Пройдена | 6711 pass, ноль failures, 53 skips; 16147/17718 statements, 91,1333% |
| Linux race | Пройдена | 118 pass, ноль failures/skips |
| Linux native Liquibase | Пройдена | Пять обязательных workflows, ноль failures/skips |
| Windows managed-native PostgreSQL | Пройдена | Один обязательный workflow, ноль failures/skips |

Последовательный план — `coverage/bp-ctx-complete-serial-plan.json`: полный Windows
engine, полный Linux engine, Linux race, пять Linux native Liquibase workflows и
Windows managed-native PostgreSQL. Hashes исходников проверяются до и после
каждой команды. Прогоны последовательны: прежний параллельный запуск исчерпал
память хоста. Неуспешные и прерванные по тайм-ауту попытки сохранены как failures,
а не успешные skips или доказательства cleanup.

Завершённая контрольная точка заморожена в
`coverage/issue174-bp-evidence-2026-11-24-ctx-complete.zip`; рядом находится
`.sha256`, внутри — manifest с hash каждого файла. Архив сохраняет этот точный
состав исходников и команд; дальнейшие изменения программы требуют своей проверки.

## Незавершённые условия приёмки

Полные engine checkpoints ниже 95%; focused 97,3% этой границы не закрывают
прежнюю программу покрытия. При текущем Windows denominator для минимума нужны
ещё 696 покрытых statements; изменение исходников требует нового замера.
Наибольший остаток Linux checkpoint —
`completion_session_disposal_journal.go`: 293 непокрытые строки / 143 statements.
Отдельное [предложение consumer fixtures](issue174-consumer-fixture-proposal-2026-11-24.RU.md)
требует явного решения до создания RF01–RF03.

Противоречие search path остаётся зависимым от #173; положительные и отрицательные
тесты сохранены. Native observations NW05/NW06 открыты до явного доказательства;
один успешный прежний native workflow их не закрывает. Fatal runtime errors,
Goexit и не возвращающиеся native calls остаются вне гарантии recover.
На этой контрольной точке нет заявления о завершении roadmap или готовности PR.

Для удобства ревью предлагается выделить границу panic, интеграцию фабрик/
finalization, BP-тесты и соответствующие design/evidence в отдельный PR в рамках
прежней программы. Остальные worker/FileOps/coverage-CI изменения остаются
в уже предложенных частях. Выделение потребует проверки собственного совпадающего
снимка: эти прогоны всей ветки не квалифицируют ещё не собранное выделение.
Коммитов, push и создания PR не выполнялось.
