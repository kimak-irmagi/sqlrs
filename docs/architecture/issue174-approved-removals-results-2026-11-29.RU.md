# #174: утверждённые удаления, 2026-11-29

Статус: оба точных кандидата утверждены и применены. Полный Windows v13 прошёл;
утверждённые продолжения T/J/P и SB интегрированы как combined v15.
Полная engine-квалификация выполняется. Первая combined Windows-попытка не
квалифицирована после timeout во время сна системы; повтор на тех же исходниках
и сохранённая диагностика описаны в [результатах 30 ноября](issue174-combined-qualification-2026-11-30.RU.md).
Общая приёмка #174 остаётся открытой.

## Завершённый Windows module checkpoint и сохранённая остановка Linux

Полная Windows-команда v13 прошла: 11425 успешных тестовых событий, 57 skips,
ошибок нет, 16733/17552 statements (95,3339%). Prepare — 5533/5823 (95,0197%),
queue — 3912/4167 (93,8805%; дефицит 47 statements), command package — 375/394
(95,1777%). Queue — единственный Windows-пакет ниже 95%.
`coverage/issue174-approved-removals-controls-20261129-windows.json` содержит
точные package totals. Одного checkpoint недостаточно для всех package gates.

Промежуточную Linux-команду v13 сознательно остановили перед повторением большой
queue-матрицы на расширяемом наборе тестов. Проверенное собственное дерево Go
processes записано в `coverage/issue174-v13-linux-interruption-20261129.json`.
Сырой результат: 2550 pass, 4 skips, Go exit -15. Команда незавершена и не
квалифицирована; частичный profile не является Linux module percentage или
доказательством приёмки. Проверка исходников выполнена и после остановки.
Финальные исходники требуют полных Windows/Linux команд.

Пользователь совместно утвердил ограниченные кандидаты
[reconciler](issue174-capture-reconciler-audit-2026-11-25.RU.md) и
[closed DTO/parser](issue174-closed-dto-audit-2026-11-26.RU.md).
[ADR](../adr/2026-11-29-issue174-bounded-dead-code-removals.md) отдельно фиксирует
два решения. От предыдущего снимка v12 отличаются только четыре продуктовых
Go-файла; все существующие тесты и остальные Go/module inputs сохранены.
Используемые объявления и импорты файла reconciler оставлены. CLI/API/schema,
native capabilities, recovery producers и disposal authority не менялись.

`coverage/issue174-approved-removals-20261129.json` содержит точные исходные и
новые хеши. Историческая overlay-копия reconciler использует CRLF; её
канонический LF-хеш совпадает с проверенной заменой. Первая предварительная
проверка остановилась на этом различии формата байтов до любой продуктовой
записи. Квитанция применения явно фиксирует оба хеша; исторические кандидаты и
доказательства сохранены.

Новый снимок —
`coverage/programme-2026-11-29-approved-removals-v13-build-sources.json`, 789
Go/module inputs и 45 supporting inputs, SHA-256
`2c8d2fa2f79dfcdd8713e5dd6f13c7292c0a1831ed4120aaf3a540bab73c8bb9`.
Зафиксированные байты исходников сохранены рядом с manifest. Новые команды
используют Go 1.25.5, стандартные кеши, последовательные пакеты,
`-count=1 -timeout=30m`, `-coverpkg=./...` и независимые Windows/Linux profiles.
Точные команды, environment, JSONL, stderr, exit, coverage и проверка исходников
до/после сохраняются под
`backend/local-engine-go/coverage/issue174-approved-removals-2026-11-29-*`.

Этот Windows default checkpoint не является новым native/race доказательством. Предыдущая
native/race-квалификация v9 относится к своим исходникам. Сохранена зависимость
CN05.1/#173; при проверке GitHub 2026-11-29 issue #173 оставалась открытой.
Корректные RF transferred/released/legitimately closed positive histories
остаются открытыми. Завершение roadmap и готовый PR требуют всех критериев
приёмки; одного удаления или сложения прежних coverage profiles недостаточно.

## Интегрированное продолжение T/J/P

Все 94 тестовых события общей новой overlay-выборки прошли на каждой ОС без
skips/failures. Интегрирован файл
`backend/local-engine-go/internal/prepare/queue/issue174_metadata_continuation_test.go`,
SHA-256 `d2ab72140eefc777138f694df5648a2139aaf55cf42432028930a2ba26d5b675`.
Квитанция — `coverage/issue174-queue-metadata-integration-20261129.json`.
Предыдущие 789 Go/module inputs и все существующие тесты побайтно сохранены.
Новый product seam, producer, schema или поведение не добавлялись.

Утверждённые семейства T01/T02/J02/P02 дополнены relational owner observations
до очистки, проверкой полных execution/state bindings, отказом закрытого пула,
event profiles для zero-work и recorded-work, согласованностью неизменяемых
planning decision/suffix, настоящей потерей rollback reply с сохранением обеих
ошибок и противоречивым полным readback после настоящего COMMIT. Проверяются
published access, исходная disposal authority, instance metadata/use counts,
точные events и независимые полные SQLite inventories. Повтор на том же пуле
сохраняет исходный результат. Native absence и recovery producer не выдумываются.

В незавершённом v1-тесте zero-work ошибочно использован завершённый plan-only job.
Это recorded work, поэтому error-only profile правильно отклонён. В v2
использован нормальный admission до любой задачи/allocation; сценарий error-only
сохранён. Неудачный черновик и сырые квитанции оставлены. Готовые проверки и
старые тесты не ослаблялись; дальнейшие дополнения сохранили прошедшие cases.

Предшествующий queue-only снимок —
`coverage/programme-2026-11-29-queue-metadata-v14-build-sources.json`, 790 inputs,
SHA-256 `1336623bdf0d762ccb2311c7850d00ed2674dc8c4fcb1e8c615b230ee0547662`.
Промежуточная Windows queue-команда имеет префикс
`backend/local-engine-go/coverage/issue174-queue-metadata-2026-11-29-{windows|linux}-full-package-v14`.
В них все queue-тесты, нет run selector, используется cross-package
instrumentation. Область уже полной engine-команды: schema-требования, которые
достигаются только через другие пакеты движка, здесь отсутствуют. Эти команды не
создают новый module rate и не объединяются с v13. Default engine/module,
native/race, RF и CLI gates сохраняют отдельную квалификацию.
[Дополнение snapshot command](issue174-snapshot-command-test-amendment-2026-11-29.RU.md)
утверждено; результаты SB01/SB02 и переход к combined v15 приведены ниже.

## SB01–SB02 и полная проверка combined v15

Оба утверждённых случая прошли в полном Linux snapshot overlay: 88 pass,
один существующий skip (`TestNewManagerPrefersCopyWhenOverlayUnavailable`),
ошибок нет, 270/285 statements (94,7368%). Отдельная команда не выполняет все
вызовы из других пакетов движка; это не новый результат полного engine-прогона.
Native Btrfs success не заявляется, продуктовые изменения не потребовались.

Тест интегрирован без изменения байтов:
`internal/snapshot/issue174_btrfs_command_linux_test.go` в движке, SHA-256
`530a77edad07708232776a45a1d20d89e16fb9d06d14683224fb14b0769af9dd`.
Квитанция: `coverage/issue174-snapshot-command-integration-20261129.json`.
Прежние 790 source inputs и существующие тесты не изменены.

Промежуточная Windows queue-команда v14 остановлена после успешной проверки
SB01/SB02, чтобы не дублировать матрицу перед полным combined engine-прогоном:
1070 pass events, exit 4294967295. Сырые данные и проверка исходников сохранены;
это неполный неквалифицированный прогон. Linux queue v14 не запускался.

Combined manifest: `coverage/programme-2026-11-29-combined-v15-build-sources.json`,
791 Go/module inputs и 45 supporting inputs, SHA-256
`6f79900c20e42226b3475dd1974d11788ebb0469f7da3fbc7af9efce104c420b`.
Полные engine-команды имеют префикс
`issue174-combined-2026-11-29-{windows|linux}-engine-v15` в engine coverage.
Каждая независимо проверяет исходники до и после запуска; старые профили не
суммируются. Полная квалификация выполняется; завершение #174 не заявляется.
