# #174: план тестов границы panic драйвера SQLite

Статус: BP01–BP20 утверждены 2026-11-24, Asia/Bangkok. План подготовлен
2026-11-20, Asia/Novosibirsk. [Архитектура](issue174-sqlite-driver-panic-boundary-2026-11-19.RU.md)
и независимая запись первого panic утверждены. Реализация и заявленные
платформенные команды прошли для снимка ctx-complete от 2026-11-24;
общая приёмка покрытия открыта. Это одна конечная программа без отдельных
согласований каждой строки или платформенного запуска.
Исправление и повторное ревью: 2026-11-23, Asia/Bangkok. Оба замечания P2
к плану исправлены ниже. BP01–BP20 с этими исправлениями утверждены
2026-11-24, Asia/Bangkok (ответ: «да»). Построение тестов разрешено.

## Фикстуры и независимые проверки

Настоящая закреплённая SQLite и отдельные forwarding connectors/объекты каждого
теста вводят конкретный отказ до или после native-операции. Счётчики проверяют
physical open/close, business execution, rollback, metadata и порядок событий.
Независимый SQLite peer проверяет committed данные и полные относящиеся к сценарию
queue inventories; прерванный borrower не подтверждает собственные эффекты.
Небольшие синтетические объекты допустимы только для optional interfaces,
возврата частичных handles и metadata, которых нет у закреплённого драйвера.
Они не заменяют настоящие SQLite-проверки транзакций и владения.

Каждый business panic должен доказать: panic не выходит через активный кадр SQL,
операция вызвана не более одного раза, частичного результата нет, driver error
не совпадает с ErrBadConn/ErrSkip, а реально полученное физическое соединение
помещено в карантин с одной попыткой physical Close. Owner-тесты также проверяют
идентичный panic после применимых стадий cleanup, нулевой InUse и новое настроенное
соединение следующего независимого request. Проверки ресурсов зависят от реально
полученного владения и наблюдаемого завершения:

- При полученных handles и подтверждённой успешной очистке независимо проверить,
  что принадлежащие владельцу transaction/rows больше не активны. Одной попытки
  Close или обычного возврата с ошибкой недостаточно для доказательства очистки.
- При panic physical Close требовать Attempted=true, Completed=false, карантин,
  отсутствие второй native Close и повторного использования в пуле. Не требовать
  отсутствия native-ресурсов или чистоты транзакции. Ввести panic и до, и после
  настоящего native Close фикстуры: для продукта оба случая неподтверждённые.
- Если panic произошёл до возврата handle, адаптер не придумывает close target
  и не объявляет отсутствие скрытых allocations. Счётчики physical Close/child
  release применяются только к реально переданным адаптеру handles; Open/Connect
  panic без возвращённого handle не требует выдуманного Close.

Неизвестный commit проверяется независимо и никогда не повторяется автоматически.
Ни нулевой InUse, ни удаление из пула SQL не доказывают освобождения native-ресурсов.

## Итоговый список: BP01–BP20

Каждая строка — семейство требований; перечисленные режимы — табличные подтесты.
Число подтестов само по себе не означает покрытие или приёмку.

| ID | Новые тесты и необходимые наблюдения |
| --- | --- |
| BP01 | Acquisition фабрики: отказ проверки source Driver/Connector; panic Open/Connect до handle; настоящий handle вместе с обычной ошибкой; panic configuration Exec/Query/чтения строки/close. Нет публикации, исходный acquisition panic сохраняется в finalization, закрываются только реально принадлежащие handles, нет выдуманной очистки скрытых allocations. |
| BP02 | Connection forwarding: panic Prepare/PrepareContext, Begin/BeginTx, ExecContext, QueryContext и Ping до native work; effectful Exec после native work. Обычный успех/ошибка/отмена сохраняют аргументы, context и параметры транзакции. Нет повторного эффекта или retry. |
| BP03 | Инвентарь закреплённых интерфейсов, включая sqlite_go18.go: context-методы connection и legacy Prepare/Begin; legacy/context Exec/Query statement; пять column-type interfaces rows. Сохранить поддерживаемое поведение и defaults SQL при отсутствии optional interface. Неподдерживаемое введённое соединение отклоняется с точной очисткой. Нет нового SessionResetter; Validator означает только локальный карантин. |
| BP04 | Panic statement Prepare/NumInput/Exec/ExecContext/Query/QueryContext/Close; сохранённый NumInput исключает поздний native-доступ. Нет statement/rows при отказе; точная очистка дочернего объекта и общий карантин. Обычный успех и отмена statement совместимы. |
| BP05 | Panic rows Columns/Next/Close до output и после частичного заполнения native row. Частичная строка отброшена, Rows.Err/Scan сообщает отказ, закрыт именно возвращённый объект, parent в карантине. Явный и автоматический SQL close. |
| BP06 | Panic каждого поддерживаемого column metadata method при первом capture и обновлении после Next. Настоящие mixed-type SQLite expressions проверяют актуальность ScanType/type-name/length между строками; nullable/precision defaults совместимы. Поздние metadata reads SQL не обращаются к native. |
| BP07 | Optional result sets на синтетической forwarding rows фикстуре: EOF/HasNextResultSet/NextResultSet — успех, отсутствие следующего набора и panic; columns обновляются при смене набора. Закреплённый драйвер без интерфейса сохраняет обычное single-set поведение. |
| BP08 | Result LastInsertId/RowsAffected: успех, разные обычные ошибки методов и panic каждого раннего чтения. Metadata получены один раз до возврата в пул, поздние вызовы неизменяемы и не обращаются к native; metadata panic после committed Exec даёт interruption без повтора эффекта. |
| BP09 | Connection/statement/rows handle вместе с обычной ошибкой: очистка владеет именно этим handle ровно один раз. Вторичный Close panic или ErrBadConn не делают interruption retryable и не заменяют первичную причину. Nil/частичные значения не выдаются как успех. |
| BP10 | Карантин parent и прежних children: после первого panic Exec/Query/Prepare/Begin/Ping/Commit не доходят до native; прежний rollback и child/physical Close доступны однократно. Validator не делает I/O, остаётся false после извлечения записи; SQL больше не выдаёт этого владельца. |
| BP11 | Владение fault observer: получение до SQL без native I/O, отказ повторного активного lease, безопасные snapshots после retirement, первая запись переживает доменное преобразование, вторичные не заменяют её, однократное/повторное извлечение и очистка payload. API без lease возвращают безопасные ошибки без rethrow и raw payload после close. |
| BP12 | Настоящие finalization readers: panic под редактированием loadFinalization и failureOwnerReadError; сохранить sanitization ошибки и идентичный отложенный panic. Отмена после capture и work callback, подавивший ошибку, не разрешают commit/settlement и не теряют первичный panic. |
| BP13 | Приоритет: прикладной panic плюс rollback panic; обычная ошибка work плюс deferred rows/statement Close panic; business driver panic плюс rollback/Close panic; обычная отмена плюс cleanup panic. Сохранить первичную причину, попытаться выполнить все остальные стадии cleanup, выдавать только безопасную вторичную классификацию. |
| BP14 | Транзакции: Begin panic, rollback panic до/после настоящего rollback, Commit panic до/после настоящего commit. Нет replay rollback/commit или settlement на interrupted owner. Независимый peer различает реально committed/not-committed эффект без превращения неизвестного ответа в retry. |
| BP15 | Успешный commit, затем panic statement cleanup внутри SQL Commit, borrower release или physical Close: сохранить успех и ровно один business effect, отдельно записать cleanup health. Сравнить с native Commit panic, исход которого остаётся неизвестным. |
| BP16 | Physical close observation: panic до и после настоящего native Close фикстуры через SQL-facing guard даёт Attempted=true, Completed=false в обоих случаях. Повторные/конкурентные Close не вызывают native дважды; карантин и исключение из пула не доказывают отсутствие native-ресурсов. Прежнее поведение bare observedConn сохранено. Fault/close snapshots не раскрывают native execution authority или panic payload. |
| BP17 | Время жизни callback/observer: channel barriers упорядочивают cancellation rollback, observer finish и retirement; нет раннего извлечения payload или deadlock при необходимости дождаться callback. Заблокированный callback считается незавершённым до явного освобождения, без выводов из sleep. У здоровых последовательных borrowers разные leases без старой записи. |
| BP18 | Приватность и retry signals: panic values с секретами и опасными Error/String methods; форматирование ошибок/snapshots, сбор diagnostics/events. Нет форматирования panic value, raw SQL/arguments/credentials или ссылки на payload. Вторичные diagnostic/reporting failures сохраняют первичную причину и правдивый Close status. Добавить точную матрицу опасных значений и обычные контрольные ответы ниже. |
| BP19 | Production integration: shared sqliteconn.Open, standalone store/sqlite.Open и private in-memory expected Runtime v2 catalog используют защиту. Проверить initial/replacement configuration, один общий пул, fail-fast locks, совместимость path/schema/manifest. New(db) остаётся caller-owned; отдельный защищённый connector поддержан, произвольный прежний пул не объявляется защищённым. |
| BP20 | Сохранить T04 TestIssue174FinalizationPanicOwnership: acquisition/work/rollback с исходной идентичностью panic, одним physical Close, нулевым InUse, одним rollback где применимо, неизменным полным peer inventory и opened=2 при следующем request. Только провести прежний connector через ProtectConnector; сценарии и проверки не менять. Сохранить исходное незащищённое воспроизведение и timeout evidence. |

### BP18: точная матрица retry signals

Четыре значения panic: driver.ErrBadConn, driver.ErrSkip и отдельная ошибка,
оборачивающая каждый sentinel. Пересечь с двумя путями: connection ExecContext
через sql.DB и prepared-statement ExecContext через sql.Stmt. Во всех восьми
случаях фикстура сначала делает настоящий committed increment SQLite, затем
поднимает panic с этим конкретным значением. Наблюдать через database/sql,
не ограничиваться прямым вызовом защищённого объекта драйвера:

- Peer видит ровно один committed increment, счётчик native execution равен
  единице. SQL не повторяет операцию и не выполняет fallback statement.
- Возвращённая interruption error не удовлетворяет ни errors.Is(err, ErrBadConn),
  ни errors.Is(err, ErrSkip), в том числе после вторичного cleanup. Panic values
  остаются приватными. Контроль с owner lease однократно извлекает идентичное
  исходное значение после cleanup, не возвращая соединению право на использование.
- Следующий независимый request может получить замену, но не повторяет прежний
  increment скрыто. Его отдельный эффект проверяется отдельно.

Добавить обычные контрольные ответы: возвращённый до native work ErrSkip сохраняет
допустимый prepare fallback SQL с одним настоящим эффектом; возвращённый до native
work ErrBadConn сохраняет допустимый reconnect/retry SQL с одним настоящим эффектом
на настроенной замене. Контроли различают возвращённые driver signals и те же
значения внутри panic, не ослабляя проверки отсутствия replay.

## Ревью, выполнение и приёмка

Ревью проверило все защищённые объекты, раннее чтение и обновление metadata,
преобразования ошибок, скрытый SQL cleanup, acquisition до lease, lifetime payload,
порядок callbacks, retry eligibility и три фабрики. Итоговый список включает
контрпример P1 и контрольные сценарии приоритетов. Повторное ревью 2026-11-23
исправило два P2: безусловное требование отсутствия native-ресурсов и отсутствие
явных значений panic, совпадающих с retry signals SQL. Проверены различие Close
до/после native work, восемь опасных путей BP18 и обычные контрольные ответы
на соответствие утверждённой архитектуре. Известных P0–P2 в исправленном плане
не осталось. Для успешной квалификации ещё нужны запуски.

После утверждения проверить прежние connector/close/finalization tests на
противоречия. Legacy bare-observer и caller-owned New(db) — контроль совместимости,
их проверки не ослаблять. При реальном конфликте запросить решение пользователя.
Единственное изменение подключения BP20 уже описано в утверждённой архитектуре;
этот план не разрешает менять другие ожидания прежних тестов.

Проверка противоречий 2026-11-24 сохранила контракты bare newConnector/observedConn,
включая отсутствие Validator. Защита — внешний слой production Open и явно
подключённых внешних connectors; generic external connector сохраняет defaults
SQL при отсутствии optional context methods. Неподдерживаемые injected interfaces
reset/validation/value conversion отклоняются, а не теряются молча. BP20 изменил
только подключение connector/imports, сохранив все проверки. Прежние caller-owned
конструкторы принимают незащищённый пул. Конфликтов проверок, требующих решения
пользователя, в этом ревью не найдено.

Сначала построить тесты и сохранить содержательное red evidence, затем писать
код. Запустить новые семейства и прежние затронутые пакеты на Windows и Linux,
затем полный engine на каждой ОС с сохранёнными соответствующими байтами исходников.
Race detector для синхронизации observer/close/callback — на поддерживаемом host.
Записать toolchain, доступность native prerequisites, команду, source identity,
pass/fail/skip и подробное построчное покрытие. Не смешивать OS/command/native
profiles. Повторно квалифицировать обязательные native success paths после
изменения общего продуктового кода.

Приёмка требует отсутствия регрессий/зависания, независимых проверок данных и
владения, а также минимума программы 95% покрытия при цели 100%. Эти семейства
не закрывают автоматически оставшееся покрытие queue/S01 или CN05.1/#173.
Замороженные доказательства не менять. Fatal/Goexit/невозвращающийся native call
остаются явными пределами: timeout не означает успешной очистки.

Состав реализации и контрольные замеры квалификации приведены в
[результатах BP](issue174-panic-boundary-results-2026-11-24.RU.md). Отчёт разделяет
завершённые команды, ожидаемые проверки и приёмку всей программы.
