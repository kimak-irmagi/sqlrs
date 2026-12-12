# #174: утверждённая проверка disposal после итоговой публикации

Статус: утверждён 2026-11-17 («Утверждаю QP01–QP03»); реализован. Прежние
исходники/тесты, схема, native protocol и продуктовые test seams не менялись.
Полный замер пакетов и его границы приведены ниже.

## Проверка требований

В окончательном [startup-отчёте](issue174-startup-evidence-2026-11-17.json) первым
на обеих ОС стал disposal journal: 509 zero-hit block-intersected строк / 231
непокрытый statement; worker второй: 495 / 367. Пересечения строк не являются
процентом executable lines.
Оставшийся final-publication путь disposal journal достижим в обычной работе и
не является dead code: завершённый опубликованный cursor разрешает точную
очистку private capture, не выдавая terminal success или replay. Требования
описаны в [normal storage boundary](issue89-normal-path-storage-extraction.md)
и существующих private-capture storage/ownership документах. Cancellation и
selected failure уже проверены QD/QF; их полномочия не заменяют final publication.
Итерация начинает с этого первого файла по числу непокрытых строк.

## Итоговый утверждённый список тестов

| ID / тест | Случаи и обязательные наблюдения |
| --- | --- |
| QP01 — `TestIssue174PublishedDisposalAuthority` | Завершить настоящий normal SQLite invocation/publication и stopped runner текущими writers. Сохранить точную `final_published` authority; проверить все owner/runtime/state поля, первое время, retirement locator и полный inventory независимым соединением. Идентичный повтор сохраняет строку. Отказы при изменении session/generation/runner, незавершённом task/invocation/restore, accepted cancellation и failure finalization; повтор заново проверяет исключения. Это не подтверждение native effect или terminal publication. |
| QP02 — `TestIssue174PublishedDisposalSettlement` | Тот же настоящий save writer при statement ABORT, COMMIT BUSY, committed-but-lost reply, unreadable settlement и противоречивом readback. Передавать настоящие SQLite effects и сравнивать полные before/after inventories; сохранять точные owner/authority без дублирования history. Положительные controls подтверждают достижение каждой границы; indeterminate результат фиксируется честно. |
| QP03 — `TestIssue174PublishedDisposalPhysicalBoundary` | Сохранённая final-publication authority допускает только связанное DB-absence observation, затем точное private-capture absence/retirement в этом порядке. Отказывать stale owner и verifier refusal/cancellation до изменения строк; повторять завершённые physical steps без выдуманного job success или retirement чужих owners. Независимо проверять логическое состояние, identities и counters наблюдений. Переиспользовать реальный SQLite inventory QD; verifier doubles подтверждают только metadata/order. |

Использовать текущие инициализаторы, normal queue/access API и реальные owned
SQLite fixtures с включёнными constraints. Не выдумывать native proof, не
тестировать private helpers напрямую и не портить root markers. Если важному
достижимому случаю нужен новый seam/protocol, остановить его для отдельного
проекта. До кода проверить существующие published-disposal/finalization тесты
на противоречия.

Ревью проекта: P0–P2 не выявлены; явно заданы positive controls, full-state
settlement, исключения при повторах и пределы native observations. Запустить
полные prepare/queue Windows/Linux с хешами build inputs, всеми events и
построчными profiles. Не объединять profiles и не выводить процент всего движка.
Повторно ранжировать пробелы; ниже 95% согласовать следующую итерацию.

Native-success случаи NW05/NW06 ждут отдельно рассмотренного проекта native
фикстуры и не считаются выполненными. CLI CN05.1/#173, Linux app и прежние
idle/native ошибки остаются открытыми.

## Реализация и пределы наблюдений

Проверены существующие publication, handoff, cancellation и finalization тесты;
противоречий, требующих изменения тестов, не найдено. Новый файл содержит три
parent и 27 subtests; все проходят в целевом Windows development-прогоне.
Обычная публикация использует существующую трёхшаговую handoff-фикстуру с настоящим
planning completion, state markers, managed-access seals и двумя подтверждёнными
published-prune records. Её соседняя исходная job сохраняется в полном inventory.

QP01 проверяет все новые disposal/retirement поля, сохраняет старые строки и
первое время при повторе, отказывает stale owners и incomplete/cancelled/failed
histories. Pending restore использует checkpoint, реально опубликованный соседней
session, и существующий constrained restore SQL interface: Go writer запроса
restore отсутствует. Guards не отключаются. Pending child/restore случаи
подтверждают совместный отказ неполной history; независимая изоляция каждого
SQL predicate целевого запроса не заявляется.

QP02 передаёт настоящие SQLite effects при statement ABORT/COMMIT BUSY и потерянном
ответе, проверяет противоречивые target и capture inventory. QP03 проверяет
точное DB absence до capture absence, положительные controls после отказа/отмены,
первое время, неизменяемую prune history и повторные наблюдения. Verifier doubles
подтверждают metadata/order, не настоящее Docker absence. Код продукта и прежние
тесты не менялись; новые skips не добавлены.

## Результаты измерения (прогоны 2026-11-17; запись 2026-11-18)

| Полный прогон prepare/queue | Windows | Linux |
| --- | ---: | ---: |
| Все parent/subtest events | 1586 pass / 0 fail / 24 skip | 1591 / 0 / 22 |
| QP01–QP03 events | 30 / 0 / 0 | 30 / 0 / 0 |
| prepare statements | 4788 / 5842 = 81,9582% | 4779 / 5828 = 82,0007% |
| queue statements | 2639 / 4136 = 63,8056% | 2639 / 4136 = 63,8056% |

Queue покрывает на 31 statement больше при прежнем знаменателе. Неизменённый
Windows prepare покрыл ещё один statement относительно startup-прогона;
эта вариация не приписывается QP. Пробел disposal journal уменьшился с 509
zero-hit block-intersected строк / 231 statements до 457 / 200. Первым на обеих
ОС стал worker: 495 / 367, затем disposal и finalization journal (402 / 191).
Пересечения строк не являются executable-line coverage. Процент всего движка
не выводится; profiles/OS не объединяются.

[JSON-отчёт](issue174-published-evidence-2026-11-17.json) и
[архив](issue174-published-evidence-2026-11-17.zip) фиксируют 1119 хешей source/build
inputs, команды/toolchains, все events, подробные profiles и оба успешных
development-прогона. Все 1118 прежних исходников/тестов и все предыдущие evidence
сохранены неизменными. ZIP entries проверены по исходным файлам. SHA-256 архива:
`B6E5B4951323373061303770795A391066A5E5ACB683CA9A7A10D3B63B8ED732`.

Покрытие ниже 95%. [Проект NW07–NW09](issue174-worker-continuation-2026-11-17.RU.md)
направлен на оставшихся обычных потребителей первого файла и требует нового
согласования. Native-success NW05/NW06 и прежние независимые gates остаются открытыми.
