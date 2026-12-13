# #174: утверждённый failure после сохранённого publication disposal

Статус: утверждён 2026-11-18: «Утверждаю PF01–PF03». Реализован и проверен
по корневому AGENTS.md §§2/6. Изменения старых тестов, product seam,
схема, протокол, recovery dispatch и удаление кода не предлагаются.

## Проверка требований и предлагаемое уточнение

Итоговый [отчёт NW07–NW09](issue174-continuation-evidence-2026-11-18.json) ставит
disposal journal первым на обеих ОС: 457 zero-hit block-intersected строк / 200
непокрытых statements; worker второй: 446 / 330. Пересечения строк не являются
executable-line coverage. Цель — `queue/completion_session_disposal_journal.go`,
существующий контракт queue API для сохранённой physical reason `final_published`,
после которой выбран job failure. QP проверил publication, QF — свежий
`selected_failure`; их сочетание остаётся отдельной границей полномочий.

Комментарии потребителя требуют сохранять исходную physical reason и проверять
полную state/execution provenance, пока текущий immutable job outcome — failure.
Это не разрешает переписать reason на failure, объявить job success, повторить
child или включить cache/nonstart/unknown recovery. §6
[normal storage boundary](issue89-normal-path-storage-extraction.md) сохраняет
обычных failure/cleanup consumers и settlement на точном соединении.

Проект также предлагает явно записать существующее требование в текущих issue174
quality/iteration документах: publication disposal связан с исходными
state/runtime/time, а последующий selected failure независимо остаётся job
outcome. Logical retirement сохраняет уже опубликованные child resolutions и
исходные state bindings. Проверяются существующие queue API; новый worker path
не добавляется. Отказ QP в новом publication save после failure остаётся:
PF вызывает `SaveLiquibaseSessionFailureDisposal` с уже сохранённой publication
reason, а не `SaveLiquibaseSessionPublishedDisposal` после failure.
У retained physical-reason/provenance ветвей есть это storage
требование; удалять их только из-за текущего отсутствия покрытия не предлагается.

## Итоговый утверждённый список тестов

| ID / тест | Случаи и обязательные наблюдения |
| --- | --- |
| PF01 — `TestIssue174FailureAfterPublishedDisposalAuthority` | Настоящие complete planning/три publication/stop, сохранение publication disposal, затем обычный immutable failure. Save failure disposal и повтор сохраняют исходные `final_published` reason, state/runtime identity, первое время, capture locators и полный inventory. Неверные failure intent/session/generation и нечитаемые original publication/provenance отказывают без изменения строк. Positive controls достигают original-publication proof и полного state-provenance read до каждого injected refusal. Без выдуманной old history и прямых тестов private helpers. |
| PF02 — `TestIssue174FailureAfterPublishedDisposalRetirement` | С этой точной history выполнить retirement настоящей owned access operation, затем DB absence, runner/capture absence и selected-failure logical retirement по порядку. Отказ/отмена/stale owner не продвигает последующие фазы; valid control остаётся достижимым. Сохранить published child resolutions, исходные state/execution rows, выбранный failure, чужие jobs/planning history, первое время и confirmed pruning. Повтор завершённого logical retirement не делает новый native probe и не выдумывает terminal success. Verifier doubles проверяют только identity/order. |
| PF03 — `TestIssue174FailureAfterPublishedDisposalSettlement` | Effectful logical-retirement writer при настоящих SQLite statement ABORT, COMMIT BUSY, committed-but-lost reply, unreadable и противоречивом полном readback. Включать commit fault после preliminary read transactions на достигнутой verifier-границе. Независимо сравнивать полные committed inventories, исходные publication/failure/provenance bindings и точные linked evidence; сохранять uncertainty и исходную commit cause, если settlement не доказывает результат. Не повторять destructive verifier ради settlement ответа. |

Переиспользовать coordinated initializers, текущие queue/access writers,
существующие настоящие SQLite forwarding fault drivers и independent peer.
Guards/FKs включены. До кода проверить QF/QP и handoff assertions на противоречия.
Если случаю нужен новый protocol/seam или отложенный recovery producer,
остановить его для отдельного проекта, не выдумывая happy path.

Ревью проекта: P0–P2 не выявлены; заданы queue/API scope, уточнение требования,
исходная authority и текущий outcome, full-state settlement и native limits.
После утверждения запустить полные prepare/queue Windows/Linux, зафиксировать
source hashes/events/построчные profiles, снова ранжировать и согласовать новую
итерацию ниже 95%. Не объединять OS/old/new/focused/native profiles и не выводить
покрытие всего движка. Native-success NW05/NW06, CLI CN05.1/#173 и прежние gates открыты.

## Реализация и результаты замеров

PF01–PF03 реализованы в одном новом queue test file. Противоречий с QF/QP и
handoff assertions нет; все прежние 1120 Go/build inputs неизменны. Реальный
three-publication fixture сохраняет publication disposal до выбора failure.
Полные inventories сохраняют исходные authority/time/runtime, published
resolutions, неизменяемые state/execution/evidence, текущий failure и постороннюю
planning/job историю. Для уже published children не создаётся новое logical-disposal
evidence. Проверены checksums существующего evidence и FK integrity.
Metadata verifiers подтверждают только identity/порядок; worker path и native
proof не добавлены. Оба focused development прогона прошли.

| Полные prepare/queue | Windows | Linux |
| --- | ---: | ---: |
| Pass / fail / skip events | 1642 / 0 / 24 | 1647 / 0 / 22 |
| Новые PF events | 19 / 0 / 0 | 19 / 0 / 0 |
| prepare statements | 4848/5842 = 82.9853% | 4838/5828 = 83.0130% |
| queue statements | 2656/4136 = 64.2166% | 2656/4136 = 64.2166% |

Queue добавляет 17 statements при прежнем знаменателе. Disposal journal снижается
с 457 zero-hit block-intersected строк / 200 непокрытых statements до 418 / 185.
Worker теперь первый: 446 / 330, finalization journal третий: 402 / 191.
Пересечения строк с блоками не являются executable-line coverage. У неизменённого
Linux prepare число покрытых statements на один меньше предыдущего прогона;
это не приписывается новым queue-тестам. ОС/профили не объединяются, whole-engine
покрытие не выводится.

[Отчёт](issue174-published-failure-evidence-2026-11-18.json) и
[архив](issue174-published-failure-evidence-2026-11-18.zip) сохраняют 1121 хеш
build inputs, полные логи/профили, подробные блоки и оба development прогона.
SHA-256 архива:
`10F3AD38B86A65CA8E117B01A76E3BCD1721A0B35AA61B91126FAEE8F0FDC420`.
Покрытие ниже 95%; #174/roadmap и прежние CLI/native gates остаются открытыми.
[Проект NW10–NW12](issue174-publication-boundary-iteration-2026-11-18.RU.md)
требует нового согласования до реализации.
