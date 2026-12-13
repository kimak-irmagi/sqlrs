# #174: контрольная точка потребителей сохранённого состояния

Статус: полный Windows default-engine и Linux queue checkpoints прошли.
Приёмка #174 и программа RF01–RF03 остаются открытыми.
Минимальное покрытие engine 95% ещё не достигнуто.

## Границы и согласование

Пользователь утвердил RF01–RF03 и исключение для явных SQL-фикстур с включёнными
guards 2026-11-25 (ответ: «да»). См. парный
[контракт фикстур](issue174-consumer-fixture-proposal-2026-11-24.RU.md) и
[ADR, запись 5](../adr/2026-11-19-issue174-driver-panic-boundary.md).
Ревью прежних тестов не обнаружило противоречий. В этом продолжении RF не
менялись существующие Go-файлы, проверки, module dependencies, продуктовые
интерфейсы и схема. Относительно снимка O01 добавлены два тестовых файла.

Каждая фикстура явно названа **constructed consumer state**. Для всей доступной
истории используются normal writers; недостающие переходы записаны как
упорядоченный SQL с digests схемы/входов. Проверяется, что foreign keys, CHECK
и triggers включены. Cache selection использует независимо опубликованный
настоящий metadata target. Работа отложенного producer, dispatcher, native
absence или разрешение replay не заявляются.

## Выполненные проверки

| Состав команды | Результат | Покрытие statements |
| --- | --- | --- |
| Полный Windows engine, default suite, cross-package `-coverpkg ./...` | 7231 pass, 0 fail, 57 skip | 16109/17567 = 91,7003% |
| Полный пакет Linux queue | 3024 pass, 0 fail, 0 skip | 3362/4167 = 80,6815% |

Windows-команда использовала Go 1.25.5 и `-p=1 -count=1 -timeout=30m`.
Префикс в `backend/local-engine-go/coverage/`:
`issue174-rf-2026-11-25-windows-engine-consumers-v1`.
Файлы `.command.json`, `.jsonl`, `.stderr`, `.exit`, `.out`, `.summary.json`
сохраняют фактическую команду, исходный результат и построчное покрытие.
Проверка хешей исходников до и после команды прошла.

Linux-команда также использовала Go 1.25.5 и тот же снимок исходников,
с `-p=1 -count=1 -timeout=15m`. Префикс:
`issue174-rf-2026-11-25-linux-queue-consumers-v1`; хеши до и после совпали.
Это standalone queue coverage, а не полный Linux engine campaign и не процент,
сопоставимый с Windows cross-package instrumentation.

Неизменяемый набор входов содержит 732 Go/module-файла и supporting sources,
включая схему, workspace graph и документы согласования:

- `coverage/rf-2026-11-25-consumers-v1-build-sources.json`
- `coverage/rf-2026-11-25-consumers-v1-build-inputs/`
- `coverage/issue174-rf-2026-11-25-provenance.json`

SHA-256 манифеста исходников:
`3622c2f91d8a93cffc133fa27a5ed57837f7b06dc69c55bc007e6e55fd7b89c4`.
Provenance доказывает добавление ровно двух тестов без изменения/удаления
Go/module-файлов относительно O01. Прежние архивы BP/O01 сохранены.

Архив RF qualification:
`coverage/issue174-rf-evidence-2026-11-25-consumers-v1.zip` и соседний `.sha256`.
Он содержит зафиксированные build inputs, обе записи qualified commands,
этот парный отчёт и построчный манифест SHA-256 файлов. Development overlays
сохранены отдельно и в заявленное архивом покрытие не входят.

## Проверенные требования consumer

- Корректные active cache selection, nonstart с planned child и unknown discard
  с исходным stop проходят через owning failure-disposal transaction.
- Полные независимые inventories включают все application tables и
  sqlite_sequence. Исходные authority, policy/evidence и чужие owners сохраняются;
  разрешено добавление только точных capture-retirement intents.
- Независимо отказывают каждый достигнутый authority query и stream.
  Каждый достигнутый effectful statement проверяется на атомарный отказ.
- Настоящий COMMIT BUSY подтверждает откат. Потерянный ответ следует за
  действительным успешным COMMIT; отказ каждого достигнутого readback query/stream
  сохраняет indeterminate, а независимый peer видит точный committed result.
- Nonstart отказывает started/completed child, неверным scope/checksum и
  повреждённым evidence envelopes. Unknown discard отказывает другой effect
  policy, enforcement digest и неоднозначной stop-цепочке.
- Настоящие immutable schema guards отвергают изменения authority, времени,
  runner, selection identity, successor и release fields. Эти проверки не
  означают, что повреждённые persisted tuples прошли admission или что
  недостижимые ветви чтения покрыты.

## Остаток и ограничения учёта

Прежний полный Windows BP checkpoint покрывал 15993/17567 statements.
Эта точка покрывает ещё 116 statements при прежнем знаменателе. Между ними
добавлены четыре теста O01 и два RF; полного engine campaign между O01 и RF
не было, поэтому общий прирост не приписывается только RF. В том же Windows
сравнении disposal journal вырос с 429/572 до 511/572 covered statements,
а непокрытые строки сократились с 293 до 149.

Для 95% этой Windows-команде нужно покрыть ещё как минимум 580 statements.
Текущий построчный приоритет: execution.go и completion_finalization_journal.go
(по 163 строки), затем disposal journal (149), planning_read_journal.go (148)
и invocation journal (146). Прежняя утверждённая программа продолжается
без согласования отдельных строк.

Истории RF01 transferred/released и законно closed nonstart child RF02 остаются
открытыми. Их не заменяют выдуманными physical-absence facts или будущим producer.
Native NW05/NW06 и CN05.1/#173 сохраняют отдельные незакрытые требования.
Объединения покрытия команд, ОС, native и development overlay нет.

Следующие черновики Psql publication/state-read и consumer cancellation прошли
25 cases в отдельном development overlay. Эта команда явно вне зафиксированного
RF-снимка; её покрытие в результат выше не засчитывается. Префикс:
`issue174-next-2026-11-25-windows-development-overlay-v1`.
Ранние отказы при построении фикстур сохранены как development logs;
они не объявлены product red/green regressions.
