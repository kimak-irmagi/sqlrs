# #174: предлагаемые тесты журнала selected failure

Статус: утверждены 2026-11-15 ответом «Утверждаю QF01–QF04»; реализованы и измерены.
См. [результаты QF](issue174-quality-program-2026-11-14.RU.md#результаты-утверждённых-qf01qf04-2026-11-15).
Это отдельно утверждённая ограниченная итерация после J01/NW01–NW03 по корневому AGENTS.md §§2/6.
Не предлагаются изменения существующих тестов, API, схемы, новые продуктовые
seams и удаление исходников. Достижение 95% одной группой не обещается.

## Исходники и требования

По свежим профилям в [worker evidence](issue174-worker-evidence-2026-11-15.json)
на обеих ОС первым стал disposal journal: 670 zero-hit block-intersected строк /
297 непокрытых statements; worker теперь второй: 591 / 439. Это пересечения
строк с блоками, а не процент исполняемых строк.
Целевой файл — `queue/completion_session_disposal_journal.go`, ветви owner/
authority selected failure. Их потребляет `finishNormalLiquibaseFailure`
через `SaveLiquibaseSessionFailureDisposal` и
`DiscardSelectedLiquibaseFailureSession`. Требования — пункты 6–8
[обычных границ хранения](issue89-normal-path-storage-extraction.RU.md) и
действующие контракты immutable intent/stop chain. Это текущие потребители
обычной ошибки, а не recovery dispatcher.

## Итоговый предлагаемый список тестов

| ID / тест | Сценарии и обязательные наблюдения |
| --- | --- |
| QF01 — `TestIssue174SelectedFailureOwnerAuthority` | Реальная admitted session с записанным неуспешным child и выбранной неизменяемой job failure. Полное согласованное чтение owners не меняет данные. Неверные job/digest/canonical intent и отказы begin/query/row-stream/commit возвращают нулевые полномочия; отмена различима. Все строки сохранены; безопасные ошибки не раскрывают private row bytes. Положительный control достигает каждого наблюдаемого чтения. |
| QF02 — `TestIssue174SelectedFailureDisposalAuthority` | Точное сохранение disposal/capture intents только после валидного stopped-owner chain; отказ отсутствующих/противоречивых stop evidence, stale generation и чужих runner/clone/intent без записей. Валидный save и поздний повтор сохраняют исходные authority, targets, времена, child outcome и protection. Только обычное семейство `selected_failure`; не создавать исторические cache/nonstart/unknown-discard histories ради покрытия. |
| QF03 — `TestIssue174SelectedFailureRetirement` | Обычный порядок saved intent -> подтверждённое DB absence -> runner/capture absence -> логический retirement selected failure. Отказ/отмена verifier и перепроверка stale owner до verifier. Retirement capture сам не разрешает SQL outcome; последующий логический retirement меняет только точные session/clone/children и обязательные checksummed evidence, сохраняя выбранную ошибку, task/lease/source history и replay budget. Повтор завершённого логического retirement сохраняет строки без нового native probe. Без фиктивного absence proof и повторного SQL. |
| QF04 — `TestIssue174SelectedFailureSettlement` | Writers сохранения disposal и логического retirement: настоящие SQLite statement ABORT/rollback, COMMIT BUSY, COMMIT с потерянным ответом, нечитаемый/противоречивый полный settlement. Независимое соединение проверяет весь требуемый old/new inventory и точные неизменяемые owner/stop/evidence bindings. Частичное чтение не доказывает успех; неизвестное состояние сохраняет категорию неопределённости и первичную причину COMMIT. Не повторять destructive verifier для разрешения ответа SQL. |

Каждый вариант — отдельный subtest/наблюдение. Строить фикстуры текущим
initializer и экспортированными обычными writers. Использовать действующие
SQLite forwarding drivers и собственный независимый reader, сохраняя guards/FK.
Verifier doubles подтверждают metadata authority/order, не Docker absence.
Сохранить QD, planning-transfer failure, prune и working-handoff controls.
Не переносить recovery #170, dispatch #171, driver matrices #172, decoding #173.

Ревью проекта не выявило P0–P2: достижимые обычные потребители, полный readback,
независимое подтверждение durability, ограниченный scope. После утверждения
сравнить существующие проверки на противоречия до написания тестов. Новые
продуктовые protocol/seam требуют отдельного проекта и согласования.
Запустить полные prepare/queue на обеих ОС с хешами исходников, построчными
профилями, ошибками и skips; не объединять охваты. Повторно ранжировать и
запросить следующую итерацию, если цель не достигнута. CLI CN05.1/#173 и прежние
native-ошибки остаются открытыми.
