# #174: утверждённые границы обычного startup/step

Текущая квалификация (2026-11-18): отдельно прошедшие native PostgreSQL и пять
настоящих Liquibase-контролей записаны в
[замере connected](issue174-connected-results-2026-11-18.RU.md). Упоминание
ожидающих native-success ниже относится к этой прежней ограниченной итерации;
её исторические свидетельства не меняются. Native профили не являются обычным
покрытием.

Статус: утверждены 2026-11-17 (ответ: «да»). NW04 реализован; доступные границы
NW05/NW06 реализованы, native-success случаи ждут отдельного проекта фикстуры.
Существующие тесты, API и схема не менялись. Регрессия потери session locator
исправлена в рамках NW06 с сохранением контракта CT08.

## Проверка требований и границы

В свежих [QF-профилях](issue174-failure-evidence-2026-11-15.json) на обеих ОС
первым стал normal worker: 591 zero-hit block-intersected строк / 439 непокрытых
statements. Disposal journal второй: 509 / 231. Пересечения строк с блоками —
не процент исполняемых строк. Эта группа проверяет
обычные startup, readiness adapter и pre-publication execution boundaries
`liquibase_normal_worker.go`. Их вызывает нормальный container coordinator;
они реализуют [границы хранения](issue89-normal-path-storage-extraction.RU.md)
и [проект working session](issue89-working-instance-handoff-design.RU.md).
Это не мёртвый код и не основание переносить recovery #170 / dispatch #171.

## Итоговый предлагаемый список тестов

| ID / тест | Сценарии и обязательные наблюдения |
| --- | --- |
| NW04 — `TestIssue174NormalReadinessBoundary` | Передать readiness capability точные planned runner name, session/runner/config/helper/generation и ограниченный child context. Немедленная готовность; временный отказ, затем готовность; отмена при отказе. Возвращать digest/size capability только после успеха, передавать отмену без частичного proof. Проверяется действующий adapter; аутентификация payload остаётся ответственностью существующего runtime reader. Наблюдения вызовов/отмена context вместо произвольных sleeps и продуктовых timer hooks. |
| NW05 — `TestIssue174NormalSessionStartup` | Controls свежей DB и retained planning DB до normal session admission/readiness. Публикация helper и точный journal intent предшествуют allocation/start; retained transfer сохраняет полный clone/DB tuple без замены. Отдельные отказы generation/plan/transfer, реальных собственных helper publication/materialization, connection/configuration, runner launch и readiness. После отказа durable locators и собственные файлы доступны для cleanup; нет запасной DB/session и SQL invocation. Сохранить refused/indeterminate transfer controls. Создавать собственные projection/settings действующими API, не подделывать trusted root markers. |
| NW06 — `TestIssue174NormalStepOutcomeBoundary` | Отсутствующая/нечитаемая exact session; stopped DB resume request, adapter resume, managed verification и DB-ready acknowledgement до child invocation; отказ каждой границы. Ошибка invocation/capture сохраняет одну точную reservation, не даёт replay, terminal handoff и выдуманного child result. Полный nonzero capture даёт категорию known-child failure. Успешный child достигает managed verification, snapshot preparation и точного DB-quiescence journaling до seal/publication; отказы прекращают последующие действия. Invocation locator сохраняется для обычного failure/cancellation cleanup. Полные seal/state publication/live handoff остаются отдельными controls. |

Каждый вариант имеет явное наблюдение и положительный control, достигающий
границы. Использовать текущие interfaces, обычные queue/access/projection/file
API и существующие boundary doubles. Настоящие собственные file/access effects
и наблюдающие runtime/journal doubles подтверждают порядок startup/step, не SQL
durability и не native readiness/absence. Реальные QD/QF SQLite и native opt-in
наборы остаются отдельными controls; синтетический happy path их не заменяет.
Не внедрять entropy failure, не менять globals и root markers ради покрытия
guards. Новый seam/protocol требует отдельного проекта и согласования.

Ревью проекта не выявило P0–P2: явные границы наблюдений, достижимые обычные
потребители, отсутствие recovery activation и ограниченный scope. После
утверждения сравнить текущие coordinator, planning-transfer, readiness и worker
тесты на противоречия до написания новых. Запустить полные prepare/queue на обеих
ОС с хешами, всеми events и построчными profiles. Не объединять profiles/OS;
повторно ранжировать и согласовать следующую итерацию, если цель не достигнута.
CLI CN05.1/#173, пробел Linux app и прежние native-ошибки остаются открытыми.

## Граница реализации, 2026-11-17

Существующие тесты проверены: менять их из-за противоречий не требуется. NW04
проверяет все три исхода адаптера. NW05 проверяет startup с retained clone до
readiness с настоящими owned helper/config файлами и наблюдаемым runner, а также
отказы generation/plan/transfer, publication/materialization,
connection/configuration, runner и readiness. Fresh DB доходит до настоящего
отказа native verification после выделения с точным сохранённым именем. NW06
проверяет отсутствующую/нечитаемую точную session, отказы restart/resume/managed
verification, неопределённый invocation и известный ненулевой capture. Locators
сохраняются для очистки.

Native verification напрямую вызывает `dbms.VerifyManagedAccess`. Наблюдающие
doubles из плана не могут передать успешное native proof через существующий
интерфейс потребителя. По явному stop-условию выше fresh startup до
activation/readiness, DB-ready refusal/positive resume после проверки и успешный
child до snapshot preparation/quiescence остаются **не подтверждены**. Нужен
отдельно рассмотренный проект native-фикстуры; новый seam и поддельное proof
не добавлены. Это незавершённые случаи, а не skipped tests или выполненные требования.

Новый missing-session тест выявил замену cleanup locator пустой записью. Чтение
ordinary step теперь проверяет found/retired/immutable identity до присваивания.
Первый полный прогон выявил контракт сохранения ошибки CT08; итоговая реализация
возвращает исходную journal error и сохраняет один вызов границы. Существующие
тесты неизменны. См. [решение](../adr/2026-11-17-issue174-session-locator-preservation.md).

## Результаты измерения

| Полный прогон prepare/queue | Windows | Linux |
| --- | ---: | ---: |
| Все parent/subtest events | 1556 pass / 0 fail / 24 skip | 1561 / 0 / 22 |
| Новые NW04–NW06 events | 25 / 0 / 0 | 25 / 0 / 0 |
| prepare statements | 4787 / 5842 = 81,9411% | 4779 / 5828 = 82,0007% |
| queue statements | 2608 / 4136 = 63,0561% | 2608 / 4136 = 63,0561% |

[JSON-отчёт](issue174-startup-evidence-2026-11-17.json) и
[архив](issue174-startup-evidence-2026-11-17.zip) фиксируют 1118 хешей Go/build
inputs, все events, неуспешные/прерванные development-логи, toolchains, profiles
и построчные координаты blocks. Все предыдущие тесты неизменны; относительно QF
изменён только продуктовый worker и добавлен один тестовый файл. SHA-256 архива:
`4D7CF05D11975A8D3878D69B1A75AA54A770169F20CB5DB4645E6CFBD9F3CE31`.

Пробел worker уменьшился с 591 block-intersected zero-hit строки / 439 statements
до 495 / 367 на обеих ОС. Теперь первым остаётся disposal journal: 509 / 231.
Пересечения строк с blocks не являются процентом executable lines. Не выводится
покрытие всего движка и не объединяются profiles/OS. До 95% ещё далеко;
[проект QP01–QP03](issue174-published-disposal-iteration-2026-11-17.RU.md) требует
нового согласования. Описанные выше native-случаи остаются незавершёнными.
