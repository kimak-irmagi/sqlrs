# #174: программа достижения требуемого покрытия

Статус: утверждён 2026-11-18: «Утверждаю программу и ManagedAccess». Заменяет отклонённый NW10–NW12 и подход с
согласованием нескольких дополнительных отказов за раз. Реализация названного scope и ManagedAccess разрешена. Старые assertions
сохраняются. Точный S01, FileOps и три ограниченных удаления отдельно утверждены
2026-11-19: «Утверждаю S01, FileOps и три удаления».

## Результат и исходные данные

Завершить весь public CLI/local-engine quality scope
[#174](https://github.com/kimak-irmagi/sqlrs/issues/174): цель 100%, минимум 95%,
зелёные применимые регрессии, отдельные доказательства Windows/Linux и native.
Достижение числа только в prepare/queue не завершает #174.

По [полным PF-прогонам](issue174-published-failure-evidence-2026-11-18.json):

| Пакет / платформа | Покрыто / всего | Не покрыто до 100% | Дополнительно для 95% |
| --- | ---: | ---: | ---: |
| prepare Windows | 4848 / 5842 | 994 | 702 |
| prepare Linux | 4838 / 5828 | 990 | 699 |
| queue, каждая ОС | 2656 / 4136 | 1480 | 1274 |

Последняя колонка — `ceil(total * .95) - covered`. Для queue нужно 3930 покрытых
statements, не 3920. При изменении production-кода знаменатели пересчитываются.
[Полная карта](issue174-coverage-program-inventory-2026-11-18.json) содержит все
zero-hit blocks: 2086 Windows / 2083 Linux, точные координаты, веса statements,
хеши исходников, содержащую функцию и ответственное семейство. Распределение
задаёт работу, но не доказывает достижимость или будущий прирост.

## Почему прежний подход неэффективен

1. Выбирались достижимые guards отказов, а успешный worker останавливался на
   прямых native access/password вызовах. Очередная маленькая fixture повторяла
   эту остановку, оставляя planning, SQL completion, snapshots и publication.
2. Полные prepare/queue запускались без `-coverpkg`: реальные SQLite-вызовы из
   prepare-тестов не засчитывались инструментированному queue. Сколько это даст,
   пока неизвестно; прирост заранее не засчитывается.
3. Для API/отказов создавались отдельные fixtures вместо общего построителя
   сценариев и общей матрицы транзакционных отказов, привязанной к фазам.
4. Ради примерно 17 queue statements повторялись два больших набора и создавался
   новый архив. С такой скоростью один нынешний дефицит queue означает около
   75 следующих партий — это не пригодный план завершения.

Изменение инструментирования не заменяет требования, native proof и проверки
продуктового поведения. Старые тесты и зафиксированные evidence сохраняются.

## Предлагаемая архитектура: native managed operations как зависимость

Прямые вызовы — `dbms.VerifyManagedAccess` в `prepare/managed_execution.go` и
`dbms.EnsureManagedPassword` в managed/normal-worker publication callbacks.
Предлагается небольшая внутренняя capability:

```go
type ManagedAccess interface {
    Verify(context.Context, dbms.ManagedConnection) (dbms.ManagedAccessProof, error)
    EnsurePassword(context.Context, dbms.ManagedConnection, string) error
}
```

Production adapter вызывает эти существующие функции. В prepare Options
добавляется необязательная зависимость, при создании сервиса по умолчанию
назначается native adapter; сервис хранит неизменяемую ссылку. Старые callers,
конструкторы и тесты сохраняют native default. Не расширяется Connector, нет
global hooks, environment test mode, public CLI/API или SQLite schema changes.

Интерфейс и stateless native adapter разместить в
`internal/prepare/managed_access.go`; Options/PrepareService владеют внедрённой
ссылкой, `internal/dbms` сохраняет native реализацию и её contract tests.
Все access/password call sites prepare направляются через одну зависимость.
State, seals и ownership остаются в текущих SQLite/access components; adapter
ничего не сохраняет. Runtime/Docker и StateFS остаются отдельными существующими
зависимостями. Новая deployment unit не появляется.

Поток остаётся прежним: точный operation/access lookup -> ephemeral connection
-> Verify -> проверка совпадения proof binding с текущим runtime -> существующий
journal transition. Публикация: access.Activate -> EnsurePassword -> существующая
SQLite publication -> parent/private cleanup -> terminal finalization.
Существующие проверки полномочий, ошибок/cancellation сохраняются. Proof не
кешируется; credentials не попадают в journal/events/generic logs.

Новые детерминированные worker-тесты явно внедряют наблюдающую реализацию и
подтверждают consumer transitions, без утверждения о реальном SCRAM/password.
Native adapter и успешный продуктовый workflow отдельно проверяются на настоящем
PostgreSQL/Docker. Чужой proof binding обязательно отклоняется. Production без
override всегда использует native реализацию.

Альтернативы: native-only делает переносимые матрицы отказов медленными и
привязывает Windows default coverage к Linux Docker; замена global functions
размывает владение и параллельную безопасность; ранние отказы повторяют прежнюю
проблему. Рекомендация — узкая зависимость плюс обязательные native acceptance.
Пользователь утвердил этот дизайн до реализации; решение записано в
[принятом ADR](../adr/2026-11-18-issue174-managed-access-dependency.md).

Завершены замеры [M01](issue174-m01-results-2026-11-18.RU.md) и
[связанных сценариев](issue174-connected-results-2026-11-18.RU.md), затем
[транзакционных матриц](issue174-transactions-results-2026-11-18.RU.md). Их
замороженные результаты заменяют baseline при выборе приоритета; профили не объединяются.
Следующий [замер ownership/public lifecycle](issue174-ownership-results-2026-11-18.RU.md)
также прошёл на обеих ОС. [Полный повторный замер engine](issue174-engine-refresh-results-2026-11-18.RU.md)
включает общих потребителей и T03 и проходит на обеих ОС. Отложенный
[точный план S01](issue174-s01-residual-plan-2026-11-18.RU.md) утверждён 2026-11-19
вместе с FileOps и тремя ограниченными удалениями явным ответом пользователя.

[Замер провайдеров S01](issue174-s01-provider-results-2026-11-19.RU.md)
сохраняет полный engine и отдельные native результаты после изменений провайдеров.
[Независимое продолжение](issue174-s01-continuation-results-2026-11-19.RU.md)
сохраняет матрицы T/P/J и полные runtime/store, включая исправление ошибки потока.
[Граница driver panic в T04](issue174-t04-panic-boundary-2026-11-19.RU.md)
получила явное расширение состава работ от пользователя (2026-11-19): внутри
#174 спроектировать и согласовать [общую границу драйвера](issue174-sqlite-driver-panic-boundary-2026-11-19.RU.md).
Архитектура с независимой записью первого panic утверждена 2026-11-20.
BP01–BP20 утверждены 2026-11-24; реализация и квалификация идут. Отдельный
Windows T04 прошёл, но полная engine/native квалификация и общая приёмка покрытия
остаются открытыми.

## Распределение работы и численные бюджеты

Семейства разбивают текущие непокрытые statements без повторного учёта.
Внутри них начинать с первого файла по текущим непокрытым строкам.

| Семейство | prepare Windows / Linux | queue | Работа и источник требований |
| --- | ---: | ---: | --- |
| W | 330 / 330 | 0 | Полный normal worker; main-path и working-handoff designs |
| T | 0 / 0 | 682 | Disposal, finalization, projections, cancellation/failure, connection settlement; normal storage boundary |
| P | 154 / 154 | 309 | Planning launch/capture/result/read/release/continuation; planning-DB handoff |
| J | 0 / 0 | 489 | Binding, attempts, session/invocation, publication/pruning, installation/read; installation и handoff |
| O | 510 / 506 | 0 | Manager/execution, inputs, projections, capacity, общие psql/host и OS requirements |

Даже все 330 statements worker оставят ещё 372 Windows statements до 95% в
prepare. Одно T тоже не закроет queue. Один успешный Docker-прогон или NW10–NW12
не являются достаточным планом.

Бюджеты при нынешнем знаменателе — **целевые ограничения, не прогноз отдачи тестов**:

| Семейство | Максимальный остаток prepare statements | Максимальный остаток queue statements |
| --- | ---: | ---: |
| W | 60 | — |
| T | — | 52 |
| P | 34 | 49 |
| J | — | 64 |
| O | 180 | — |
| Всего | 274 | 165 |

Выполнение этих бюджетов означает prepare Windows 5568/5842 = 95,31%, Linux
5554/5828 = 95,30%, queue 3971/4136 = 96,01%. Есть запас над минимумом, но цель
по-прежнему все реальные требования/100%. M01 пересчитает бюджеты после
межпакетного инструментирования. Каждый остаток получает требование, доказательство
достижимости и решение; «прочий хвост» решением не считается. До M01/W01 нет
обещания срока или процентного прироста.

## Единая предлагаемая программа тестов

Строка — семейство сценариев, не один тривиальный тест. Сценарий строится один
раз, затем параметризуется применимыми фазами и исходами. Карта files/functions/
blocks задаёт полный backlog. Эквивалентный существующий тест не дублируется:
фиксируются точный selector и oracle, затем он выполняется в полной кампании.

| ID | Предлагаемые проверки и обязательные наблюдения |
| --- | --- |
| M01 | Полные CLI/engine Windows/Linux с фиксированными source/test/dependency hashes. Сравнить полные default prepare/queue с полным запуском `-coverpkg=./internal/prepare,./internal/prepare/queue` по каждому блоку и пакету. Это диагностическое сравнение, не объединённый acceptance profile. Обновить все прочие engine packages ниже 95%, failures/skips и native prerequisites. |
| D01 | Новая capability: default вызывает настоящий adapter; точные context/request/password один раз; error/cancel сохраняются; чужой proof binding запрещает journal transition; секреты не утекают. Существующие native-тесты остаются отдельным контролем. |
| W01 | Полный admitted request -> binding -> настоящий planning journal -> plan projection -> три child completions -> snapshot/seal/state publication -> instance handoff -> cleanup -> terminal result. Реальные SQLite/access/files и наблюдающие runtime/native capability. Cold path, retained planning DB, stopped DB resume, exact cache hit, partial cache, plan-only, cache-explain. Проверяются task/event/result и полное persistent ownership, а не только nil error. |
| W02 | На тех же успешных сценариях отказы каждой значимой launch/readiness/invocation/capture/verification/snapshot/seal/state-publication/instance-publication/cleanup границы. Сохранение locator и первого timestamp; нет replay, replacement DB, ложного terminal success или последующих вызовов. Включает незавершённые consumer cases NW05/NW06 и полезные NW10–NW12 без новой микропартии. |
| W03 | Known nonzero child, cancellation до/после invocation и после publication, uncertain invocation/result: точный выбранный outcome, полный порядок stop/disposal и полномочия очистки; uncertainty не даёт права retry. |
| W04 | Переиспользовать настоящие `TestMainPathLiquibasePrepareDocker`, `TestMainPathLiquibaseKnownFailureDocker`, `TestMainPathLiquibaseCancellationDocker`, `TestPlanningDBHandoffDocker`, `TestStepResultMainPathNativeDocker`. Реальные SQL rows/checksums, один runtime, свежие native credential checks, published result и cleanup до fixture fallback. Явно завершить pending native-success observations; W01 с doubles не закрывает native NW05/NW06. |
| T01 | Табличные реальные SQLite histories для plan/explain success, published success, selected failure, cancellation, publication-before-failure. Полные outcome/owner/state/invocation/projection/pin/retention inventories, repeat idempotence, независимый peer. |
| T02 | Для каждого применимого effectful writer T01: настоящий statement ABORT/COMMIT BUSY, real committed lost reply, unreadable/contradictory settlement и caller cancellation на достигнутой границе. Один owned connection, исходные cause/uncertainty, без повтора business SQL/destructive verifier. Общий driver передаёт реальные SQLite операции, а не фабрикует успех. |
| T03 | Точные полномочия projection cleanup, файлы существуют/удалены, foreign owner, partial cleanup/cancellation. Filesystem evidence до terminal commit; published instance pin/access сохраняются до правильного release. |
| T04 | Отказы и panic при acquisition/PRAGMA/BEGIN/COMMIT/rollback/close/reconciliation: точный release/retirement, нет contaminated pool reuse и подтверждения uncommitted work через pool. Общая граница driver panic — явно утверждённое исключение #174 (архитектура 2026-11-20; BP01–BP20 2026-11-24); остальная часть #172 остаётся отдельно. |
| P01 | Planning launch -> executor/capture -> canonical result -> saved projection -> private artifact retirement -> clone release/transfer. Настоящие normal-history writers, точные plan/fingerprint/provenance; без синтетической истории. Empty/full-cache/retained-preview. |
| P02 | Общая planning-матрица: malformed/foreign/missing artifact, bounded output/read/capture failure, stale generation, repeated read/retire, cancellation и statement/commit/readback refusal каждой durable-границы. Сохранение source state/private locators. |
| P03 | First-session transfer, source mismatch/full-cache disposal/interruption: exclusive exact owner, одно выделение DB и независимый committed inventory; retired planning authority не восстанавливается, recovery dispatcher не включается. |
| J01 | Общий реальный job/plan/session builder: binding, attempt reserve/admit/complete, readiness, stop/restart, state publish, capture prune, working-instance handoff. Точный current owner, полная история и repeats; valid control для каждого отказа. |
| J02 | Параметризованная identity/phase/outcome матрица J01: чужие job/session/clone/runtime/generation/execution/parent, stale/conflicting result, malformed proof, missing/stream-refused read. Отказ до effects, полный независимый inventory. Transaction matrix только там, где это контракт writer. |
| J03 | Существующий released-installation fixture: fresh/current reopen, version/object/FK conflicts, реальный installer rollback, неизменность старых строк, два независимых reopen. Expected history не генерируется из текущей схемы. |
| O01 | Настоящие submit/manager/runner lifecycle, terminal projection, cancellation/deletion races: task/result/events и отсутствие waiter leaks. Диагностировать full-suite idle-timeout через детерминированную синхронизацию фаз, сохранив assertions. |
| O02 | Owned bundle/driver/config/helper/projection/capacity: полные happy paths и meaningful corruption, permission/read/write/cleanup refusal; неизменные inputs/signatures/access authority. Общие файлы по свежему построчному рейтингу. |
| O03 | Существующие psql/host, Windows/WSL/Linux branches: точные inputs, безопасные ошибки, paths, cancellation/filesystem effects. Без неявного auth/search-path redesign. |
| S01 | После M01 завершить существующие dbms/driverbundle/effectiveconfig/inputbundle/planningcodec/runtime/snapshot/store/preparecost matrices по свежим блокам; новые недостающие требования получают явный список тестов до реализации. Standalone codec может начать покрываться через W/P — сначала измерить. Никакого удаления библиотеки/исключения scope ради числа. |
| C01 | Сохранить все CI/CR/CF/CN и четыре CN05.1, включить фактическую реализацию/dependency #173 в qualification source set, выполнить полные CLI обеих ОС. Последний Linux app failed-suite diagnostic — 4786/5042: ещё четыре statements до 95%; focused success не квалифицирует CLI. |
| R01 | Финальные полные engine/CLI, обязательные native workflows и прежние thresholds. Per-OS module/affected-package отчёты, точные skips/test inventory, source/test/toolchain/image hashes. Failed/incomplete qualification и cross-OS credit отклоняются. Roadmap/final PR после acceptance. |

## Выполнение и условия остановки

1. **Измерение и capability, M01/D01.** Сначала восстановить существующее
   межпакетное evidence и диагностировать native IPv6/replication failure.
   Native fixture уже использует `SQLRS_LIQUIBASE_DOCKER_E2E=1` и verified JDBC;
   выдавать локальный процесс за GitHub Actions не нужно. Проверить доступность
   Linux-container daemon/loopback и pinned PostgreSQL/Liquibase images.
   Отсутствие инфраструктуры — failed prerequisite, не успешный skip.
2. **Связанные workflows, W/P и native W04.** Успешный общий сценарий строится
   до матрицы отказов. Если W01 не проходит весь workflow, устранить блокировку,
   а не добавлять новые изолированные отказы. Затем уточнить карту и бюджеты.
3. **Storage matrices, T/J, затем O/S/C.** Использовать те же связанные истории
   и forwarding driver с фазами. Каждую существенную часть начинать с первого
   оставшегося файла по непокрытым строкам, затем идти по всему backlog.
   Точный остаточный список S01 после M01 отдельно утверждён 2026-11-19;
   выполнять этот конечный список без согласований микропартий.
4. **Qualification, R01.** Один полный source set на запуск; portable defaults
   и обязательные native controls отдельно. Межпакетное инструментирование
   внутри полной кампании. Не складывать проценты и не объединять old/new,
   failed, focused, native/default или OS profiles ради acceptance.

Focused scenario/matrix checks дают быструю внутреннюю обратную связь. Полные
затронутые пакеты запускаются после завершённого пакета работ, все CLI/engine —
в M01/R01 и раньше при новой межпакетной правке/ошибке. Evidence фиксируется по
контрольным точкам, не для каждого guard. Промежуточный diagnostic ниже 95% не
превращается в новую микропартию: предложен один конечный scope remediation.
Корневой AGENTS.md §6 остаётся обязательным на границе завершённой итерации.
Расширение scope, изменение старого assertion, новое поведение или незапланированная
зависимость требуют соответствующего явного согласования.

Стоп-условия: семейство не может уложиться в остаточный бюджет; для блока нет
требования/достижимого input; native proof не проходит; W01 требует ещё один
product seam; свежий entire-engine inventory существенно меняет scope.
Сообщить точный blocker и пересмотреть целый план, не предлагать три новых guards.
Для unreachable-кандидатов нужен отдельный removal proposal с caller/invariant
proof; удаления здесь не разрешены.

## CI, границы и проверка плана

Исходный `ci.yml` группировал engine tests без `-coverpkg` и max-объединял
разные ОС и managed-native/default profiles. R01 реализует утверждённое
исправление: все три ОС и обычные группы тестов сохранены; `-coverpkg=./...`;
успешные команды связаны с source/runner/scope/profile hashes; отдельная явная
default campaign для каждой ОС. Чистый maintenance-модуль
`scripts/maintenance/coverage-campaign.mjs` отклоняет mixed, failed, conflicting,
native и неполные входы; неизменный порог 95% для модуля и затронутых пакетов
считается по точным statement weights. Сводное число одной ОС диагностическое.
См. [решение](../adr/2026-11-18-issue174-per-os-coverage-campaigns.md).

Существующий managed-native CI обязателен. Отдельный Linux job требует успеха
всех пяти W04 selectors без skips, проверяет locked JDBC и сохраняет реальные
image identities. Native profiles не заполняют default-пробелы. Локальные тесты
reporter проверяют duplicate weights, точный порог, missing/foreign scope,
OS/revision/hash mismatch и failed commands; строки/функции покрыты на 100%,
ветви на 97,33%. YAML и встроенные shell/Node scripts прошли локальную проверку.
Изменённый remote workflow ещё не запускался и этим не квалифицируется.

Baseline 14 ноября показывает дефициты за prepare/queue: dbms, driverbundle,
effectiveconfig, inputbundle, planningcodec, runtime, store, платформенные Linux
snapshot и Windows preparecost. Эти старые числа не являются актуальной оценкой
S01. M01 обновляет их и owners, включая full-suite idle/native failures.
#170/#171/#172/#173 сохраняют отдельные delivery scopes: #174 проверяет текущие
контракты, не включает молча deferred dispatcher/lifecycle/protocol.
Явное расширение проектирования driver-panic от 2026-11-19 выше — ограниченное
исключение из прежнего запрета T04 на #172. Техническое решение утверждено
2026-11-20; остальные работы SQLite infrastructure остаются вне этого состава.

Для review предлагаются четыре поставки: measurement/dependency/harness;
connected worker/planning; storage/shared matrices; CLI/CI/release evidence.
Это единая программа завершения, не пятьдесят микросогласований. Утверждение
документа не означает commit/push/создание PR.

### Контрольная точка выполнения, 2026-11-24

Утверждённое расширение BP01–BP20 реализовано. Совпадающий снимок `ctx-complete`
прошёл полные engine-команды Windows/Linux, Linux race (118 cases), все пять
native Liquibase workflows и Windows managed-native PostgreSQL. Замороженный
[отчёт BP](issue174-panic-boundary-results-2026-11-24.RU.md) сохраняет identities
исходников и доказательств. Полное default-покрытие — 91,0400% Windows и 91,1333%
Linux, ниже прежнего минимума 95%; программа этим не завершена.

Продолжены прежние O01/J02 с реальными admitted histories: недоступные публичные
проекции, отказы cancellation/admission, recovery прерванного container job без
replay, достигнутые отказы legacy plan/worker. Четыре новых manager test files
также проверяют terminal repeats, cancellation/deletion interleaving, недоступный
published access, неподтверждённое владение live directory и admission при
недоступных диагностических часах. Полный prepare прошёл на обеих ОС:
Windows 1396 pass / 24 skip, 5340/5847 statements (91,3289%); Linux 1394 pass /
22 skip, 5330/5833 statements (91,3767%). Failures нет.

Эти тесты добавлены после снимка BP. Доказательство происхождения
`coverage/issue174-o01-manager-provenance.json` подтверждает ровно четыре новых
тестовых файла, отсутствие изменений прежних Go/module/supporting inputs и удалений.
Совпадающий снимок сохранён в `coverage/bp-2026-11-24-o01-manager-build-sources.json`
и `-build-inputs/`; префиксы команд, profiles и построчных отчётов —
`backend/local-engine-go/coverage/issue174-bp-2026-11-24-{windows,linux}-prepare-o01-manager`.
Это контрольная точка полного пакета, а не новая полная engine campaign или
завершение O01/J02. Следующий prepare-файл по непокрытым строкам — execution.go
(167 Windows, 155 Linux). Старые проверки и продуктовые границы не менялись.
Отдельное [предложение политики RF01–RF03](issue174-consumer-fixture-proposal-2026-11-24.RU.md)
утверждено 2026-11-25 (ответ: «да»), включая исключение для явных SQL-фикстур
с включёнными guards. Построение и проверки ещё должны подтвердить реализуемость.
Независимая утверждённая работа продолжается без согласования отдельных строк.

Точка 2026-11-25: [RF consumer report](issue174-consumer-results-2026-11-25.RU.md)
содержит полный Windows engine (7231 pass, 0 fail, 57 skip; 16109/17567 =
91,7003%) и standalone Linux queue (3024 pass, 0 fail, 0 skip). Обе команды
проверили один снимок из 732 Go/module-файлов. Там указаны архив доказательств
и точный остаток RF; объединение платформ/профилей не засчитывается.

Программа продолжается семействами O03/T01/T02/J01/J02/P01–P03: отказы Psql
publication/state reads, отмена после настоящего retirement INSERT, late
finalization selection/reference/retention и матрицы normal session/planning
lifecycle. Development overlay прошёл 103 cases, session matrix — 178;
planning controls проходят, матрица их отказов выполняется. Это focused
development checks после зафиксированной точки, а не новый полный процент engine.
Существующие Go-файлы, проверки, продуктовые границы и module dependencies
не менялись. Настоящий query_only READONLY дополняет row-trigger ABORT, когда
достигнутый UPDATE не затрагивает строки; все guards схемы остаются включёнными.

Проверка плана не выявила P0–P2 после проверки арифметики, полноты карты,
независимых oracles, межпакетных/native ограничений и прежних approvals.
Неопределённости явно вынесены в M01/checkpoints, не засчитаны в покрытие.
Архитектура и названные M/D/W/T/P/J/O/C/R families утверждены вместе;
Точный остаточный S01 после M01 отдельно утверждён 2026-11-19.

Точка 2026-11-25: [normal lifecycle report](issue174-lifecycle-results-2026-11-25.RU.md)
содержит полную engine-квалификацию одного снимка из 743 Go/module-файлов:
Windows 8417 pass / 0 fail / 57 skip, 16266/17567 = 92,5941%; Linux
8449 / 0 / 53, 16417/17718 = 92,6572%. Построчные отчёты остаются отдельными.
Проверенный архив доказательств —
`coverage/issue174-programme-evidence-2026-11-25-lifecycle-v2.zip`, SHA-256
`5dc6a2c69472ce3ccbf431260bbabf73963c093f475c716e8cb1e03ecad98e04`.

После этой неизменяемой точки побайтово интегрированы четыре проходящих
test-only продолжения из сохранённых development inputs: свежая working DB
после настоящего partial cache (45 pass), шесть дополнительных typed metadata
refusals (7 pass events), cancellation lifecycle до finalization (192) и отказы
дополнительных worker journal ports в семи connected outcomes (180). Они
используют существующие product capabilities и normal writers. Прежние
Go/module-файлы при интеграции не изменены и не удалены. Широкий дублирующий
Scan draft сокращён до интеграции; его 762 passes — только диагностика,
а не объём добавленных тестов. Новому снимку из 747 файлов нужна собственная
квалификация; focused rates и прежние полные profiles не объявляются нынешним
aggregate acceptance.

[Аудит unused capture helper](issue174-capture-reconciler-audit-2026-11-25.RU.md)
является отдельным необязательным предложением удаления по п. 6 AGENTS.md;
решение ожидается. Прежние три удаления S01 не считаются разрешением на него.
Native NW05/NW06, RF discharged/closed histories, CLI CN05.1/#173 и общий
минимум 95% остаются открытыми. Независимая утверждённая работа продолжается.

Четыре интегрированных продолжения также проходят вместе на Linux: 424 pass,
0 fail, на проверенном снимке из 747 файлов `programme-2026-11-25-continuation-v3`
(SHA-256 `43fcbaee0990e5b2b3192bab40483693453b6d4b962c328d8c85abc1bd726fae`).
Focused-команда не является новым общим процентом engine. Ещё один Windows
projection IO test file прошёл 9 событий с настоящим sharing denial при directory
enumeration и удалении payload/copy/job и успешным продолжением cleanup.
Он интегрирован без изменения прежних исходников; следующий снимок содержит 748 файлов.

[Полный CLI refresh](issue174-cli-refresh-results-2026-11-25.RU.md) содержит
Windows 2922 pass / 21 skip и Linux 2966 / 38; на каждой ОС падают только четыре
leaf cases CN05.1/#173 и их родитель. Failed-command rates — 96,3125% и
95,5441%; green acceptance не заявляется. Все 525 CLI/runtime-go Go/module-файлов
неизменно совпадают с M01. Проверенный diagnostic archive из 575 файлов —
`coverage/issue174-cli-evidence-2026-11-25-v1.zip`, SHA-256
`8be470ea0a931ba4faf96af9d260f37a1847a376867840f7d73994a30141ccb9`.

[Продолжение consumer-проверок](issue174-consumer-continuation-results-2026-11-25.RU.md)
добавляет шесть тестовых файлов без изменения прежних Go/module исходников.
Совместная квалификация точного набора из 754 файлов: 129 успешных событий на
Windows / 113 на Linux; Windows также включает sharing-denial тесты. Архив
выбранных проверок из 833 файлов:
`coverage/issue174-consumer-evidence-2026-11-25-v5.zip`, SHA-256
`ad389c483b4e4868842a2389e62cb7be838718f00748cc34e7db53ea03fa29f3`.
Это не проценты всего engine.

Ещё две группы новых тестов прошли development на Windows: альтернативные
hit/failure/cancellation и preview-disposal consumers (142 события), а также
реальные SQLite acquisition/COMMIT settlement/rollback/physical-retirement отказы
(11). Сохранён контракт принятой отмены: недоступный completion response не
отменяет независимо принятый cancellation и его точный stop/disposal/finalization
путь. Старые тесты не менялись. Следующая точка из 756 файлов требует собственных
полных замеров engine перед пересмотром оставшихся бюджетов.

Полная Windows-команда на этом проверенном наборе из 756 файлов прошла:
9116 pass, 57 skip, ошибок нет, 16409/17567 statements (93,4081%). Префикс:
`backend/local-engine-go/coverage/issue174-programme-2026-11-25-windows-engine-continuation-v6`.
Это Windows-only точка, сопоставимая Linux-квалификация для неё не заявляется.
Семь последующих групп (failure selection, canonical projection, planning
metadata repeats, snapshot authority, credential loss, pre-transfer cancellation
и helper IO) прошли по 114 development событий на каждой ОС с одними
неизменяемыми overlay inputs. Они не прибавляются арифметически к полному проценту.
Следующий интегрированный source содержит 763 Go/module файла с сохранением
прежних исходников.


[Интегрированная v7 точка](issue174-engine-checkpoint-results-2026-11-25.RU.md)
прошла полные engine команды обеих ОС: Windows 9230 pass / 57 skip,
16466/17567 (93,7326%); Linux 9253 pass / 53 skip, 16612/17718 (93,7578%).
Ошибок нет, source точно проверен. Независимые native Liquibase 5, native DBMS 1
и targeted race 224 controls прошли без пропусков и ошибок. Реализованные native
наблюдения NW05/NW06 получили свежие доказательства source из 763 файлов;
это не закрывает RF discharged/closed prerequisites или итоговую R01.
Неизменяемый архив из 867 файлов:
`coverage/issue174-engine-evidence-2026-11-25-v7.zip`, SHA-256
`f3072912291d7894d47196a1a86a67a0d6273f9559adb7a2373a7bec72834098`.

Ещё четыре тестовых файла интегрированы с точным совпадением bytes успешных
общих Windows/Linux overlays (по 293 test events): current lifecycle pool/COMMIT,
обязательные входы, целостность planning-чтения и capture-prune transactions/
settlement. Квитанция интеграции доказывает точную эквивалентность Go входов
v7 плюс четыре файла. Прежние Go/module файлы и assertions не менялись.
Следующая source-точка содержит 767 файлов; полные v7 проценты не переименованы
в её показатели, выбранные профили с ними не объединяются.
Module, prepare и queue остаются ниже 95%; cmd/sqlrs-engine не хватает одного
statement на обеих ОС, Linux snapshot — трёх на измеренной полной точке.
Граница IO собственных артефактов и удаление unused reconciler остаются
неутверждёнными предложениями. CLI CN05.1/#173 остаётся открытым. Завершение
roadmap или ready PR не заявляется; утверждённая конечная программа не завершена.


## 2026-11-26: утверждённый IO собственных артефактов и продолжение

Утверждённая граница OA01–OA07 реализована. [Результаты](issue174-owned-artifact-results-2026-11-26.RU.md) сохраняют точные полные v9 engine rates: Windows 16615/17611 (94,3444%), Linux 16768/17762 (94,4038%); prepare/queue ещё ниже 95%. Обязательные native roots прошли 5+1, race выбора IO — 2, прежний targeted race — 224 при лимите команды 12m. Предыдущий timeout 6m сохранён как failed diagnostic. JDBC/images и source hashes зафиксированы.

Четыре дополнительных утверждённых OA02/OA04/J02/P02/O01/O03 тестовых файла интегрированы без изменений после точных совместных overlays: 52 pass на каждой ОС. Набор v10 содержит 776 файлов; все 772 базовых Go/module-файла неизменны. Полный процент v10, объединение разных команд/профилей и итоговая приёмка не заявляются. Программа продолжается по оставшимся реальным требованиям. Удаление unused reconciler, RF discharged/closed histories и CN05.1/#173 остаются отдельными открытыми пунктами.

## 2026-11-26: продолжение protocol coverage

Ещё девять утверждённых T02/J02/W02/O02/O03/P02/RF01–RF03/S01-M01 тестовых
файлов интегрированы без изменений после непересекающихся overlay selections
845, 18 и 46 pass на каждой ОС. Все девять файлов собираются совместно;
прежние 780 Go/module файлов и все существующие тесты не менялись.
Новый test-only source checkpoint — protocol-v12, 789 файлов.

До интеграции полные команды prepare/queue на v11 прошли: Windows —
7701 pass / 24 skip, Linux — 7480 pass / 22 skip, без failures. Их более узкая
область пакетов отделена от последнего full-module v9 profile. Полный command
package с точным M01 overlay проходит по 101 case на обеих ОС и достигает
375/394 (95.1777%). Module/native acceptance и объединение профилей не
предполагаются. Попытка с 12m остановлена после сверки прежнего измеренного
времени; успешный повтор использует прежний лимит 30m и serial packages.

Подробности и точные receipts:
[результаты продолжения](issue174-protocol-continuation-results-2026-11-26.RU.md).
Кандидаты reconciler и closed-DTO/parser не утверждены и не применены.
Предположение о положительном optional-owner SQLite control отклонено обычным
managed admission; оно не интегрировано и не засчитано. Корректные RF
transferred/released/closed positive histories и локальная зависимость CN05.1/#173
остаются открытыми; завершение roadmap и готовый PR требуют приёмки.

## 2026-11-29: утверждённые удаления и общий набор для полных команд

Оба точных кандидата утверждены и применены: неиспользуемая функция reconciler,
четыре error-ветви Marshal закрытых DTO, одна такая ветвь container DTO и две
ветви ошибок infallible local flush. Другие продуктовые исходники и все прежние
тесты не изменены. Полный Windows v13: 11425 pass / 57 skip, module 16733/17552
(95,3339%), prepare 5533/5823 (95,0197%), queue 3912/4167 (93,8805%).
Пакет queue пока не проходит порог.

Утверждённое продолжение T01/T02/J02/P02 добавляет 94 успешных overlay events
на каждой ОС. Отдельно утверждённые SB01–SB02 проверяют отказ default-команды
и pre-cancellation без заявления native Btrfs и без product seam. Полный Linux
snapshot overlay: 88 pass / один существующий skip, 270/285 (94,7368%).
Его область уже полного engine-прогона и не заменяет приёмку движка.
Новые тесты интегрированы без изменения байтов как combined v15:
791 Go/module inputs и 45 supporting inputs.

Промежуточные Linux engine v13 и Windows queue v14 остановлены, чтобы не
дублировать дорогие матрицы перед проверкой расширенного набора. Сырые данные,
ненулевые exit и проверки исходников сохранены; эти прогоны не квалифицированы.
Полные Windows/Linux combined v15 выполняются. Точные hashes и receipts:
[результаты 29 ноября](issue174-approved-removals-results-2026-11-29.RU.md).
Профили не объединяются, native/race credit отсюда не выводится. RF
discharged/closed positive histories и CN05.1/#173 открыты; завершение roadmap
и готовый PR по-прежнему требуют всех условий приёмки программы.

## 2026-11-30: полный Windows-порог и текущая квалификация

Полный Windows-повтор combined v15 прошёл: 11519 pass / 57 skip, ошибок нет;
module 16784/17552 (95,6244%). Все пакеты достигли 95%, включая prepare
5533/5823 (95,0197%) и queue 3963/4167 (95,1044%). Это фактические итоги полной
команды. Linux, обязательные native roots и targeted races выполняются
последовательно на том же снимке. Первая Windows-попытка во время сна системы
сохранена как failed/unqualified; точный прерванный subcase затем прошёл за
0,52s. Assertions, исходники и timeout полной команды не менялись.

Свежие полные CLI diagnostics поставлены после engine controls для текущих
per-line reports с сохранением известного отказа CN05.1/#173. Все 556 прежних
CLI/runtime/support inputs отдельно проверены на неизменность. GitHub #170,
#171, #173 и #174 проверены 30 ноября: открыты. RF discharged/closed positive
histories явно остаются незавершёнными. См.
[текущую квалификацию](issue174-combined-qualification-2026-11-30.RU.md).
Завершение roadmap и готовый PR не заявляются.

## 2026-12-05: общая квалификация

Полные engine-команды v15 прошли на обеих ОС: Windows 16784/17552
(95,6244%), Linux 16940/17703 (95,6900%); каждый пакет движка достиг 95%.
Обязательный PostgreSQL root и все пять Liquibase roots квалифицированы на тех
же исходниках. Owned IO race прошёл два events; полный расширенный SQLite race
прошёл все 881 ожидаемых events с точным inventory, без skip/failure и гонок.
Hashes исходников до и после совпали. Неуспешные и прерванные попытки сохранены
отдельно; профили и passing cases не объединяются.

Полные CLI-команды сохраняют только известные отказы CN05.1/#173. Module rates:
Windows 96,3045%, Linux 95,5441%, но затронутый Linux `internal/app` имеет
4785/5042 (94,9028%): для 95% нужны ещё пять statements. C01/R01 остаются
открытыми вместе с RF01 transferred/released reads и RF02 законно closed
nonstart child. Утверждённое правило предпосылок сохраняет эти требования;
приёмка и освобождение от порога не заявляются. См.
[текущие результаты](issue174-qualification-results-2026-12-04.RU.md), сводный
`coverage/issue174-current-qualification-20261204.json` и указанный там
проверенный архив. Завершение roadmap и готовый PR по-прежнему ждут приёмки.

## Объединение с #173, 2026-12-12

Основная часть программы уже вошла в main через #173. RA01–RA05 утверждены
и применены; 619 целевых событий прошли без ошибок и пропусков. Полные проверки
объединённого движка и CLI выполняются отдельно; прежние проценты не складываются.

R01 сохраняет раздельные отчёты каждой ОС и не использует настоящие процессы
для восполнения обычного покрытия. Linux/macOS требуют две группы движка, Windows —
четыре: fast/slow/prepare/queue. Проверка получает явную схему групп и требует
каждый успешный результат с той же ревизией и хешем профиля. Утрата файла не
позволяет переключиться на прежнюю схему. Все старые проверки отчётчика сохранены;
варианты тех же утверждённых семейств проверяют нынешнее разбиение Windows.
Прошли 33 случая, покрытие строк отчётчика — 100%. См.
[решение об объединении](../adr/2026-12-12-issue174-coverage-layout-integration.md).
Пять настоящих сценариев Liquibase обязательны отдельно; идентичности образов
проверяются до и после. Число операторов и пороги не зависят от округлённого
показа процентов. Приёмка #174 пока открыта. 2026-12-13 пользователь утвердил
[условия завершения](issue174-closure-boundary-2026-12-12.RU.md): два исторических
чтения RF01 остаются обязательными и непройденными в #171, а закрытая незапущенная
попытка RF02 — в #170 с зависимостью от #171. В телах задач сохранены обязательства
и ссылки; существующие тесты, защитные правила и поля остаются.

## Проверка объединённой реализации, 2026-12-13

Полные независимые команды движка и CLI Windows/Linux прошли; каждый локальный
пакет достиг 95%. CI текущего кода прошёл все 21 задание и точные пороги модулей
и затронутых пакетов каждой ОС, включая утверждённые AM01–AM06 для оставшегося
покрытия app macOS. Обязательная проверка настоящего PostgreSQL и все пять
процессов Liquibase прошли отдельно. Обе проверки гонок прошли все 901 + 2
ожидаемых события с точным совпадением описей, без пропусков, отказов и гонок.
Проверки исходников, SDK, образов и JDBC прошли. [Итоговые результаты](issue174-integrated-qualification-results-2026-12-13.RU.md)
сохраняют подробные отчёты блоков и проверенный архив; неудачные и прерванные
попытки не зачтены. Показатели неизменённых пакетов macOS вне состава затронутых
указаны отдельно. До закрытия #174 по утверждённой границе RF ещё обязательны
CI итоговой документации и слияние.
