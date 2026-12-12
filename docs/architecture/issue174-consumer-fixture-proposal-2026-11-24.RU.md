# #174: явные фикстуры потребителей сохранённого состояния

Статус: исключение для тестовых фикстур и RF01–RF03 утверждены 2026-11-25,
Asia/Bangkok; ответ пользователя: «да». Предложение от 2026-11-24.
Прежняя программа покрытия продолжается. Это не разрешение реализовывать
отложенных producers, удалять код или снижать минимум 95%.

## Измеренная причина предложения

Полный Linux default-engine checkpoint итогового снимка BP
прошёл 6711 cases с 53 skips: 16147/17718 statements, 91,1333%.
Использована утверждённая cross-package instrumentation. Точный снимок исходников
и построчный отчёт сохранены в
`coverage/bp-2026-11-24-ctx-complete-build-sources.json` и
`backend/local-engine-go/coverage/issue174-bp-2026-11-24-linux-engine-ctx-complete.summary.json`.
Это завершённый замер default suite; race/native checks учитываются отдельно.
Объединения с BP, native или другой ОС здесь нет.

Наибольший остаток по непокрытым строкам — в
`completion_session_disposal_journal.go`: 293 строки / 143 statements. Потребители
`cache_selected`, `proven_nonstart`, `unknown_discard` проверяют сохранённое
состояние, но нынешние normal producers этих reason values не создают.
Схема явно допускает их и проверяет ссылки; отсутствие текущего writer не
доказывает, что потребитель постоянных данных является dead code.

Аудит всех текущих вызовов writePrivateSessionDisposalTx: published disposal
передаёт final_published, cancellation — accepted_cancel, working-instance
handoff — instance_transferred, первый selected failure — selected_failure.
Сохранение прежнего reason при selected failure не создаёт три названных reason
с нуля. Go producer для INSERT prepare_liquibase_cache_selections в этом составе
исходников нет. Словарь reason и их guards остаются в assets/liquibase-main-schema.sql.

За [issue #170](https://github.com/kimak-irmagi/sqlrs/issues/170) закреплены
producers nonstart/unknown recovery, за [#171](https://github.com/kimak-irmagi/sqlrs/issues/171)
— cache selection/transfer. Оба проверены открытыми 2026-11-24. Отсутствующие
локальные design documents и producers не позволяют утверждать, что эти
состояния созданы успешным нынешним normal workflow.

## Утверждённый контракт фикстур

Утверждённый J01/T01 использует настоящие normal-history writers. Пользователь
утвердил узкое исключение для трёх существующих семейств persisted-state consumers ниже:

1. Начать с настоящей текущей SQLite DB. Использовать нынешние normal builders
   для всех доступных частей job, binding, clone, session и invocation.
2. Недостающие переходы сохранённого состояния построить явным SQL под настоящей
   текущей схемой. Сохранить все triggers, CHECK и foreign keys; фиксировать
   только принятые переходы. Не отключать guards, не обходить валидацию, не
   подделывать успех verifier и не менять продуктовый код ради доступа фикстуры.
3. Каждую такую фикстуру назвать **constructed consumer state**. Сохранить SQL,
   digests схемы/входов и порядок построения. Это не released historical DB,
   не завершённый нынешний producer workflow и не native Docker evidence.
   Прежние released-installation controls сохраняются отдельно без изменений.
4. Для настоящих consumer operations использовать независимые peers и полные
   before/after inventories. До матрицы отказов должен пройти valid control.
   Отказ схемы при построении или отсутствие authority остаются настоящим
   незакрытым prerequisite; нельзя принудительно получать положительный контроль.
5. Проверять только реализованные consumers и их нынешние безопасные отказы.
   В продукт не добавляются recovery dispatcher, producer API, schema change,
   replay policy или полномочия удаления.

## Конечный добавляемый список: RF01–RF03

| ID | Проверки требований consumer |
| --- | --- |
| RF01 | Cache selection: корректные active/transferred/released immutable reads; точные invocation/session/clone/generation/execution/target identity; отсутствующая/нечитаемая selection, неверные temporal/digest/reference tuples, отказ discharged predecessor. Проверить failureCachePhysicalAuthorityTx внутри его owning transaction, сохранить полный target provenance и независимый inventory; применить прежние T02 statement/lost-COMMIT/readback controls там, где нынешний public writer уже имеет этот контракт. |
| RF02 | Proven nonstart: корректный attempt-scoped never_started anchor с planned либо законно closed child, точными scope/facts/time и stop links; отказ started/completed child, неверного anchor/session/generation и неподдержанного nonstart basis. Сохранить исходную disposal authority через прежний selected-failure cleanup и repeat, не придумывая invocation completion или native absence. |
| RF03 | Unknown discard: корректный исходный executor-inspection/stop anchor и pinned unknown-effect policy; неверные anchor, stop links, execution/policy, pending tail evidence и нечитаемые reads отклоняются. Сохранить полный policy/evidence snapshot и uncertainty при прежнем transaction settlement; без fresh-clone replay, allocation или вызова будущего producer. |

Это весь добавляемый этим предложением список. Прирост statements заранее не
гарантируется и не засчитывается: его измерит следующий полный same-OS campaign.
Остальная утверждённая M/D/W/T/P/J/O/S/C/R работа сохраняет разрешение, включая
достижимые нынешние normal-path requirements в этом крупнейшем файле и следующих.
Отдельного согласования каждой строки и объявления всей программы завершённой
нет. CN05.1/#173 остаётся отдельной зависимостью.

## Ревью и решение

Проверены вызывающие стороны, persistent data как самостоятельный вход,
guards действующей схемы, происхождение positive control, разделение released
и native evidence, безопасные отказы/uncertainty и границы задач. Известных
P0–P2 в предложенном контракте нет; реализуемость ещё должны подтвердить тесты.

Решение: пользователь утвердил контракт фикстур и RF01–RF03 как дополнение
к прежней программе 2026-11-25. Альтернативы — ждать отложенных producers либо отдельно
исследовать удаление с доказательствами и новым согласованием. Удаление здесь
не предлагается: одного отсутствия producer для этого недостаточно.

Ревью противоречий существующих тестов (2026-11-25): нынешние queue-тесты не
требуют отказа только из-за наличия одного из трёх guarded reason values.
Проверки прежних normal-history фикстур сохранены. Новые constructed states
явно отделены от этих историй. Противоречий, требующих выбора между старыми
и новыми проверками, не обнаружено.

Контрольная точка построения: все три active positive controls проходят при
включённых foreign keys, CHECK и triggers. Проверяются полные независимые
inventories (включая sqlite_sequence), сохранение исходной authority, повтор,
достигнутые отказы read/stream и statements, настоящий COMMIT BUSY, settlement
потерянного ответа и отказ каждого достигнутого readback. У nonstart со
started/completed child и повреждённым evidence, а также отказов unknown-effect
policy есть положительные контроли. Это metadata checks без зачёта native
absence. Истории RF01 transferred/released и законно closed child RF02 остаются
открытыми: нельзя подменять их выдуманной физической absence или будущим producer.
Эта точка не объявляет RF01–RF03 или всю программу завершёнными.
