# #174: сохранённые предпосылки RF

Статус: аудит неизменённых combined-v15 исходников. Три положительные истории
ниже остаются нереализованными требованиями. Это не исключение из требований,
удаление тестов, новая итерация покрытия или предложение удалить код.

П. 4 утверждённого [RF-контракта](issue174-consumer-fixture-proposal-2026-11-24.RU.md)
требует сохранять неразрешённую предпосылку, если корректное построение или
полномочия не установлены, и запрещает форсировать positive control.
Прошедшие active controls и negative observations сохраняют свою область;
они не закрывают следующие истории.

## RF01: чтение transferred/released selection

В текущем Go call graph у `loadLiquibaseCacheTarget` один вызывающий:
`failureCachePhysicalAuthorityTx`. Путь проходит через
`failurePhysicalAuthorityTx` из selected-failure writer/readback и проверки
private-disposal phase. `selectedFailurePrivateOwnerTx` отклоняет retired
session; phase validation также требует `retired_at IS NULL`. Сам cache consumer
явно отказывает при `TransferredAt` или `ReleasedAt`.

Настоящая схема требует противоположного retained lifecycle для discharge:
`prepare_lb_cache_selection_transfer` требует retired predecessor session,
released clone, retired invocation и abandoned cache restore вместе с точным
cached result и successor tuple (либо допустимым terminal suffix).
`prepare_lb_cache_selection_terminal_release` требует retired sessions и
invocations, released clone и завершённого удаления projections под точным
failure/cancellation outcome. Оба перехода сохраняют immutable selection.

Поэтому schema-valid discharged selection не является положительным control
для *active cleanup*. Чтение owners через retired logical path также не
доказывает чтение полного selection tuple этим private loader. Текущего
публичного immutable-selection history reader для подстановки нет.
Аудит не объявляет retained fields мёртвыми: схема и утверждённый lifecycle
#171 сохраняют это требование. Поля, ветви и guards не удаляются.

## RF02: законно закрытый nonstart child

`failureNonstartPhysicalAuthorityTx` принимает planned child или closed
`never_started` child только с исходными точными attempt-scoped evidence и
stop links. Schema guard `prepare_session_attempt_never_started_guard`
требует stopped session, quiescent clone, не запущенный invocation, pinned
unknown-effect policy и упорядоченную цепь termination request/acknowledgement/
inspection/DB quiescence, связанную с `replay_fresh` decision, следующим
attempt и target clone. DB-absence fact должен соответствовать точному runtime.

Существующий helper второго planning attempt проверяет другой executor и
другой guard; он не создаёт эту session-exec историю. Текущие RF fixtures
используют component metadata runtime IDs. Их успешный planned-child control
не даёт реальных physical-absence полномочий для нового closed-child control.
Выдуманный факт, отключённый guard или manufactured verifier success нарушили
бы утверждённый контракт. Нужна законная retained recovery history либо
отдельно квалифицированная physical-retirement fixture.

## Владение и приёмка

| Сохранённое требование | Delivery с недостающим lifecycle | Текущие доказательства |
| --- | --- | --- |
| RF01 transferred selection | #171 cache handoff/retained lifecycle | Active selection и refusal matrices проходят; корректная discharged history открыта |
| RF01 released selection | #171 terminal cleanup/selection release | Проверки logical retirement не заменяют чтения полного retained selection |
| RF02 closed nonstart child | #170 recovery decision/fencing history | Planned-child и contradictory-history controls проходят; closed positive control открыт |

GitHub #170 и #171 проверены 2026-11-30: открыты. Read-only snapshots сохранены
в `coverage/issue174-remote-dependencies-20261130.json`.
Это происхождение и владение недостающей предпосылкой, а не автоматический
перенос scope и не утверждение о невозможности upstream работы или native
fixture. Полный утверждённый список RF остаётся в программе #174 до фактической
квалификации либо явного решения пользователя изменить его владение.

Исходные доказательства:
[disposal journal](../../backend/local-engine-go/internal/prepare/queue/completion_session_disposal_journal.go),
[selected-failure writer](../../backend/local-engine-go/internal/prepare/queue/normal_failure_completion.go),
[настоящая схема](../../backend/local-engine-go/internal/prepare/queue/assets/liquibase-main-schema.sql),
[текущие RF fixtures](../../backend/local-engine-go/internal/prepare/queue/issue174_consumer_fixture_test.go).
Точные hashes закреплены manifest combined v15. Ревью проверило все вызывающие
loader/authority, различие active/retired, schema discharge predicates,
session-exec против planning guards и происхождение absence. Известных P0–P2
ошибок аудита нет. Достижение 95% модуля/пакетов не закрывает RF и отдельную
зависимость CN05.1/#173.
