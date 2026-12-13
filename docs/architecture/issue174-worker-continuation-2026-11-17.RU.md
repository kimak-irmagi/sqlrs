# #174: утверждённая проверка admission и explanation обычного worker

Статус: утверждён 2026-11-18 («Утверждаю NW07–NW09»); реализован. Прежние
исходники/тесты, продуктовые seams, схема и протокол не менялись. Полный замер
пакетов и его границы приведены ниже.

## Проверка требований

В окончательном [QP-отчёте](issue174-published-evidence-2026-11-17.json) worker
первый на обеих ОС: 495 zero-hit block-intersected строк / 367 непокрытых statements;
disposal journal второй: 457 / 200. Пересечения строк не являются executable-line rate.
Проект направлен на оставшихся обычных потребителей `liquibase_normal_worker.go`:
безопасный отказ admission, point-in-time cache explanation и точное отсутствие
переданного Liquibase parent. Это достижимые требования из
[normal storage boundary](issue89-normal-path-storage-extraction.md) и
[working-instance handoff](issue89-working-instance-handoff-design.md), а не
неиспользуемая recovery-заготовка. Replay #170 и lifecycle dispatcher #171 не добавляются.

## Итоговый утверждённый список тестов

| ID / тест | Случаи и обязательные наблюдения |
| --- | --- |
| NW07 — `TestIssue174NormalWorkerAdmissionRefusal` | Отсутствие normal capabilities или неверная managed identity, отказ первой записи running job и binding/read refusal на настоящих admitted owned inputs. Один вызов достигнутой границы, честные `recovery_required` status/error event без private cause, отсутствие success/result/terminal finalization, plan/SQL/native fallback и удаления durable locators. Положительный control достигает каждой отказной границы; failed cost outcome не меняет authority. Успешное native planning не выдумывается. |
| NW08 — `TestIssue174NormalExplanationOutcome` | Point-in-time managed cache miss и точный sealed hit дают правильные decision/reason/state reference, signature, pinned image digest, затем CacheExplainSuccess с точными сохранёнными plan/decision digests. Отказы signature/cache lookup, absent/unreadable execution binding, decision save и finalization останавливают последующие вызовы. Финальная cleanup/commit сохраняет утверждённый порядок. Настоящие owned state markers/access seals создаются текущими API; journal doubles проверяют решение/порядок потребителя, не реальную SQL finalization или native proof. Исполняемый apply task и SQL command не добавляются. |
| NW09 — `TestIssue174TransferredSessionAbsenceAuthority` | Точные session/runner/config/helper/generation/clone/DB вызывают absence capability только для переданного Liquibase parent. Каждое изменённое identity отклоняется до наблюдения. Отказ/отмена адаптера передаются без подмены; положительный control делает одно связанное runner observation. Нет DB stop/remove/absence: переданная БД принадлежит опубликованному instance. Проверяется настоящий адаптер, не private comparison helper и не синтетическое native absence. |

Использовать normal interfaces, существующие worker/coordinator doubles и
настоящие owned-file/access API. До реализации проверить admission,
cache-explanation и transferred-handoff тесты на противоречия. Не менять старые
тесты, global hooks, guards, root markers; не выдумывать успешное native
PostgreSQL proof. Если важному случаю нужен новый seam/protocol, остановить его
для отдельного проекта, не ослабляя assertions.

Ревью проекта: P0–P2 не выявлены. Для каждой границы есть positive control и
наблюдаемый отказ; пределы metadata/native явно заданы. После утверждения
запустить полные prepare/queue Windows/Linux с хешами исходников, всеми events и
построчными profiles. Не объединять profiles и не выводить процент всего движка.
Ниже 95% снова ранжировать пробелы и согласовать следующую ограниченную итерацию.

Native-success случаи NW05/NW06 ждут отдельного рассмотрения native-фикстуры.
CLI CN05.1/#173, Linux app и прежние idle/native ошибки остаются открытыми;
этот проект не объявляет их разрешёнными.

## Реализация и пределы квалификации, 2026-11-18

Проверены существующие cost worker, admission, cache и transferred-handoff тесты;
противоречий, требующих изменений, не найдено. Один новый файл добавляет три
parent и 34 subtests. Все три целевых development-версии проходят; поздние версии
добавляют явный ноль host Liquibase/psql вызовов, неизменность admitted manifest
и канонические decision bytes/digest. Прежние focused-логи сохраняются без
заявления provenance итоговых исходников или покрытия полных пакетов.

NW07 передаёт настоящие SQLite queue operations, сохраняет immutable admission/CAS
и durable owned locator, проверяет безопасные nonterminal public events и cost
outcome. Planning-read refusal положительно достигает завершённого binding без
выдуманного native planning. Независимое соединение проверяет отсутствие новых
clones, attempts, instances и finalizations; executable task не добавляется.

NW08 использует настоящие state metadata, access assignment/attachment/seal,
state binding и owned publication marker. Текущий constrained SQL insert binding
используется из-за отсутствия отдельного Go writer; guards/FKs включены. Cache
reads остаются настоящими SQLite/access checks. Decision/finalization observers
проверяют canonical decision bytes, точные saved references, cleanup confirmation
и retention. Настоящие owned projections удаляются после cleanup authority.
Эти observers не подтверждают SQL decision/finalization durability. Реальные
SQLite-наборы остаются отдельными controls; native verification не подменяется.

NW09 независимо меняет каждое immutable tuple field. Только точный transferred
runner ID достигает absence capability с исходным context; ошибки и отмена
передаются. DB absence/stop/remove capabilities недоступны: случайное обращение
к БД ломает тест. Это квалификация adapter order, не реального Docker absence.

## Результаты измерения, 2026-11-18

| Полный прогон prepare/queue | Windows | Linux |
| --- | ---: | ---: |
| Все parent/subtest events | 1623 pass / 0 fail / 24 skip | 1628 / 0 / 22 |
| Новые NW07–NW09 events | 37 / 0 / 0 | 37 / 0 / 0 |
| prepare statements | 4848 / 5842 = 82,9853% | 4839 / 5828 = 83,0302% |
| queue statements | 2639 / 4136 = 63,8056% | 2639 / 4136 = 63,8056% |

Prepare добавляет по 60 statements на каждой ОС при прежних знаменателях.
Worker добавляет 37 statements; его zero-hit source-block intersections
уменьшились с 495 строк / 367 statements до 446 / 330. Теперь первым на обеих
ОС стал disposal journal: 457 / 200, затем worker и finalization journal
(402 / 191). Пересечения строк не являются executable-line coverage. Queue
неизменён; old/new/OS/profiles не объединяются, процент всего движка не выводится.

[JSON-отчёт](issue174-continuation-evidence-2026-11-18.json) и
[архив](issue174-continuation-evidence-2026-11-18.zip) фиксируют 1120 Go/build
хешей, все events, построчные profiles, команды/toolchains и три успешных
development trials. Все 1119 прежних исходников/тестов и предыдущие evidence
неизменны. Все ZIP entries проверены по staged originals. SHA-256 архива:
`D819EBD0C32447798548ECD0B7D7D17F64EA35174B9B7FC23183B3CF3E7CC2DE`.

Покрытие ниже 95%. [Следующий проект PF01–PF03](issue174-published-failure-iteration-2026-11-18.RU.md)
направлен на original-publication/current-failure authority в первом disposal
journal и включает явное уточнение требования. Нужно новое согласование.
Native-success NW05/NW06 и прежние CLI/idle/native gates остаются открытыми.
